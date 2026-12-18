# ADR 0004: HTTP transport adapter

## Status

Accepted

## Context

Milestone 1 shipped a CLI and static trace bundles. The web workbench needed to
run user-edited scenarios without regenerating static files. A thin HTTP
transport over the existing engine avoids duplicating simulation logic.

## Decision

`packetlab serve` starts an HTTP server. `POST /api/validate` validates a
scenario; `POST /api/simulate` validates and runs it, returning a trace
bundle. Static web assets are optional via `--web`. The web dev server proxies
`/api/*` to the API.

## Consequences

- The engine remains the only owner of network truth.
- Scenario validation and simulation reuse the same code paths as the CLI.
- The web app can run arbitrary validated scenarios in the browser editor.
