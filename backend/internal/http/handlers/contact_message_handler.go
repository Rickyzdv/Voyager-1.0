// internal/http/handlers/contact_message_handler.go
package handlers

import (
	"backend/internal/service"
	"encoding/json"
	"net/http"
)

type ContactMessageHandler struct {
	svc *service.ContactMessageService
}

func NewContactMessageHandler(svc *service.ContactMessageService) *ContactMessageHandler {
	return &ContactMessageHandler{svc: svc}
}

type createContactRequest struct {
	Name          string `json:"name"`
	Email         string `json:"email"`
	Subject       string `json:"subject"`
	Message       string `json:"message"`
	AcceptsPolicy bool   `json:"accepts_policy"`
}

func (h *ContactMessageHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createContactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Email == "" || req.Message == "" {
		http.Error(w, "name, email and message are required", http.StatusBadRequest)
		return
	}

	input := service.CreateContactInput{
		Name:          req.Name,
		Email:         req.Email,
		Subject:       req.Subject,
		Message:       req.Message,
		AcceptsPolicy: req.AcceptsPolicy,
	}

	msg, err := h.svc.Create(input)
	if err != nil {
		http.Error(w, "could not save message", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(msg)
}
