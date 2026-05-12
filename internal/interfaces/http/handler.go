// Package http exposes the HTTP interface layer (primary adapter).
// Handlers translate HTTP requests into application use-case calls.
package http

import (
	"encoding/json"
	"log"
	"net/http"

	appnotif "github.com/netel/pruebafb/internal/application/notification"
)

// Handler holds references to application services.
type Handler struct {
	notifService *appnotif.Service
}

// NewHandler creates an HTTP handler wired to the given service.
func NewHandler(notifService *appnotif.Service) *Handler {
	return &Handler{notifService: notifService}
}

// ---------- Request / Response DTOs ----------

type sendRequest struct {
	Token string            `json:"token"`
	Title string            `json:"title"`
	Body  string            `json:"body"`
	Data  map[string]string `json:"data,omitempty"`
}

type sendResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type bulkSendRequest struct {
	Tokens []string          `json:"tokens"`
	Title  string            `json:"title"`
	Body   string            `json:"body"`
	Data   map[string]string `json:"data,omitempty"`
}

type bulkSendResponse struct {
	Total   int      `json:"total"`
	Sent    int      `json:"sent"`
	Failed  int      `json:"failed"`
	Errors  []string `json:"errors,omitempty"`
}

// ---------- Handlers ----------

// SendNotification handles POST /api/v1/notifications/send
// Sends a push notification to a single device token.
func (h *Handler) SendNotification(w http.ResponseWriter, r *http.Request) {
	var req sendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, sendResponse{Success: false, Message: "invalid JSON body"})
		return
	}

	err := h.notifService.Send(r.Context(), appnotif.SendRequest{
		Token: req.Token,
		Title: req.Title,
		Body:  req.Body,
		Data:  req.Data,
	})
	if err != nil {
		log.Printf("[WARN] send notification: %v", err)
		writeJSON(w, http.StatusInternalServerError, sendResponse{Success: false, Message: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, sendResponse{Success: true, Message: "notification sent"})
}

// SendBulkNotification handles POST /api/v1/notifications/send-bulk
// Sends the same notification to multiple device tokens.
func (h *Handler) SendBulkNotification(w http.ResponseWriter, r *http.Request) {
	var req bulkSendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, bulkSendResponse{})
		return
	}

	if len(req.Tokens) == 0 {
		writeJSON(w, http.StatusBadRequest, bulkSendResponse{Total: 0})
		return
	}

	result := bulkSendResponse{Total: len(req.Tokens)}

	for _, token := range req.Tokens {
		err := h.notifService.Send(r.Context(), appnotif.SendRequest{
			Token: token,
			Title: req.Title,
			Body:  req.Body,
			Data:  req.Data,
		})
		if err != nil {
			log.Printf("[WARN] bulk send to %s: %v", token, err)
			result.Failed++
			result.Errors = append(result.Errors, err.Error())
		} else {
			result.Sent++
		}
	}

	status := http.StatusOK
	if result.Sent == 0 {
		status = http.StatusInternalServerError
	}
	writeJSON(w, status, result)
}

// HealthCheck handles GET /health
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ---------- helpers ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
