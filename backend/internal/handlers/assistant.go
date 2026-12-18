package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"luxehomedesigner/internal/ai"
	"luxehomedesigner/internal/repository"

	"go.mongodb.org/mongo-driver/bson"
)

type AssistantHandler struct {
	leadRepo      *repository.LeadRepository
	consultRepo   *repository.ConsultationRepository
	researchRepo  *repository.ResearchRepository
	crmAgent      *ai.CRMAgent
	researchAgent *ai.ResearchAgent
}

func NewAssistantHandler(
	leadRepo *repository.LeadRepository,
	consultRepo *repository.ConsultationRepository,
	researchRepo *repository.ResearchRepository,
	crmAgent *ai.CRMAgent,
	researchAgent *ai.ResearchAgent,
) *AssistantHandler {
	return &AssistantHandler{
		leadRepo:      leadRepo,
		consultRepo:   consultRepo,
		researchRepo:  researchRepo,
		crmAgent:      crmAgent,
		researchAgent: researchAgent,
	}
}

// Query handles POST /api/assistant/query (AI-001).
func (h *AssistantHandler) Query(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Query) == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}

	q := strings.ToLower(req.Query)

	if strings.Contains(q, "lead") || strings.Contains(q, "follow") || strings.Contains(q, "customer") || strings.Contains(q, "consultation") || strings.Contains(q, "satisfaction") {
		leads, _ := h.leadRepo.List(r.Context(), bson.M{})
		consultations, _ := h.consultRepo.List(r.Context())
		followUps := h.crmAgent.GetFollowUpInsights(leads)

		answer := fmt.Sprintf(
			"CRM Summary: You currently have %d total leads, %d pending follow-ups, %d inactive leads (>7 days), and %d scheduled consultations.",
			len(leads),
			followUps["pendingCount"],
			followUps["inactiveCount"],
			len(consultations),
		)
		writeJSON(w, http.StatusOK, map[string]any{
			"agent":  "CRM AI Agent",
			"answer": answer,
			"data":   followUps,
		})
		return
	}

	// Route to Interior Design Research Assistant
	report := h.researchAgent.RunWorkflow(r.Context(), "", req.Query)
	if report.Summary != "Servers are currently busy, please wait." {
		_ = h.researchRepo.Save(r.Context(), &report)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"agent":  "Interior Design Research Assistant",
		"answer": report.Summary,
		"report": report,
	})
}
