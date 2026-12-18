package handlers

import (
	"encoding/json"
	"net/http"

	"luxehomedesigner/internal/ai"
	"luxehomedesigner/internal/models"
	"luxehomedesigner/internal/repository"
)

type EnquiryHandler struct {
	repo     *repository.LeadRepository
	crmAgent *ai.CRMAgent
}

func NewEnquiryHandler(repo *repository.LeadRepository, crmAgent *ai.CRMAgent) *EnquiryHandler {
	return &EnquiryHandler{repo: repo, crmAgent: crmAgent}
}

// Create handles POST /api/enquiries (WEB-007 & CRM-001/CRM-002).
func (h *EnquiryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var lead models.Lead
	if err := json.NewDecoder(r.Body).Decode(&lead); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if lead.Name == "" || (lead.Email == "" && lead.Phone == "") {
		writeError(w, http.StatusBadRequest, "name and either email or phone are required")
		return
	}
	if lead.Source == "" {
		lead.Source = "Website"
	}

	// Automatically score and summarize the lead via CRM AI Agent
	h.crmAgent.ScoreLead(&lead)

	if err := h.repo.Create(r.Context(), &lead); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save enquiry")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Thank you for your enquiry! Our LuxehomeDesigner team will contact you shortly.",
		"lead":    lead,
	})
}
