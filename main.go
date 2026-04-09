package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/catgoose/tavern"
	"github.com/catgoose/tavern-demo/internal/demo"
	"github.com/catgoose/tavern-demo/internal/version"
)

const clockTopic = "resource/clock"

//go:embed web/assets/public/js/app.js
var appJS string

type app struct {
	broker  *tavern.SSEBroker
	counter atomic.Uint64
}

type clockPayload struct {
	Count uint64 `json:"count"`
	Time  string `json:"time"`
}

func main() {
	application := newApp()
	defer application.broker.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/", application.homeHandler)
	mux.HandleFunc("/realtime", application.realtimeHandler)
	mux.HandleFunc("/healthz", application.healthHandler)
	mux.HandleFunc("/assets/app.js", application.jsHandler)
	mux.Handle("/events/clock", application.broker.SSEHandler(clockTopic))

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go application.publishClock(ctx)

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Printf("tavern-demo %s listening on http://localhost:8080", version.Version)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func newApp() *app {
	broker := tavern.NewSSEBroker()
	broker.SetReplayPolicy(clockTopic, 30)

	return &app{broker: broker}
}

func (a *app) publishClock(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	a.publishTick()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.publishTick()
		}
	}
}

func (a *app) publishTick() {
	count := a.counter.Add(1)
	payload, err := json.Marshal(clockPayload{
		Count: count,
		Time:  time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return
	}

	msg := tavern.NewSSEMessage("clock", string(payload)).String()
	a.broker.PublishWithID(clockTopic, fmt.Sprintf("%d", count), msg)
}

func (a *app) homeHandler(w http.ResponseWriter, _ *http.Request) {
	writeHTML(w, http.StatusOK, fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>%s</title>
</head>
<body>
  <main>
    <h1>%s</h1>
    <p>%s</p>
    <p><a href="/realtime">Open the realtime demo</a></p>
  </main>
</body>
</html>`, demo.AppName(), demo.AppName(), demo.Description()))
}

func (a *app) realtimeHandler(w http.ResponseWriter, _ *http.Request) {
	writeHTML(w, http.StatusOK, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Realtime Demo</title>
</head>
<body>
  <main>
    <h1>Realtime Demo</h1>
    <p>This page uses Tavern SSE to stream a clock resource.</p>
    <dl>
      <dt>Clock</dt>
      <dd id="clock-time">waiting</dd>
      <dt>Update Count</dt>
      <dd id="clock-count">0</dd>
      <dt>Status</dt>
      <dd id="stream-status">connecting</dd>
    </dl>
  </main>
  <script src="/assets/app.js"></script>
</body>
</html>`)
}

func (a *app) healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (a *app) jsHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(appJS))
}

func writeHTML(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}
