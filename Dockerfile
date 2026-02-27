FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

# Copy seluruh source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main ./main.go

FROM alpine:latest

# ca-certificates dibutuhkan untuk HTTPS outbound calls
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary dari builder
COPY --from=builder /app/main .

# Copy docs untuk Swagger UI
COPY --from=builder /app/docs ./docs

EXPOSE 7001

CMD ["./main"]