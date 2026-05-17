# HTTP Reverse Proxy & Load Balancer

A production-style HTTP reverse proxy and load balancer written in Go — no frameworks, no external dependencies, standard library only.

```
                    ┌──────────────────────────┐
  Client Request ──►│   Reverse Proxy :9090    │
                    │                          │
                    │  • Path-based routing    │
                    │  • Health checking       │
                    │  • Retry on failure      │
                    │  • TLS termination       │
                    └───────────┬──────────────┘
                                │
             ┌──────────────────┼──────────────────┐
             ▼                  ▼                  ▼
       Backend A           Backend B          Backend C
        :8081               :8082              :8083
```

## Features

**Load Balancing**
- **Round-robin** — cycles evenly across backends; supports per-backend weights
- **Least-connections** — routes each request to the backend with fewest active requests
- **IP-hash** — consistent hashing of client IP for sticky sessions

**Path-Based Routing**
- Different backend pools per URL prefix (`/api`, `/static`, `/`)
- Each route has its own independent load balancing algorithm
- Longest-prefix wins; slash-boundary matching prevents `/api` matching `/apifoo`

**TLS Termination**
- Accepts HTTPS on a configurable port, forwards plain HTTP to backends
- Drop-in cert/key path config — works with Let's Encrypt or self-signed certs

**Health Checking & Fault Tolerance**
- Background goroutine pings every backend on a configurable interval
- Failed backends are removed from rotation automatically
- Recovered backends are re-added automatically

**Retry on Failure**
- On a 5xx response, transparently retries up to 3 times across different backends
- Clients never see a 502 from a transient backend failure
- Non-idempotent requests (POST with a body) are not retried

**Observability**
- Every request logged: method, path, status code, bytes, latency

**Graceful Shutdown**
- SIGINT/SIGTERM drains in-flight requests before exiting (10s timeout)

## Quick Start

**With Docker Compose (no Go required):**

```bash
git clone https://github.com/ryannguyen/proxy
cd proxy
docker compose up
```

```bash
# round-robin across backend1 and backend2
curl http://localhost:9090/api/test

# ip-hash — same backend every time for the same client IP
curl http://localhost:9090/static/file.js

# least-connections across all three backends
curl http://localhost:9090/
```

**Without Docker:**

```bash
go build -o proxy .
./proxy -config config.json
```

To spin up local test backends:

```bash
go build -o testserver/server ./testserver/
./testserver/server -port 8081 &
./testserver/server -port 8082 &
./testserver/server -port 8083 &
```

## Configuration

```json
{
  "listen": ":9090",
  "tls_listen": ":9443",
  "tls_cert": "cert.pem",
  "tls_key": "key.pem",
  "health_check_interval": "10s",
  "health_check_path": "/health",
  "routes": [
    {
      "path": "/api",
      "algorithm": "round-robin",
      "backends": [
        {"url": "http://backend1:8081", "weight": 1},
        {"url": "http://backend2:8082", "weight": 2}
      ]
    },
    {
      "path": "/",
      "algorithm": "least-connections",
      "backends": [
        {"url": "http://backend1:8081"},
        {"url": "http://backend2:8082"}
      ]
    }
  ]
}
```

| Field | Default | Description |
|---|---|---|
| `listen` | `:9090` | HTTP listen address |
| `tls_listen` | — | HTTPS listen address (omit to disable) |
| `tls_cert` / `tls_key` | — | TLS certificate and key paths |
| `health_check_interval` | `10s` | How often to ping backends |
| `health_check_path` | `/health` | Path used for health checks |
| `routes[].algorithm` | `round-robin` | `round-robin`, `least-connections`, or `ip-hash` |
| `backends[].weight` | `1` | Relative weight for round-robin |

## Project Structure

```
proxy/
├── main.go        # startup, route wiring, graceful shutdown
├── config.go      # JSON config loading
├── backend.go     # backend struct, alive flag, connection counter
├── balancer.go    # Balancer interface + round-robin, least-connections, ip-hash
├── proxy.go       # HTTP handler, response buffering, retry logic
├── health.go      # background health checker
├── logger.go      # request logging middleware
└── testserver/    # minimal HTTP server for local testing
```

## Stats

| | |
|---|---|
| Lines of code | 536 |
| External dependencies | 0 |
| Binary size | 9.4 MB (self-contained) |
| Go version | 1.26.3 |
