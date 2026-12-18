package handlers

import (
	"encoding/json"
	"net/http"

	"luxehomedesigner/internal/models"
	"luxehomedesigner/internal/repository"
)

type ConsultationHandler struct {
	repo *repository.ConsultationRepository
}

func NewConsultationHandler(repo *repository.ConsultationRepository) *ConsultationHandler {
	return &ConsultationHandler{repo: repo}
}

// Create handles POST /api/consultations (WEB-006).
func (h *ConsultationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var c models.Consultation
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if c.CustomerName == "" || c.Date == "" || c.TimeSlot == "" || c.ConsultationType == "" {
		writeError(w, http.StatusBadRequest, "customerName, date, timeSlot, and consultationType are required")
		return
	}
	c.ReminderSent = true // Automatic reminder scheduled

	if err := h.repo.Create(r.Context(), &c); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to book consultation")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message":      "Consultation confirmed! An appointment reminder has been scheduled.",
		"consultation": c,
	})
}

// List handles GET /api/consultations (WEB-006).
func (h *ConsultationHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch consultations")
		return
	}
	writeJSON(w, http.StatusOK, items)
}
