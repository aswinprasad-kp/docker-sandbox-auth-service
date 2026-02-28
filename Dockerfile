# Build Stage
FROM golang:1.26-alpine AS builder

WORKDIR /workspace

# Copy the shared module first so the replace directive works
COPY shared/go.mod shared/go.sum* ./shared/
COPY auth-service/go.mod auth-service/go.sum* ./auth-service/

# Move into the auth-service directory
WORKDIR /workspace/auth-service
# Download dependencies (this layer will be cached unless go.mod changes)
RUN go mod download

#
WORKDIR /workspace
COPY shared/ ./shared/
COPY auth-service/ ./auth-service/

# Copy the rest of the auth code and build
WORKDIR /workspace/auth-service
RUN go build -o auth-server .

# Run Stage
FROM alpine:latest
WORKDIR /root/

COPY --from=builder /workspace/auth-service/auth-server .

COPY shared/database/migrations/ ./migrations/

EXPOSE 8081
CMD ["./auth-server"]