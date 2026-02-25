# Dockerfile
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main ./main.go

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary dari builder
COPY --from=builder /app/main .

# Copy .env jika ada
COPY --from=builder /app/.env ./

# COPY FOLDER DOCS! (INI YANG KURANG)
COPY --from=builder /app/docs ./docs

# Debug: lihat isi folder setelah copy
RUN echo "=== FILES IN CONTAINER ===" && ls -la
RUN echo "=== DOCS FOLDER ===" && ls -la docs/ || echo "docs folder not found"

EXPOSE 7001

CMD ["./main"]