package handlers

import (
	"encoding/json"
	"net/http"

	"luxehomedesigner/internal/ai"
	"luxehomedesigner/internal/repository"
)

type ResearchHandler struct {
	repo  *repository.ResearchRepository
	agent *ai.ResearchAgent
}

func NewResearchHandler(repo *repository.ResearchRepository, agent *ai.ResearchAgent) *ResearchHandler {
	return &ResearchHandler{repo: repo, agent: agent}
}

// Run handles POST /api/research/run (AI-RESEARCH-001 & AI-RESEARCH-WF-001).
func (h *ResearchHandler) Run(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Topic string `json:"topic"` // Trend, Material, Competitor, Market
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Query == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}

	report := h.agent.RunWorkflow(r.Context(), req.Topic, req.Query)
	if report.Summary != "Servers are currently busy, please wait." {
		_ = h.repo.Save(r.Context(), &report)
	}
	writeJSON(w, http.StatusOK, report)
}

// List handles GET /api/research/reports.
func (h *ResearchHandler) List(w http.ResponseWriter, r *http.Request) {
	reports, err := h.repo.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load research reports")
		return
	}
	writeJSON(w, http.StatusOK, reports)
}
