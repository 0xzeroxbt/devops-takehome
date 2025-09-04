# Service-1 - Web Dashboard

A real-time web dashboard that connects to Service-2 via WebSocket to display aggregated data from all services 
in the system.

## What it does

- Provides a web-based dashboard interface
- Connects to Service-2 via WebSocket on `ws://localhost:8081`
- Displays real-time data streams from Service-3 (random numbers) and Service-4 (timestamps)
- Shows echoed messages from Service-2
- Tracks min/max values from Service-3 numbers
- Allows sending messages to Service-2 for echo testing

## Setup and Run

### Prerequisites

- A modern web browser
- Service-2 running on port 8081

### Configuration

1. Copy the example data file:
   ```bash
   cp data.example.js data.js
   ```

2. (Optional) Modify `data.js` to update the WebSocket URL if Service-2 is running on a different host/port.

### Running

1. Open `index.html` in a web browser:
   ```bash
   open index.html
   ```

2. Click "Start Service" to begin receiving real-time data from the backend services.
