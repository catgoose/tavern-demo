(() => {
  const timeEl = document.getElementById("clock-time");
  const countEl = document.getElementById("clock-count");
  const statusEl = document.getElementById("stream-status");

  if (!timeEl || !countEl || !statusEl || typeof EventSource === "undefined") {
    return;
  }

  const stream = new EventSource("/events/clock");

  stream.addEventListener("open", () => {
    statusEl.textContent = "connected";
  });

  stream.addEventListener("error", () => {
    statusEl.textContent = "reconnecting";
  });

  stream.addEventListener("clock", (event) => {
    try {
      const payload = JSON.parse(event.data);
      timeEl.textContent = payload.time;
      countEl.textContent = String(payload.count);
      statusEl.textContent = "live";
    } catch {
      statusEl.textContent = "parse-error";
    }
  });
})();
