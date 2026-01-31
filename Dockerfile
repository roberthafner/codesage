# Use an official Go image as a parent image
FROM golang:1.25-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum to download dependencies
COPY go.mod .
COPY go.sum .

# Download Go modules
RUN go mod download

# Copy the source code to the container
COPY . .

# Build the Go application
RUN go build -o ingestion-service ./cmd/ingestion-service/main.go

# Create a minimal final image
FROM alpine:latest

WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /app/ingestion-service .

# Expose port 8081
EXPOSE 8081

# Command to run the application
CMD ["./ingestion-service"]
