package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type WebSocketConn struct {
	conn   net.Conn
	mu     sync.Mutex
	closed bool
}

type ConnectionManager struct {
	clientConn   *WebSocketConn
	service3Done chan bool
	service4Done chan bool
	clientDone   chan bool
	mu           sync.Mutex
}

var (
	service3URL     string
	service4Address string
)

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

func (ws *WebSocketConn) ReadMessage() ([]byte, error) {
	if ws.closed {
		return nil, fmt.Errorf("connection closed")
	}

	header := make([]byte, 2)
	_, err := ws.conn.Read(header)
	if err != nil {
		return nil, err
	}

	payloadLen := int(header[1] & 0x7F)
	masked := (header[1] & 0x80) != 0

	var maskKey []byte
	if masked {
		maskKey = make([]byte, 4)
		_, err := ws.conn.Read(maskKey)
		if err != nil {
			return nil, err
		}
	}

	payload := make([]byte, payloadLen)
	_, err = ws.conn.Read(payload)
	if err != nil {
		return nil, err
	}

	if masked {
		for i := 0; i < len(payload); i++ {
			payload[i] ^= maskKey[i%4]
		}
	}

	if header[0]&0x0F == 0x08 {
		return nil, fmt.Errorf("close frame received")
	}

	return payload, nil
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
	service3Token string
	service4Token string
)

