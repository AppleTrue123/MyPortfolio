# Multi-stage build for full-stack portfolio app
FROM node:18-alpine AS frontend-builder

# Set working directory for frontend
WORKDIR /app/frontend

# Copy frontend package files
COPY frontend/package*.json ./

# Install frontend dependencies
RUN npm ci --only=production

# Copy frontend source
COPY frontend/ .

# Build frontend
RUN npm run build

# Go backend stage
FROM golang:1.21-alpine AS backend-builder

# Install git and ca-certificates
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory for backend
WORKDIR /app/backend

# Copy go mod files
COPY backend/go.mod backend/go.sum ./

# Download dependencies
RUN go mod download

# Copy backend source
COPY backend/ .

# Build backend binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o portfolio-backend ./cmd/main.go

# Final stage
FROM alpine:latest

# Install ca-certificates and timezone data
RUN apk --no-cache add ca-certificates tzdata

# Create app directory
WORKDIR /app

# Copy built frontend
COPY --from=frontend-builder /app/frontend/.next/standalone ./
COPY --from=frontend-builder /app/frontend/.next/static ./.next/static
COPY --from=frontend-builder /app/frontend/public ./public

# Copy backend binary
COPY --from=backend-builder /app/backend/portfolio-backend ./

# Copy Firebase service account key (if exists)
COPY --from=backend-builder /app/backend/firebaseKey/ ./firebaseKey/

# Create non-root user
RUN addgroup -g 1001 -S nodejs && \
    adduser -S nextjs -u 1001

# Change ownership
RUN chown -R nextjs:nodejs /app
USER nextjs

# Expose port
EXPOSE 3000

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:3000/api/health || exit 1

# Start script that runs both frontend and backend
COPY start.sh ./
RUN chmod +x start.sh

CMD ["./start.sh"]
