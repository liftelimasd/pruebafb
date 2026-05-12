package http

import "net/http"

// NewRouter wires all HTTP routes to their handlers.
func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()

	// Health endpoint
	mux.HandleFunc("GET /health", h.HealthCheck)

	// Notification endpoints
	mux.HandleFunc("POST /api/v1/notifications/send", h.SendNotification)
	mux.HandleFunc("POST /api/v1/notifications/send-bulk", h.SendBulkNotification)

	return mux
}
