package handlers

import (
	"ShortPolling/models"
	"ShortPolling/queue"
	"encoding/json"
	"fmt"
	"net/http"
)

type Handler struct {
	Queue *queue.MessageQueue
}

// creates a new handler with message queue
func NewHandler(q *queue.MessageQueue) *Handler {
	return &Handler{Queue: q}
}

// Implements short polling endpoint
func (h *Handler) ShortPollingHandler(w http.ResponseWriter, r *http.Request) {
	// Get last message ID from query parameter
	lastIDStr := r.URL.Query().Get("lastId")
	lastID := 0
	if lastIDStr != "" {
		fmt.Sscanf(lastIDStr, "%d", &lastID)
	}

	// Get messages since last ID (immediately response - no waiting)
	messages := h.Queue.GetMessagesSince(lastID)
	h.respondWithMessages(w, messages)
}

func (h *Handler) SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Content == "" {
		http.Error(w, "Content cannot be empty", http.StatusBadRequest)
		return
	}

	msg := h.Queue.AddMessage(req.Content)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(msg)
}

func (h *Handler) respondWithMessages(w http.ResponseWriter, messages []models.Message) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"messages": messages,
		"count":    len(messages),
	})
}
