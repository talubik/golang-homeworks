# Task 2 — GitHub Repository Info Service

Distributed system with two microservices: **Gateway** (REST API) and **Collector** (gRPC).

## Architecture

```
Client → [Gateway :8080 REST] → [Collector :50051 gRPC] → GitHub API
```

## Services

### Collector (`:50051`)
- Accepts gRPC requests
- Fetches repository data from GitHub API
- Returns dates in Moscow time (MSK, UTC+3)

### Gateway (`:8080`)
- Accepts REST requests
- Proxies to Collector via gRPC
- Serves Swagger UI at `/swagger/index.html`

## API

```
GET /repo/{owner}/{repo}
```

Example:
```
GET /repo/golang/go
```

Response:
```json
{
  "name": "go",
  "description": "The Go programming language",
  "stars": 125000,
  "forks": 17000,
  "created_at": "29.10.2014 00:18:46 MSK"
}
```

## Quick start

```bash
make run   # docker compose up --build -d
make open  # open Swagger UI in browser
```

```bash
make test  # run all tests
make lint  # run golangci-lint
make fmt   # format code
```

```bash
make down #remove containers and their images
```

## Requirements

- Docker + Docker Compose
- Go 1.26
- golangci-lint (for local linting)
