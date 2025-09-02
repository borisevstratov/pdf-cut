# Stage 1: Build the Go application
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum to download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the application for a Linux environment
# CGO_ENABLED=0 is important for a clean static build
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /pdf-cut .

# Stage 2: Create the final, minimal image
FROM alpine:latest

WORKDIR /root/

# Copy the pre-built binary from the builder stage
COPY --from=builder /pdf-cut .

# Expose port 8080 to the outside world
EXPOSE 8080

# Command to run the executable
CMD ["./pdf-cut"]
