# PacketLab HTTP API

The `packetlab serve` command starts a small HTTP API. It is a transport
adapter over the same Go engine that the CLI uses. The web dev server proxies
`/api/*` to the API, so the editor can call it at `/api/simulate`.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/api/health` | Liveness and version. |
| POST | `/api/validate` | Validate a scenario without running it. |
| POST | `/api/simulate` | Validate and run a scenario, returning a trace bundle. |
| GET | `/` | Serve the built web app, with SPA fallback. |

## Validate

Request:

```bash
curl -sS -X POST http://127.0.0.1:8080/api/validate \\
  -H 'Content-Type: application/json' \\
  --data-binary @scenarios/two-hosts-one-router.json
```

Response:

```json
{
  "ok": true,
  "scenario": "two-hosts-one-router (schema 1.0, seed 42)",
  "nodes": 3,
  "links": 2,
  "actions": 1
}
```

## Simulate

Request: same as validate.

Response: a `trace.Bundle` (the same JSON as `packetlab trace`).

## Errors

All API errors are JSON:

```json
{
  "error": "scenario validation failed",
  "problems": ["nodes must not be empty"]
}
```

Invalid JSON returns HTTP 400. Schema and validation failures return HTTP
422. Requests with the wrong content type return HTTP 415. Bodies larger
than `scenario.MaxBytes` (1 MiB) return HTTP 413.

## Static serving

`packetlab serve --web web/dist` serves the built web app. Unknown paths fall
back to `index.html`.
