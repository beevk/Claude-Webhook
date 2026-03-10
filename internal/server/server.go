package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"

	"claude-hooks-listener/internal/models"
)

type EventHandler func(event models.HookEvent)

type WebhookServer struct {
	server       *http.Server
	onEvent      EventHandler
	port         int
}

func NewWebhookServer(port int, onEvent EventHandler) *WebhookServer {
	ws := &WebhookServer{
		port:    port,
		onEvent: onEvent,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/hooks/agent-event", ws.handleHookEvent)
	mux.HandleFunc("/health", ws.handleHealth)

	ws.server = &http.Server{
		Addr:    fmt.Sprintf("127.0.0.1:%d", port),
		Handler: mux,
	}

	return ws
}

func (ws *WebhookServer) Start() error {
	listener, err := net.Listen("tcp", ws.server.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", ws.port, err)
	}
	go ws.server.Serve(listener)
	return nil
}

func (ws *WebhookServer) Stop(ctx context.Context) error {
	return ws.server.Shutdown(ctx)
}

func (ws *WebhookServer) handleHookEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var event models.HookEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if ws.onEvent != nil {
		ws.onEvent(event)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (ws *WebhookServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}
