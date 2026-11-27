---
name: deploy-easypanel
description: Deploy the BKN API Gateway to EasyPanel (or any Docker PaaS). Use when setting up hosting, configuring env vars, health checks, or publishing the Docker image.
---

# Deploying the BKN API Gateway

The gateway is a single static Go binary in a distroless image. It needs no
database, no writable disk, and only reads environment variables.

## Required environment variables

| Variable | Required | Default |
| --- | --- | --- |
| `GATEWAY_API_KEY` | yes (prod) | empty (auth off) |
| `SIASN_WS_URL` | no | `https://apimws.bkn.go.id:8243` |
| `SIASN_TIMEOUT` | no | `60` |
| `SIASN_VERIFY_SSL` | no | `true` |
| `APP_NAME` | no | `BKN Web Service API Gateway` |
| `PORT` | no | `8000` |

## EasyPanel

EasyPanel App services need a source: **GitHub**, **Git**, **Upload** (zip), or
**Docker Image**. Choose one — most people use GitHub for push-to-deploy.

### From GitHub (push-to-deploy)

1. **+ New Service -> App**, name it e.g. `bkn-api-gateway`.
2. **Source -> GitHub**: `owner/repo`, branch `main`, **Build Path** `/`,
   enable auto-deploy.
3. **Build -> Dockerfile**, file `Dockerfile`.
4. **Environment**: set `GATEWAY_API_KEY` (strong secret); optionally
   `SIASN_WS_URL`, `SIASN_TIMEOUT`, `SIASN_VERIFY_SSL`. Keep `PORT=8000`.
5. **Domains**: point a domain at container port **8000** with HTTPS enabled.
6. **Deploy** (saving settings alone does not deploy). Health: `GET /healthz`.

### From a prebuilt image

**Source -> Docker Image** with `ghcr.io/digitisasi/bkn-api-gateway:latest`
(add registry credentials if private). No Build step for image sources.

### From an upload

**Source -> Upload** a `.zip` of the repo, then **Build -> Dockerfile**.

### Template import

`easypanel.json` uses EasyPanel's real template schema
(`{"services":[{"type":"app","data":{...}}]}`). Import via
**Templates -> Create from JSON**, then fix `source.owner`/`repo` and set a real
`GATEWAY_API_KEY`. `env` must be a newline-separated string, not an array.

## Docker / Compose

```bash
cp .env.example .env   # set GATEWAY_API_KEY
docker compose up -d --build
curl localhost:8000/healthz
```

## Platform notes

- Most PaaS inject `PORT`; the app binds `0.0.0.0:$PORT` automatically.
- The image runs as non-root (`nonroot:nonroot`, uid 65532).
- No persistent volume is needed; scaling is safe because it is stateless.
- The host IP must be whitelisted by BKN, or the upstream will refuse calls.

## Verifying a deployment

```bash
curl -s https://your-domain/healthz
curl -s -H 'X-Api-Key: <key>' \
     -H 'Authorization: Bearer <apim>' \
     -H 'Auth: bearer <sso>' \
     https://your-domain/api/apisiasn/1.0/pns/data-utama/<nip>
```