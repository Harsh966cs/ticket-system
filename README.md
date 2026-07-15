# Ticket System

A small backend service for a ticket system: users can register, log in, create
tickets, list their own tickets, view a ticket by id, and move a ticket through
its status lifecycle. Built with Go, `gorilla/mux`, GORM (Postgres), JWT auth,
and bcrypt password hashing.

## Tech stack

- Go 1.22
- [gorilla/mux](https://github.com/gorilla/mux) — routing
- [gorm.io/gorm](https://gorm.io/) + `gorm.io/driver/postgres` — ORM / Postgres
- [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt) — JWT issuing/verification
- `golang.org/x/crypto/bcrypt` — password hashing
- `github.com/joho/godotenv` — loads `.env` for local dev (optional in Docker)

## Project layout

All handlers live in `package main`, split by responsibility rather than by
sub-package, to keep the assignment simple and easy to walk through:

```
main.go              entrypoint: env, DB connection, router, server start
models.go            User / Ticket structs + request/response DTOs
db.go                connectDB(): opens the DB pool once at startup, runs AutoMigrate
auth.go              bcrypt hashing + JWT generate/verify
middleware.go         authenticate(): Bearer token middleware
handlers_health.go    GET /health
handlers_auth.go      POST /auth/register, POST /auth/login
handlers_ticket.go    ticket CRUD + status transitions + ownership checks
response.go           writeJSON / writeError helpers
```

## Environment variables

See `.env.example`. Copy it to `.env` for local runs:

```
DATABASE_URL=host=localhost user=postgres password=postgres dbname=ticketdb port=5432 sslmode=disable
JWT_SECRET=change-me-to-a-long-random-string
```

`DATABASE_URL` is a GORM/pgx-style DSN string (`key=value` pairs), not a URL.

## Running locally (without Docker)

Requires a running Postgres instance and Go 1.22+.

```bash
go mod download
cp .env.example .env   # then edit DATABASE_URL / JWT_SECRET
go run .
```

The server listens on `:8080`.

## Running with Docker

```bash
docker build -t ticket-system .
docker run -p 8080:8080 \
  -e DATABASE_URL="host=<db-host> user=postgres password=postgres dbname=ticketdb port=5432 sslmode=disable" \
  -e JWT_SECRET="change-me-to-a-long-random-string" \
  ticket-system

curl http://localhost:8080/health
# {"status":"ok"}
```

If Postgres is also running in Docker, put both containers on the same
Docker network (or use `docker compose`) and point `DATABASE_URL` at the
Postgres container's service name instead of `localhost`.

## API

All request/response bodies are JSON. Protected routes require:

```
Authorization: Bearer <token>
```

### `GET /health`
Public. Returns `{"status":"ok"}`.

### `POST /auth/register`
Public.
```json
// request
{ "name": "alice", "password": "pass123" }
// response 201
{ "id": 1, "name": "alice" }
```
`409 Conflict` if the name is already taken.

### `POST /auth/login`
Public.
```json
// request
{ "name": "alice", "password": "pass123" }
// response 200
{ "token": "<jwt>" }
```
`401 Unauthorized` on bad credentials (same error either way — the API
doesn't reveal whether the username exists).

### `POST /tickets`
Protected. Creates a ticket owned by the caller; status always starts as `open`.
```json
// request
{ "title": "Printer broken", "description": "Office printer jams" }
// response 201
{ "id": 1, "title": "Printer broken", "description": "Office printer jams",
  "status": "open", "user_id": 1, "created_at": "...", "updated_at": "..." }
```

### `GET /tickets`
Protected. Returns only the caller's own tickets.

### `GET /tickets/{id}`
Protected. Returns the ticket if it belongs to the caller.
Returns `404` (not `403`) if it belongs to someone else, so ticket IDs owned
by other users can't be enumerated/confirmed.

### `PATCH /tickets/{id}/status`
Protected. Body: `{ "status": "in_progress" }`.

Allowed transitions:

```
open -> in_progress -> closed
```

- `closed` is terminal — it can never move back to `open` or `in_progress`.
- Any other transition (e.g. `open -> closed` directly, or setting the same
  status again) returns `400 Bad Request` with a message explaining why.
- An unrecognized status value also returns `400`.

## Design notes / assumptions

- **DB connection opened once at startup**, not per-request, and reused via
  GORM's connection pool.
- **Ownership check returns 404, not 403**, for tickets that exist but belong
  to another user — this avoids leaking which ticket IDs exist.
- **Login errors are deliberately generic** ("invalid name or password")
  whether the username doesn't exist or the password is wrong, to avoid
  username enumeration.
- **JWT claims** include `user_id`, `name`, `iat`, and `exp` (24h expiry).
  The middleware validates the signing algorithm explicitly (HMAC only) so a
  token can't be forged by switching to `alg: none`.
- **Passwords** are hashed with bcrypt (`bcrypt.DefaultCost`) before being
  stored; the raw password is never persisted or returned in any response.
- **Database**: [Neon](https://neon.tech) (free, managed Postgres) is used
  for the deployed instance, since its free tier doesn't expire. Locally,
  any Postgres instance works — see `.env.example`.

## Deployment

- **GitHub repo**: https://github.com/YOUR_USERNAME/ticket-system
- **Deployed application URL**: https://ticket-system-j7ia.onrender.com
- **Public health check URL**: https://ticket-system-j7ia.onrender.com/health

Hosted on [Render](https://render.com) (free web service tier, deployed
directly from the Dockerfile in this repo) with [Neon](https://neon.tech)
as the free managed Postgres database. `DATABASE_URL` and `JWT_SECRET` are
set as environment variables in the Render dashboard, not committed to the
repo.

**Note:** the free Render tier spins down after 15 minutes of inactivity,
so the first request after idling may take 30–60 seconds to respond while
the service wakes back up. Subsequent requests are fast.
