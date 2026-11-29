# syntax=docker/dockerfile:1

# ---- Build stage ----
FROM golang:1.26-alpine AS builder

WORKDIR /src

# Download modules first so this layer is cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# Static binary: no cgo, no debug symbols, no local paths baked in.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server .

# ---- Runtime stage ----
# distroless/static has CA certificates (needed to fetch Auth0 keys over HTTPS)
# and tzdata, no shell or package manager, and runs as a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /out/server /app/server

ENV APP_ENV=production \
    PORT=8080 \
    LOG_LEVEL=info

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/app/server"]
