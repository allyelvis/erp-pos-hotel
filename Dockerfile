# --- Build Stage ---
FROM golang:1.23-alpine AS builder

# Set necessary environment variables
ENV CGO_ENABLED=0

# Set the working directory
WORKDIR /app

# Copy go.mod and go.sum to leverage Docker layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application, creating a static binary
RUN go build -ldflags="-w -s" -o api ./cmd/api

# --- Final Stage ---
FROM alpine:latest

# Create a non-root user for security
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# Copy the compiled binary from the builder stage
COPY --from=builder /app/api /app/api

# Expose port 8080 to the outside world
EXPOSE 8080

# Set the user to the non-root user
USER appuser

# Run the binary
CMD ["./api"]
