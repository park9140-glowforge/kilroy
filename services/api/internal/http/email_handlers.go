package http

import (
	"encoding/json"
	"net/http"

	"gf-software-factory/services/api/internal/events"
)

type sendEmailRequest struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type sendEmailResponse struct {
	Status string `json:"status"`
}

// HandleSendEmail handles POST /api/email/send requests.
// It sends an email via the configured SMTP sender (Mailpit in dev).
func (s *Server) HandleSendEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req sendEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.From == "" || req.To == "" || req.Subject == "" {
		http.Error(w, "from, to, and subject are required", http.StatusBadRequest)
		return
	}

	if err := s.EmailSender.Send(r.Context(), req.From, req.To, req.Subject, req.Body); err != nil {
		http.Error(w, "Failed to send email: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if s.EventStream != nil {
		s.EventStream.Emit(events.Event{
			Type:      "email_sent",
			EmailFrom: req.From,
			EmailTo:   req.To,
			Subject:   req.Subject,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sendEmailResponse{Status: "sent"})
}
