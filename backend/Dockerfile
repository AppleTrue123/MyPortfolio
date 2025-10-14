# --- Build stage ---
FROM golang:1.24-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates tzdata

# Go modules
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copy source
COPY backend/ .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmd/main.go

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


