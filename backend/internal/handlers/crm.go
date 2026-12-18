package handlers

import (
	"encoding/json"
	"net/http"

	"luxehomedesigner/internal/ai"
	"luxehomedesigner/internal/repository"

	"go.mongodb.org/mongo-driver/bson"
)

type CRMHandler struct {
	repo     *repository.LeadRepository
	crmAgent *ai.CRMAgent
}

func NewCRMHandler(repo *repository.LeadRepository, crmAgent *ai.CRMAgent) *CRMHandler {
	return &CRMHandler{repo: repo, crmAgent: crmAgent}
}

// ListLeads handles GET /api/crm/leads (CRM-001, CRM-002).
func (h *CRMHandler) ListLeads(w http.ResponseWriter, r *http.Request) {
	leads, err := h.repo.List(r.Context(), bson.M{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load leads")
		return
	}
	writeJSON(w, http.StatusOK, leads)
}

// UpdateLead handles PATCH /api/crm/leads/{id} (CRM-001, CRM-005).
func (h *CRMHandler) UpdateLead(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	update := bson.M{}
	for _, field := range []string{"status", "category", "feedback", "satisfaction"} {
		if v, ok := payload[field]; ok {
			update[field] = v
		}
	}
	if len(update) == 0 {
		writeError(w, http.StatusBadRequest, "no valid fields to update")
		return
	}
	if err := h.repo.Update(r.Context(), id, update); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update lead")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

// FollowUps handles GET /api/crm/followups (CRM-003).
func (h *CRMHandler) FollowUps(w http.ResponseWriter, r *http.Request) {
	leads, err := h.repo.List(r.Context(), bson.M{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load leads")
		return
	}
	writeJSON(w, http.StatusOK, h.crmAgent.GetFollowUpInsights(leads))
}

// Satisfaction handles GET /api/crm/satisfaction (CRM-005).
func (h *CRMHandler) Satisfaction(w http.ResponseWriter, r *http.Request) {
	leads, err := h.repo.List(r.Context(), bson.M{})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load leads")
		return
	}
	writeJSON(w, http.StatusOK, h.crmAgent.AnalyzeSatisfaction(leads))
}

// DraftMessage handles POST /api/crm/draft (CRM-003, CRM-006).
func (h *CRMHandler) DraftMessage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LeadID   string `json:"leadId"`
		CommType string `json:"commType"` // whatsapp, email, update, meeting_summary
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	lead, err := h.repo.GetByID(r.Context(), req.LeadID)
	if err != nil {
		writeError(w, http.StatusNotFound, "lead not found")
		return
	}
	draft := h.crmAgent.DraftCommunication(r.Context(), *lead, req.CommType)
	writeJSON(w, http.StatusOK, map[string]string{"draft": draft})
}
