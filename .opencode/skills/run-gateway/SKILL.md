---
name: run-gateway
description: Run, build and smoke-test the BKN API Gateway locally in Go. Use when starting the server, adding endpoints, or verifying proxy behavior against a mock upstream.
---

# Running the BKN API Gateway

A stateless Go proxy that forwards `/api/*` to the BKN Web Service API
(`apimws.bkn.go.id`), forwarding all client headers except an excluded set and
protecting routes with an `X-Api-Key` header.

## Layout

- `cmd/gateway/main.go` — entrypoint, config load, graceful shutdown, `-version`.
- `internal/config` — env-var loading (same names as the original PHP app).
- `internal/gateway` — reverse proxy (`NewHandler`), API-key middleware.
- `internal/server` — routing: `GET /`, `GET /healthz`, `ANY /api/*`.

## Common commands

```bash
cp .env.example .env        # set GATEWAY_API_KEY
go run ./cmd/gateway        # starts on :8000
go test ./... -race         # full test suite
go vet ./...
```

## Smoke test

```bash
# Health
curl -s localhost:8000/            # {"name":"...","status":"running"}
curl -s localhost:8000/healthz     # {"status":"ok"}

# Proxy (expects 401 without the key)
curl -s -o /dev/null -w '%{http_code}\n' localhost:8000/api/apisiasn/1.0/pns/data-utama/1
```

## Behavior to preserve

- `/api/<path>` is forwarded as `/api/<path>` -> upstream `/<path>`.
- The upstream must receive every client header **except** `Host`, `X-Api-Key`,
  `Content-Length`, `Connection`, `Accept-Encoding`, `Postman-Token`,
  `User-Agent`, and `X-Forwarded-*` / `Forwarded`.
- Any upstream transport error returns `502` with
  `{"error":"Gateway Error","message":...}`.
- An empty `GATEWAY_API_KEY` disables auth (parity with PHP); warn at startup.

## Testing against a mock upstream

Point `SIASN_WS_URL` at a local `httptest`/`nc` server and assert forwarded
path, method, headers and body. See `internal/gateway/gateway_test.go`.