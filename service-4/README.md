# Service-4 - Timestamp Broadcasting Service

A Go-based WebSocket server that broadcasts Unix timestamps to connected clients at random intervals.

## What it does

- Accepts WebSocket connections with token-based authentication
- Broadcasts current Unix timestamps as JSON messages
- Sends timestamps at random intervals (1-4 seconds apart)
- Manages multiple concurrent WebSocket connections
- Automatically removes failed/disconnected clients

## Setup and Run

### Prerequisites

- Go 1.21 or later

### Environment Variables

Set the required API token and optional port configurations:

```bash
export API_TOKEN="your-secret-token"

# Optional port configuration
export PORT="8083"              # WebSocket server port (default: 8083)
export HEALTH_PORT="9093"       # Health check port (default: 9093)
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
- WebSocket server on the configured PORT (default: 8083)
- Health check server on the configured HEALTH_PORT (default: 9093)

## API Endpoints

- `ws://localhost:PORT/?token=your-token` - WebSocket endpoint with token authentication
- `http://localhost:HEALTH_PORT/health` - Health check endpoint

## Authentication

Include the token as a URL query parameter:
```javascript
const ws = new WebSocket('ws://localhost:8083/?token=your-secret-token');
// Or if using custom PORT: ws://localhost:${PORT}/?token=your-secret-token
```

## Message Format

Broadcasts JSON messages with Unix timestamps:
```json
{
  "timestamp": 1672531200
}
```

## WebSocket Connection

Example JavaScript client:
```javascript
const ws = new WebSocket('ws://localhost:8083/?token=your-token');
ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Received timestamp:', data.timestamp);
  console.log('Date:', new Date(data.timestamp * 1000));
};
```

## Ports

- **PORT** (default 8083): WebSocket server (main service)
- **HEALTH_PORT** (default 9093): Health check endpoint
