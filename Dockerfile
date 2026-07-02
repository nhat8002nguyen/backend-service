FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o backend-service ./cmd/server

# Verify the binary was created
RUN ls -la backend-service

FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/backend-service .

# Make sure the binary is executable
RUN chmod +x backend-service

EXPOSE 8080 9090

# Use the correct binary name
CMD ["./backend-service"]