func generateWebSocketKey(key string) string {
	h := sha1.New()
	h.Write([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func connectToService3(connMgr *ConnectionManager) {
	log.Printf("Service-2: Starting connection to service-3")
	defer func() {
		log.Printf("Service-2: Stopping connection to service-3")
		connMgr.service3Done <- true
	}()

	for {
		select {
		case <-connMgr.clientDone:
			log.Printf("Service-2: Client disconnected, closing service-3 connection")
			return
		default:
		}
		req, err := http.NewRequest("GET", service3URL, nil)
		if err != nil {
			log.Printf("Service-2: Failed to create request for service-3: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}
		req.Header.Set("Authorization", "Bearer "+service3Token)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Service-2: Failed to connect to service-3: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		log.Printf("Service-2: Connected to service-3")

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			data := map[string]interface{}{
				"service": "service-3",
				"data":    strings.TrimSpace(scanner.Text()),
			}

			jsonData, _ := json.Marshal(data)
			log.Printf("Service-2: Forwarding service-3 data to client: %s", string(jsonData))
			err := connMgr.clientConn.WriteMessage(jsonData)
			if err != nil {
				log.Printf("Service-2: Failed to send service-3 data to client: %v", err)
				resp.Body.Close()
				return
			}
		}

		resp.Body.Close()
		log.Printf("Service-2: Connection to service-3 lost, reconnecting...")
		time.Sleep(1 * time.Second)
	}
}

func connectToService4(connMgr *ConnectionManager) {
	log.Printf("Service-2: Starting connection to service-4")
	defer func() {
		log.Printf("Service-2: Stopping connection to service-4")
		connMgr.service4Done <- true
	}()

	for {
		select {
		case <-connMgr.clientDone:
			log.Printf("Service-2: Client disconnected, closing service-4 connection")
			return
		default:
		}
		conn, err := net.Dial("tcp", service4Address)
		if err != nil {
			log.Printf("Service-2: Failed to connect to service-4: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		key := base64.StdEncoding.EncodeToString([]byte("service2client"))
		handshake := fmt.Sprintf(
			"GET /?token=%s HTTP/1.1\r\n"+
				"Host: localhost:8083\r\n"+
				"Upgrade: websocket\r\n"+
				"Connection: Upgrade\r\n"+
				"Sec-WebSocket-Key: %s\r\n"+
				"Sec-WebSocket-Version: 13\r\n\r\n", service4Token, key)

		_, err = conn.Write([]byte(handshake))
		if err != nil {
			conn.Close()
			continue
		}

		buffer := make([]byte, 1024)
		_, err = conn.Read(buffer)
		if err != nil {
			log.Printf("Service-2: Failed to read handshake response from service-4: %v", err)
			conn.Close()
			continue
		}

		log.Printf("Service-2: Connected to service-4")

		for {
			frame := make([]byte, 1024)
			n, err := conn.Read(frame)
			if err != nil {
				log.Printf("Service-2: Error reading from service-4: %v", err)
				break
			}

			if n >= 2 {
				payloadLen := int(frame[1] & 0x7F)
				if n >= 2+payloadLen {
					payload := frame[2 : 2+payloadLen]

					var timestampData map[string]any
					if json.Unmarshal(payload, &timestampData) == nil {
						data := map[string]any{
							"service": "service-4",
							"data":    timestampData,
						}

						jsonData, _ := json.Marshal(data)
						log.Printf("Service-2: Forwarding service-4 data to client: %s", string(jsonData))
						err := connMgr.clientConn.WriteMessage(jsonData)
						if err != nil {
							log.Printf("Service-2: Failed to send service-4 data to client: %v", err)
							conn.Close()
							return
						}
					}
				}
			}
		}

		conn.Close()
		log.Printf("Service-2: Connection to service-4 lost, reconnecting...")
		time.Sleep(1 * time.Second)
	}
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	log.Printf("Service-2: New WebSocket connection attempt from %s", r.RemoteAddr)

	if r.Header.Get("Upgrade") != "websocket" {
		log.Printf("Service-2: Not a websocket upgrade request from %s", r.RemoteAddr)
		http.Error(w, "Not a websocket upgrade", http.StatusBadRequest)
		return
	}

	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		log.Printf("Service-2: Missing Sec-WebSocket-Key from %s", r.RemoteAddr)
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

	wsConn := &WebSocketConn{conn: conn}
	log.Printf("Service-2: WebSocket connection established with %s", r.RemoteAddr)

	// Create connection manager
	connMgr := &ConnectionManager{
		clientConn:   wsConn,
		service3Done: make(chan bool, 1),
		service4Done: make(chan bool, 1),
		clientDone:   make(chan bool, 1),
	}

	go connectToService3(connMgr)
	go connectToService4(connMgr)

	go func() {
		defer wsConn.Close()
		defer log.Printf("Service-2: WebSocket connection closed for %s", r.RemoteAddr)
		defer func() {
			close(connMgr.clientDone)
			log.Printf("Service-2: Signaling service connections to close for client %s", r.RemoteAddr)
		}()

		for {
			message, err := wsConn.ReadMessage()
			if err != nil {
				if err.Error() == "close frame received" {
					log.Printf("Service-2: Close frame received from client %s", r.RemoteAddr)
				} else {
					log.Printf("Service-2: Error reading message from client %s: %v", r.RemoteAddr, err)
				}
				break
			}

			log.Printf("Service-2: Received message from client %s: %s", r.RemoteAddr, string(message))

			response := map[string]any{
				"service": "service-2",
				"data":    string(message),
			}

			jsonData, _ := json.Marshal(response)
			log.Printf("Service-2: Echoing message back to client %s: %s", r.RemoteAddr, string(jsonData))
			err = wsConn.WriteMessage(jsonData)
			if err != nil {
				log.Printf("Service-2: Error sending echo message to client %s: %v", r.RemoteAddr, err)
				break
			}
		}
	}()

	go func() {
		<-connMgr.service3Done
		<-connMgr.service4Done
		log.Printf("Service-2: All service connections closed for client %s", r.RemoteAddr)
	}()

	select {}
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	healthPort := os.Getenv("HEALTH_PORT")
	if healthPort == "" {
		healthPort = "9091"
	}

	service3Token = os.Getenv("SERVICE3_API_TOKEN")
	if service3Token == "" {
		log.Fatal("Service-2: SERVICE3_API_TOKEN environment variable is required")
	}

	service4Token = os.Getenv("SERVICE4_API_TOKEN")
	if service4Token == "" {
		log.Fatal("Service-2: SERVICE4_API_TOKEN environment variable is required")
	}

	service3URL = os.Getenv("SERVICE3_URL")
	if service3URL == "" {
		log.Fatal("Service-2: SERVICE3_URL environment variable is required")
	}

	service4Address = os.Getenv("SERVICE4_ADDRESS")
	if service4Address == "" {
		log.Fatal("Service-2: SERVICE4_ADDRESS environment variable is required")
	}

	log.Printf("Service-2: Starting with API tokens for service-3 and service-4")

	http.HandleFunc("/", handleWebSocket)
	go func() {
		log.Printf("Service-2 WebSocket proxy starting on :%s", port)
		log.Fatal(http.ListenAndServe(":"+port, nil))
	}()

	healthMux := http.NewServeMux()
	healthMux.HandleFunc("/health", healthCheck)
	log.Printf("Service-2 health check starting on :%s", healthPort)
	log.Fatal(http.ListenAndServe(":"+healthPort, healthMux))
}
