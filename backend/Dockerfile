# syntax=docker/dockerfile:1.5
# --- Build stage ---
FROM golang:1.24-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates tzdata
ENV GO111MODULE=on \
    GOPROXY=https://proxy.golang.org,https://goproxy.io,direct

# Go modules (paths are relative to the build context, which is backend/)
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    /bin/sh -c 'for i in 1 2 3; do go mod download && exit 0 || echo "go mod download failed, retrying..." && sleep 3; done; exit 1'

# Copy source
COPY . .

# Build static binary
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags "-s -w" -o app ./cmd/main.go

# --- Runtime stage ---
FROM gcr.io/distroless/base-debian11

WORKDIR /app
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
ENV TZ=Etc/UTC
COPY --from=builder /src/app /app/app

# Port
ENV PORT=8080
EXPOSE 8080

# Run
USER nonroot:nonroot
ENTRYPOINT ["/app/app"]


