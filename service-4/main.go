package main

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

type WebSocketConn struct {
	conn       net.Conn
	mu         sync.Mutex
	closed     bool
	remoteAddr string
}

func (ws *WebSocketConn) WriteMessage(data []byte) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.closed {
		return fmt.Errorf("connection closed")
	}

	frame := make([]byte, len(data)+2)
	frame[0] = 0x81 // Text frame
	frame[1] = byte(len(data))
	copy(frame[2:], data)

	_, err := ws.conn.Write(frame)
	return err
}

func (ws *WebSocketConn) Close() {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if !ws.closed {
		ws.closed = true
		ws.conn.Close()
	}
}

var (
	connections = make(map[*WebSocketConn]bool)
	connMutex   sync.RWMutex
	apiToken    string
)

func addConnection(conn *WebSocketConn) {
	connMutex.Lock()
	defer connMutex.Unlock()
	connections[conn] = true
}

func removeConnection(conn *WebSocketConn) {
	connMutex.Lock()
	defer connMutex.Unlock()
	delete(connections, conn)
}

func broadcastTimestamp() {
	for {
		delay := time.Duration(rand.Intn(4)+1) * time.Second
		time.Sleep(delay)

		timestamp := map[string]any{
			"timestamp": time.Now().Unix(),
		}

		data, _ := json.Marshal(timestamp)

		connMutex.RLock()
		var toRemove []*WebSocketConn
		for conn := range connections {
			log.Printf("Service-4: Sending timestamp message to client {%s}: %s", conn.remoteAddr, string(data))
			err := conn.WriteMessage(data)
			if err != nil {
				log.Printf("Service-4: Failed to send message to client {%s}, removing connection: %v", conn.remoteAddr, err)
				toRemove = append(toRemove, conn)
			}
		}
		connMutex.RUnlock()

		for _, conn := range toRemove {
			removeConnection(conn)
			conn.Close()
		}
	}
}

func generateWebSocketKey(key string) string {
	h := sha1.New()
	h.Write([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	log.Printf("Service-4: New WebSocket connection attempt from %s", r.RemoteAddr)

	if r.Header.Get("Upgrade") != "websocket" {
		log.Printf("Service-4: Not a websocket upgrade request from %s", r.RemoteAddr)
		http.Error(w, "Not a websocket upgrade", http.StatusBadRequest)
		return
	}

	token := r.URL.Query().Get("token")
	if token != apiToken {
		log.Printf("Service-4: Invalid or missing API token from %s", r.RemoteAddr)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		log.Printf("Service-4: Missing Sec-WebSocket-Key from %s", r.RemoteAddr)
		http.Error(w, "Missing Sec-WebSocket-Key", http.StatusBadRequest)
		return
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Hijacking not supported", http.StatusInternalServerError)
		return
	}

	conn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	acceptKey := generateWebSocketKey(key)
	response := fmt.Sprintf(
		"HTTP/1.1 101 Switching Protocols\r\n"+
			"Upgrade: websocket\r\n"+
			"Connection: Upgrade\r\n"+
			"Sec-WebSocket-Accept: %s\r\n\r\n",
		acceptKey)

	_, err = conn.Write([]byte(response))
	if err != nil {
		conn.Close()
		return
	}

	wsConn := &WebSocketConn{conn: conn, remoteAddr: r.RemoteAddr}
	addConnection(wsConn)
	log.Printf("Service-4: WebSocket connection established with %s", r.RemoteAddr)

	// Keep connection alive and handle close
	go func() {
		defer removeConnection(wsConn)
		defer wsConn.Close()
		defer log.Printf("Service-4: WebSocket connection closed for %s", r.RemoteAddr)

		buffer := make([]byte, 1024)
		for {
			n, err := conn.Read(buffer)
			if err != nil {
				log.Printf("Service-4: Connection read error for %s: %v", r.RemoteAddr, err)
				break
			}
			if n > 0 {
				log.Printf("Service-4: Received message from %s: %d bytes", r.RemoteAddr, n)
			}

			// handle close frame (0x88)
			if buffer[0] == 0x88 {
				log.Printf("Service-4: Close frame received from %s", r.RemoteAddr)
				break
			}
		}
	}()
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	healthPort := os.Getenv("HEALTH_PORT")
	if healthPort == "" {
		healthPort = "9093"
	}

	apiToken = os.Getenv("API_TOKEN")
	if apiToken == "" {
		log.Fatal("Service-4: API_TOKEN environment variable is required")
	}
	log.Printf("Service-4: Starting with API token authentication")

	rand.Seed(time.Now().UnixNano())

	// Start broadcasting goroutine
	go broadcastTimestamp()

	// WebSocket handler on port 8083
	http.HandleFunc("/", handleWebSocket)
	go func() {
		log.Printf("Service-4 WebSocket server starting on :%s", port)
		log.Fatal(http.ListenAndServe(":"+port, nil))
	}()

	// Health check on port 9093
	healthMux := http.NewServeMux()
	healthMux.HandleFunc("/health", healthCheck)
	log.Printf("Service-4 health check starting on :%s", healthPort)
	log.Fatal(http.ListenAndServe(":"+healthPort, healthMux))
}
