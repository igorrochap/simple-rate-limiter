# Simple Rate Limiter

A Go-based API gateway that implements rate limiting using the Token Bucket algorithm. It sits in front the backend API and controls request rates per client IP address.

## Features

- **Token Bucket Algorithm**: Smooth rate limiting with configurable capacity and refill rate
- **Reverse Proxy**: Transparently forwards allowed requests to your backend
- **Storage Options**: In-memory or Redis-backed storage
- **Rate Limit Headers**: Returns `X-RateLimit-Limit`, `X-RateLimit-Remaining`, and `X-RateLimit-Retry-After`
- **Graceful Shutdown**: Handles interrupts properly

## How It Works

Clients send requests to the rate limiter gateway instead of directly to the backend. The rate limiter checks if the client has available tokens, and:
- **Allowed**: Forwards the request to the backend
- **Denied**: Returns HTTP 429 with retry-after information

## Running the Rate Limiter

### Using In-Memory Storage

```bash
go run cmd/rate_limiter/main.go \
  -api=https://api.example.com \
  -port=8080 \
  -capacity=10 \
  -rate=60 \
  -storage=memory
```

### Using Redis Storage

First, ensure Redis is running:
```bash
docker run -d -p 6379:6379 redis:latest
```

Then start the rate limiter:
```bash
go run cmd/rate_limiter/main.go \
  -api=https://api.example.com \
  -port=8080 \
  -capacity=10 \
  -rate=60 \
  -storage=redis
```

## Configuration Parameters

- `-api`: Backend API URL (required)
- `-port`: Port for the rate limiter gateway (default: 8080)
- `-capacity`: Maximum number of tokens in the bucket (default: 10)
- `-rate`: Tokens added per minute (default: 1)
- `-storage`: Storage type - `memory` or `redis` (default: memory)

## Example

```bash
# Allow 100 requests per minute
go run cmd/rate_limiter/main.go \
  -api=https://jsonplaceholder.typicode.com \
  -capacity=100 \
  -rate=100
```

Access your API through the gateway:
```bash
curl http://localhost:8080/posts/1
```

## Testing

```bash
go test ./...
```
