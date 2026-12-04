# Stage 1: Build the Go binary
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Copy dependency files first to leverage Docker layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build GO app
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/api

# Stage 2: Create a minimal runtime image
FROM alpine:3

# Create the runtime user before switching away from root.
RUN addgroup -S app && adduser -S -G app app

WORKDIR /app

# Copy only the compiled binary from the builder stage
COPY --from=builder --chown=app:app /app/server ./server

# Run as a non-root user for better security
USER app:app

# Expose your application port (adjust if needed)
EXPOSE 8080

ENTRYPOINT ["/app/server"]
