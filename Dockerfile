# Use the official Golang image to create a build artifact.
# This is known as a multi-stage build.
FROM golang:1.21-alpine AS builder

# Set the Current Working Directory inside the container
WORKDIR /app

# We copy the Go module files first to leverage Docker's layer caching.
# This means Docker will only re-download dependencies if go.mod or go.sum has changed.
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code into the container
COPY . .

# Build the Go app
# CGO_ENABLED=0 is important for a static build
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /server ./cmd/api

# Start a new, much smaller image
FROM alpine:latest

# Copy the built binary from the "builder" stage
COPY --from=builder /server /server

# Expose port 8080 to the outside world
EXPOSE 8080

# Command to run the executable
CMD ["/server"]