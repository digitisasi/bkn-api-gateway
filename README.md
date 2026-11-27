# BKN Web Service API Gateway (Go)

A server-side proxy for the **BKN Web Service API** (`apimws.bkn.go.id`), written in Go.

This is a Go port of [kanekescom/bkn-api-gateway](https://github.com/kanekescom/bkn-api-gateway)
(originally PHP/Lumen). It keeps the same behavior, environment variables, routes
and response shapes, but ships as a single static binary with no runtime
dependencies, making it trivial to deploy — including to panels like
[EasyPanel](https://easypanel.io/).

## Why this gateway exists

The BKN Web Service API only accepts requests from IP addresses whitelisted by
BKN. Deploy this gateway on a server whose IP **is** whitelisted, then let your
local applications (e.g. SIMPEG) consume the BKN API through it.

```
┌──────────────┐          ┌────────────────────┐          ┌──────────────────────┐
│ Local app    │          │ BKN Gateway (Go)   │          │ BKN Web Service API  │
│ (SIMPEG)     │────────▶│                    │────────▶ │ apimws.bkn.go.id     │
│              │◀────────│                    │◀──────── │ :8243                │
└──────────────┘          └────────────────────┘          └──────────────────────┘
  HTTP request             Forward request                   Response
  + X-Api-Key              + All headers (minus excluded)
  + Authorization
  + Auth
```

The gateway is **stateless** and only acts as a forwarder. Your client is
responsible for obtaining the BKN APIM token (`Authorization`) and SSO token
(`Auth`), then sending them with each request.

## Features

- **Full proxy** — forwards `GET`, `POST`, `PUT`, `PATCH`, `DELETE` and all
  client headers (except a documented exclusion list) to BKN.
- **Stateless & tiny** — single static binary, distroless image, no database.
- **File uploads** — streams `multipart/form-data` and arbitrarily large bodies.
- **API-key protection** — routes are guarded by the `X-Api-Key` header.
- **Health checks** — `GET /` and `GET /healthz` for container platforms.
- **Graceful shutdown** — handles `SIGINT` / `SIGTERM`.
- **Deploy-ready** — Dockerfile, Compose, and an EasyPanel template included.

## Requirements

- Go **1.27+** (to build), or just Docker.
- A server whose public IP is whitelisted by BKN.

## Quick start (local)

```bash
cp .env.example .env      # then set GATEWAY_API_KEY
go run ./cmd/gateway
```

The server listens on `http://localhost:8000`.

```bash
curl -s localhost:8000/healthz
# {"status":"ok"}
```

## Configuration

Configuration is read from environment variables. Names match the original PHP
app, so an existing `.env` keeps working.

| Variable | Description | Default |
| --- | --- | --- |
| `GATEWAY_API_KEY` | Secret protecting the proxy (`X-Api-Key`). Empty disables auth. | *(empty)* |
| `SIASN_WS_URL` | Base URL of the BKN Web Service API | `https://apimws.bkn.go.id:8243` |
| `SIASN_TIMEOUT` | Upstream request timeout in seconds | `60` |
| `SIASN_VERIFY_SSL` | Verify upstream TLS certificate | `true` |
| `APP_NAME` | Name returned by the health endpoint | `BKN Web Service API Gateway` |
| `PORT` | Port to listen on | `8000` |

> **Security:** always set `GATEWAY_API_KEY` in production. When it is empty the
> proxy is open to anyone who can reach it.

## Endpoints

### `GET /` — health / identity

```json
{ "name": "BKN Web Service API Gateway", "status": "running" }
```

### `GET /healthz` — liveness probe

```json
{ "status": "ok" }
```

### `ANY /api/{path}` — proxy

The path after `/api/` is forwarded as-is to `SIASN_WS_URL`.

Client headers:

- `X-Api-Key` — **required** (your gateway API key; stripped before forwarding).
- `Authorization` — `Bearer <apim_token>` (BKN APIM token).
- `Auth` — `bearer <sso_token>` (BKN SSO token).
- Any other header (e.g. `Content-Type`) is forwarded upstream.

Error responses:

| Status | Body | Cause |
| --- | --- | --- |
| `401` | `{"error":"Unauthorized","message":"..."}` | Missing/invalid API key |
| `405` | `{"error":"Unsupported HTTP method: ..."}` | Method not supported (upstream-incompatible) |
| `502` | `{"error":"Gateway Error","message":"..."}` | Upstream unreachable / transport error |

## Usage examples

Replace `https://your-gateway-domain.com` with your deployment URL.

```bash
# GET — PNS main data (SIASN API)
curl -H "X-Api-Key: your-secret-api-key" \
     -H "Authorization: Bearer my_apim_token" \
     -H "Auth: bearer my_sso_token" \
     https://your-gateway-domain.com/api/apisiasn/1.0/pns/data-utama/123456789012345678

# GET — Religion reference (Referensi API)
curl -H "X-Api-Key: your-secret-api-key" \
     -H "Authorization: Bearer my_apim_token" \
     -H "Auth: bearer my_sso_token" \
     https://your-gateway-domain.com/api/referensi_siasn/1/agama

# POST — PNS photo
curl -X POST \
     -H "X-Api-Key: your-secret-api-key" \
     -H "Authorization: Bearer my_apim_token" \
     -H "Auth: bearer my_sso_token" \
     -H "Content-Type: application/json" \
     -d '{"nip":"123456789012345678"}' \
     https://your-gateway-domain.com/api/apisiasn/1.0/pns/photo
```

### Laravel (client) integration

```php
use Illuminate\Support\Facades\Http;

$gateway = Http::baseUrl('https://your-gateway-domain.com/api')
    ->withHeaders([
        'X-Api-Key'     => 'your-secret-api-key',
        'Authorization' => 'Bearer ' . $apimToken,
        'Auth'          => 'bearer ' . $ssoToken,
    ]);

$response = $gateway->get("/apisiasn/1.0/pns/data-utama/{$nip}");
$dataUtama = $response->json();
```

## Path mapping

| BKN API | Via Gateway |
| --- | --- |
| `apimws.bkn.go.id:8243/apisiasn/1.0/pns/data-utama/{nip}` | `your-gateway-domain.com/api/apisiasn/1.0/pns/data-utama/{nip}` |
| `apimws.bkn.go.id:8243/apisiasn/1.0/pns/photo` | `your-gateway-domain.com/api/apisiasn/1.0/pns/photo` |
| `apimws.bkn.go.id:8243/referensi_siasn/1/ref-unor` | `your-gateway-domain.com/api/referensi_siasn/1/ref-unor` |

## Deployment

### Docker

```bash
docker build -t bkn-api-gateway .
docker run -d -p 8000:8000 \
  -e GATEWAY_API_KEY=your-secret-api-key \
  bkn-api-gateway
```

### Docker Compose

```bash
cp .env.example .env      # set GATEWAY_API_KEY
docker compose up -d --build
```

### EasyPanel

EasyPanel needs a source it can pull from. Pick whichever fits you:

| Option | What EasyPanel does | Best when |
| --- | --- | --- |
| **GitHub** | Builds from `owner/repo` | Public repo, want push-to-deploy |
| **Git** | Builds from any Git URL | Self-hosted Git (GitLab/Gitea) |
| **Upload** | Builds from an uploaded zip | Don't want the code public |
| **Docker Image** | Pulls a prebuilt image | CI already builds/pushes an image |

#### A. From this GitHub repo (push-to-deploy)

1. Push this project to GitHub, e.g. `digitisasi/bkn-api-gateway`.
2. Create a **Project**, then **+ New Service → App**.
3. **Source → GitHub**: owner `digitisasi`, repo `bkn-api-gateway`, branch
   `main`, **Build Path** `/`. Enable auto-deploy if you want push-to-deploy.
4. **Build → Dockerfile**, file path `Dockerfile`.
5. **Environment**: add `GATEWAY_API_KEY` (strong secret) and optionally
   `SIASN_WS_URL`, `SIASN_TIMEOUT`, `SIASN_VERIFY_SSL`. Keep `PORT=8000`.
6. **Domains**: add a domain pointed at container port **8000** (HTTPS on).
7. **Deploy**. Health check uses `GET /healthz` on port `8000`.

#### B. From a prebuilt image

Have CI build and push `ghcr.io/digitisasi/bkn-api-gateway:latest`, then set
**Source → Docker Image** to that reference. If the package is private, add
registry credentials. Skip the Build step (image sources aren't built).

#### C. Import as a template

EasyPanel → **Templates → Import (Create from JSON)** and paste
[`easypanel.json`](./easypanel.json). It creates an App service built from the
GitHub repo above. Edit `owner`/`repo` if your fork differs, and replace the
placeholder `GATEWAY_API_KEY` before deploying.

> The container serves plain HTTP; EasyPanel (or your reverse proxy) terminates
> TLS. `PORT` is read from the environment (default `8000`).

### Docker image publishing (optional)

To use option B, the included CI can push an image to GHCR. Add a job step using
`docker/login-action` and `docker/build-push-action` with
`push: true, tags: ghcr.io/digitisasi/bkn-api-gateway:latest`. Alternatively
deploy with option A and skip image publishing entirely.

### One-line summary for any PaaS

- **Image:** static Go binary in `distroless/static` (non-root).
- **Port:** `$PORT` (default `8000`).
- **Health check:** `GET /healthz`.
- **State:** none — no volume, no database; horizontal scaling is safe.

## Development

```bash
make run         # go run ./cmd/gateway
make test        # go test ./... -race
make vet         # go vet ./...
make docker      # build the image
make compose-up  # run via Docker Compose
```

### Project structure

```
.
├── cmd/gateway/main.go         # entrypoint, config, graceful shutdown, -version
├── internal/config/            # env-var configuration
├── internal/gateway/           # reverse proxy + API-key middleware
├── internal/server/            # routing, health endpoints, logging/recovery
├── Dockerfile                  # multi-stage build -> distroless runtime
├── docker-compose.yml
├── easypanel.json              # EasyPanel template
├── .opencode/skills/           # OpenCode agent skills (run, deploy)
└── .env.example
```

### How headers are handled

Client headers are forwarded to BKN **except** the following (to avoid
conflicts and leaking gateway internals), matching the original gateway:

`Host`, `X-Api-Key`, `Content-Length`, `Connection`, `Accept-Encoding`,
`Postman-Token`, `User-Agent`, `X-Forwarded-For`, `X-Real-IP`,
`X-Forwarded-Host`, `X-Forwarded-Port`, `X-Forwarded-Proto`, `Forwarded`.

The client IP is re-attached as `X-Forwarded-For` for upstream audit logs.

## Troubleshooting

| Error | Cause | Fix |
| --- | --- | --- |
| `401` from the gateway | Wrong/missing API key | Check the `X-Api-Key` header and `GATEWAY_API_KEY` |
| `401` from BKN | Expired/invalid token | Client must send fresh `Authorization` and `Auth` tokens |
| `502 Gateway Error` | Cannot reach BKN | Check outbound connectivity and that the server IP is whitelisted by BKN |
| TLS errors upstream | Certificate chain issue | Set `SIASN_VERIFY_SSL=false` only as a last resort |

## License

MIT — see [LICENSE](./LICENSE). Based on
[kanekescom/bkn-api-gateway](https://github.com/kanekescom/bkn-api-gateway).