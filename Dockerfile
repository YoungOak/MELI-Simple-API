# Build stage
FROM golang:1.24-alpine AS builder

# Set working directory
WORKDIR /app

# Copy go files
COPY go.mod go.sum main.go ./
COPY service ./service

# Disable cgo features.
ENV CGO_ENABLED=0

# Build the application
RUN GOOS=linux GOARCH=amd64 go build -o /app/api.bin .

# Final stage
FROM gcr.io/distroless/static-debian12:nonroot

# Copy the binary from builder
COPY --chown=nonroot:nonroot --chmod=777 --from=builder /app/api.bin /api.bin

# Copy the database
COPY db.json /db.json

# Expose port
EXPOSE 8080

WORKDIR /

# Run the application
ENTRYPOINT ["/api.bin"]
