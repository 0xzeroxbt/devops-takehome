# Service-3 - Random Number Streaming Service

A Go-based HTTP streaming server that generates and streams random numbers to authenticated clients.

## What it does

- Generates random uint64 numbers continuously
- Streams numbers via HTTP with `text/plain` content type
- Requires Bearer token authentication for access
- Sends numbers at random intervals (20-50ms apart)
- Supports multiple concurrent streaming connections

## Setup and Run

### Prerequisites

- Go 1.21 or later

### Environment Variables

Set the required API token and optional port configurations:

```bash
export API_TOKEN="your-secret-token"

# Optional port configuration
export PORT="8082"              # HTTP streaming server port (default: 8082)
export HEALTH_PORT="9092"       # Health check port (default: 9092)
```

### Running

1. Install dependencies:
   ```bash
   go mod tidy
   ```

2. Run the service:
   ```bash
   go run main.go
   ```

The service will start two HTTP servers:
- Streaming server on the configured PORT (default: 8082)
- Health check server on the configured HEALTH_PORT (default: 9092)

## API Endpoints

- `GET /stream` - HTTP streaming endpoint (requires Bearer authentication)
- `GET /health` - Health check endpoint (on HEALTH_PORT)

## Authentication

Include the Bearer token in the Authorization header:
```bash
curl -H "Authorization: Bearer your-secret-token" http://localhost:8082/stream
```

## Response Format

The streaming endpoint returns plain text with one number per line:
```
18446744073709551615
9223372036854775807
12345678901234567890
...
```

## Ports

- **PORT** (default 8082): HTTP streaming server (main service)
- **HEALTH_PORT** (default 9092): Health check endpoint
