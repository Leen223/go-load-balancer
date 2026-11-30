# Go Load Balancer
![Dashboard](dashboard.png)
A simple round-robin HTTP load balancer written in Go, with TCP health checks and Docker support.

## Features

- Round-robin distribution across multiple backends
- Automatic health checks (TCP, every 5 seconds)
- Dead backends are skipped and rejoin automatically when they recover
- Concurrency-safe (atomic counter + RWMutex)
- Runs locally or with Docker Compose
- Live web dashboard at `/dashboard`
- JSON metrics at `/metrics`

## Project structure

```
go-load-balancer/
├── main.go              # the load balancer
├── backend/main.go      # demo backend server
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## Run locally

Start three demo backends (one terminal each):

```
go run ./backend -port 9001
go run ./backend -port 9002
go run ./backend -port 9003
```

Start the load balancer:

```
go run . -port 8090
```

Flags:

| Flag | Default | Description |
|------|---------|-------------|
| `-port` | `8090` | Port the load balancer listens on |
| `-backends` | `http://localhost:9001,http://localhost:9002,http://localhost:9003` | Comma-separated backend URLs |
| `-interval` | `5s` | Health check interval |

## Run with Docker

```
docker compose up --build
```

Stop everything with:

```
docker compose down
```

## Test

```
curl localhost:8090
```

Repeat the request and the responses rotate between the backends.

To test the health check, stop one backend:

```
docker compose stop backend2
```

After the next health check (up to 5 seconds) it is skipped. Start it again with `docker compose start backend2` and it rejoins the rotation.

## How it works

- `Pool.Next()` picks the next alive backend in round-robin order.
- `HealthCheck` dials each backend over TCP on an interval and updates its state.
- `httputil.ReverseProxy` forwards requests. If a request fails, the backend is marked down until the next successful check.

## Ideas for next steps

- HTTP `/health` checks
- Least-connections algorithm
- `/metrics` endpoint with per-backend request counts
