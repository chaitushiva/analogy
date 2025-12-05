# Stage 1: The Builder Stage
FROM golang:1.21-alpine AS builder

# Set the working directory
WORKDIR /app

# Copy the Go code and build the executable binary
COPY main.go .

# Build the Go application
RUN go build -o palantir-aip-demo main.go

# Stage 2: The Final, Minimal Runtime Stage
FROM alpine:latest

# Set the working directory
WORKDIR /root/

# Copy the built binary from the builder stage
COPY --from=builder /app/palantir-aip-demo .

# Expose the port the web server is listening on
EXPOSE 8080

# Command to run the executable
CMD ["./palantir-aip-demo"]