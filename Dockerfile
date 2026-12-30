# ============================================================================
# Dockerfile untuk aplikasi Go (Gin + GORM + PostgreSQL)
# ============================================================================

# Build stage
FROM golang:1.25-alpine AS builder

# Install git dan ca-certificates (perlu untuk fetch module & HTTPS)
RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Set proxy untuk module download (kosongkan jika tidak perlu proxy)
ENV GOPROXY=https://proxy.golang.org,direct
ENV GOFLAGS=-mod=mod

# Salin go.mod dan go.sum terlebih dahulu untuk cache dependensi
COPY go.mod go.sum ./

# Download dependensi Go
RUN go mod download

# Salin seluruh source code
COPY . .

# Build binary aplikasi
RUN go build -o /todo-list-app ./cmd/server

# Run stage
FROM alpine:3.19

# Install ca-certificates untuk HTTPS
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Salin binary dari builder stage
COPY --from=builder /todo-list-app .

# Expose port aplikasi
EXPOSE 8080

# Jalankan aplikasi
CMD ["./todo-list-app"]
