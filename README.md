# tavern-demo

Demo app for developing and validating Tavern realtime patterns.

## What It Is

`tavern-demo` is a companion app for [`tavern`](https://github.com/catgoose/tavern).
It is meant to be a realistic proving ground for:

- realtime page updates
- reconnect and replay behavior
- HTMX and out-of-band fragment delivery
- browser-safe rendering patterns
- observability and operational checks

## Current Scope

The initial scaffold includes:

- a small Go web app
- a Tavern-backed realtime page
- Playwright smoke coverage
- GitHub Actions for pipeline, docs, and releases

## Run Locally

- Go 1.26+ (latest)
- Node 22+

```bash
go run .
```

Open `http://localhost:8080`.

## Realtime Demo

Visit `/realtime` to see a simple Tavern stream updating live in the browser.

## Docs

Project docs publish from `docs/` via GitHub Pages.
