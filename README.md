# Go REST API Boilerplate

> Production-ready REST API starter in Go — auth, database, Docker, all wired up. Clone and ship.

![CI](https://github.com/yourusername/go-rest-boilerplate/actions/workflows/ci.yml/badge.svg)

## What's included

- Clean Architecture (handler → service → repository)
- JWT authentication (access + refresh tokens)
- PostgreSQL with `pgx/v5` (no ORM, raw SQL)
- Input validation (email format, password length, required fields)
- Rate limiting — 100 req/min per IP, stdlib only
- Request ID on every request (`X-Request-ID` header)
- Structured JSON logging with `slog` (stdlib, Go 1.21+)
- Graceful shutdown with configurable timeouts
- CORS and request logger middleware
- Auto-migration on startup
- Docker + Docker Compose (API + PostgreSQL 16)
- GitHub Actions CI (test + lint)
- Makefile for common tasks

## Project structure

```
.
├── cmd/api/          # Entrypoint (main.go)
├── config/           # Env loader
├── internal/
│   ├── auth/         # JWT service + login/register handlers
│   ├── user/         # User model, repository, service, handlers
│   ├── middleware/   # JWT guard, logger, CORS, rate limiter, request ID
│   └── database/     # Connection + migrations
└── pkg/
    ├── response/     # JSON/error helpers
    └── validate/     # Input validation helpers
```

## Getting started

### 1. Clone and configure

```bash
git clone https://github.com/yourusername/go-rest-boilerplate
cd go-rest-boilerplate

# Rename the module to match your project
# Replace "github.com/yourusername/go-rest-boilerplate" across all .go files and go.mod

cp .env.example .env
# Edit .env — set JWT_SECRET to a long random string
```

### 2. Run with Docker

```bash
make docker-up
```

API available at `http://localhost:8080`.

### 3. Run locally (requires Go 1.22+ and a running PostgreSQL)

```bash
make run
```

## API endpoints

### Health

| Method | Path | Auth |
|--------|------|------|
| GET | `/health` | No |

### Auth

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/auth/register` | No | Create account |
| POST | `/api/auth/login` | No | Login and get tokens |
| POST | `/api/auth/refresh` | No | Refresh access token |

### Users

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/users/me` | Yes | Get current user |
| PUT | `/api/users/me` | Yes | Update profile |
| DELETE | `/api/users/me` | Yes | Delete account |

Protected routes require `Authorization: Bearer <access_token>`.

## Example requests

**Register**
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"John","email":"john@example.com","password":"secret123"}'
```

**Login**
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"secret123"}'
```

**Get profile**
```bash
curl http://localhost:8080/api/users/me \
  -H "Authorization: Bearer <your_access_token>"
```

## Running tests

```bash
make test
```

Tests cover: input validation, JSON responses, JWT middleware, request ID, and rate limiting.

## Makefile targets

| Target | Description |
|--------|-------------|
| `make run` | Start the API server |
| `make build` | Compile to `bin/api` |
| `make test` | Run all tests with race detector |
| `make lint` | Run golangci-lint |
| `make tidy` | Tidy and verify go modules |
| `make docker-up` | Build and start all services |
| `make docker-down` | Stop and remove all services |

## Customizing

| What | Where |
|------|-------|
| Token expiry | `internal/auth/auth.go` → `generateTokenPair` |
| Rate limit (reqs/window) | `cmd/api/main.go` → `middleware.RateLimit(100, time.Minute)` |
| Allowed CORS origins | `internal/middleware/middleware.go` → `CORS` |
| DB migrations | `internal/database/database.go` → `Migrate` |
| Log level | `cmd/api/main.go` — `debug` in development, `info` in production |
| Environment variables | `config/config.go` → `Load` |

## Adding your own domain

1. Create a folder under `internal/yourdomain/`
2. Follow the `user` package as reference: model → repository → service → handler
3. Register your routes in `cmd/api/main.go`

## Tech stack

| | |
|-|-|
| Language | Go 1.22 |
| Router | `net/http` (stdlib, Go 1.22 patterns) |
| Database | PostgreSQL 16 |
| DB driver | `pgx/v5` |
| JWT | `golang-jwt/jwt v5` |
| Password hashing | `bcrypt` |
| Logging | `slog` (stdlib) |
| Config | `godotenv` |
| Container | Docker + Compose |
| CI | GitHub Actions |

## License

MIT
