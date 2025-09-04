# Service-2 - WebSocket Proxy

A Go-based WebSocket proxy server that acts as a central hub, aggregating data from Service-3 and Service-4 and 
forwarding it to connected clients.

## What it does

- Provides WebSocket endpoint for client connections
- Connects to Service-3 via HTTP streaming with Bearer token authentication
- Connects to Service-4 via WebSocket with token-based authentication  
- Forwards real-time data from both services to connected clients
- Echoes messages sent by clients back to them
- Manages connection lifecycle and automatic reconnection

## Architecture

```
Client (Service-1) <--WebSocket--> Service-2 <--HTTP Stream--> Service-3
                                             <--WebSocket----> Service-4
```

## Setup and Run

### Prerequisites

- Go 1.21 or later

### Environment Variables

Set the required API tokens and optional port configurations:

```bash
export SERVICE3_API_TOKEN="your-service3-token"
export SERVICE4_API_TOKEN="your-service4-token"

export SERVICE3_URL="http://localhost:8082/stream"  # Service-3 URL
export SERVICE4_ADDRESS="localhost:8083"            # Service-4 Address

# Optional port configuration
export PORT="8081"              # WebSocket server port (default: 8081)
export HEALTH_PORT="9091"       # Health check port (default: 9091)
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
- WebSocket server on the configured PORT (default: 8081)
- Health check server on the configured HEALTH_PORT (default: 9091)

## API Endpoints

- `ws://localhost:8081/` - WebSocket endpoint for client connections
- `http://localhost:9091/health` - Health check endpoint

## Message Format

All messages forwarded to clients use this JSON format:
```json
{
  "service": "service-3|service-4|service-2",
  "data": "message content or data object"
}
```

## Dependencies

- Service-3 (HTTP streaming)
- Service-4 (WebSocket)
- Valid API tokens for both services

## Ports

- **PORT** (default 8081): WebSocket server (main service)
- **HEALTH_PORT** (default 9091): Health check endpoint
