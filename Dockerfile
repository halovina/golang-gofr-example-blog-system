# Stage 1: Build
FROM golang:1.25-alpine AS builder

WORKDIR /app

# --- FIX UTAMA DISINI ---
# Install git dan sertifikat SSL root agar bisa download module via HTTPS
RUN apk add --no-cache git ca-certificates

# Copy go.mod dan go.sum terlebih dahulu agar layer ini ter-cache
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code sisanya
COPY . .
COPY static ./static

# Build binary
# CGO_ENABLED=0 membuat binary static (penting agar jalan mulus di image alpine final)
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/main.go

# Stage 2: Run
FROM alpine:latest

WORKDIR /root/

# Install ca-certificates di image final juga (untuk outbound request app, misal ke external API)
RUN apk --no-cache add ca-certificates

# Copy binary dari stage builder
COPY --from=builder /app/main .
# Assuming your static files are in a 'static' directory relative to your Dockerfile
COPY --from=builder /app/static ./static


# Copy .env jika file tersebut ada (optional, lebih baik via docker-compose environment)
# COPY .env . 

EXPOSE 9000
CMD ["./main"]