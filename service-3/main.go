package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

var apiToken string

func streamHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Service-3: New streaming connection attempt from %s", r.RemoteAddr)

	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		log.Printf("Service-3: Missing or invalid Authorization header from %s", r.RemoteAddr)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token != apiToken {
		log.Printf("Service-3: Invalid API token from %s", r.RemoteAddr)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	log.Printf("Service-3: Streaming connection established with %s", r.RemoteAddr)

	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		log.Printf("Service-3: Streaming not supported for %s", r.RemoteAddr)
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	defer log.Printf("Service-3: Streaming connection closed for %s", r.RemoteAddr)

	for {
		randomNum := rand.Uint64()

		_, err := fmt.Fprintf(w, "%d\n", randomNum)
		if err != nil {
			log.Printf("Service-3: Error writing to stream for %s: %v", r.RemoteAddr, err)
			break
		}

		log.Printf("Service-3: Sent number %d to %s", randomNum, r.RemoteAddr)

		flusher.Flush()

		delay := time.Duration(rand.Intn(31)+20) * time.Millisecond
		time.Sleep(delay)
	}
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	healthPort := os.Getenv("HEALTH_PORT")
	if healthPort == "" {
		healthPort = "9092"
	}

	apiToken = os.Getenv("API_TOKEN")
	if apiToken == "" {
		log.Fatal("Service-3: API_TOKEN environment variable is required")
	}
	log.Printf("Service-3: Starting with API token authentication")

	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/stream", streamHandler)
	go func() {
		log.Printf("Service-3 HTTP streaming server starting on :%s", port)
		log.Fatal(http.ListenAndServe(":"+port, nil))
	}()

	healthMux := http.NewServeMux()
	healthMux.HandleFunc("/health", healthCheck)
	log.Printf("Service-3 health check starting on :%s", healthPort)
	log.Fatal(http.ListenAndServe(":"+healthPort, healthMux))
}
