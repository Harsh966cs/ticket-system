# ---- Build stage ----
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Cache module downloads separately from source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 -> fully static binary, so the runtime image doesn't
# need glibc/libc compatibility to run it.
RUN CGO_ENABLED=0 GOOS=linux go build -o ticket-system .

# ---- Runtime stage ----
FROM alpine:3.20

# Postgres connections need root CA certs (TLS) even without an
# .env file baked in — DATABASE_URL / JWT_SECRET are supplied at
# `docker run` time via -e flags or an env file.
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /app/ticket-system .

EXPOSE 8080

CMD ["./ticket-system"]
