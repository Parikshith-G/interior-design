package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"luxehomedesigner/internal/models"
)

// CRMAgent implements Requirement ID: AI-CRM-001 (CRM-001 to CRM-006).
type CRMAgent struct {
	llm LLMProvider
}

func NewCRMAgent(llm LLMProvider) *CRMAgent {
	return &CRMAgent{llm: llm}
}

// ScoreLead implements CRM-002 (AI Lead Scoring) & CRM-004 (Requirement Understanding).
func (a *CRMAgent) ScoreLead(lead *models.Lead) {
	score := 40
	reasons := []string{}

	if lead.EstimatedBudget >= 1500000 {
		score += 35
		reasons = append(reasons, "high project budget")
	} else if lead.EstimatedBudget >= 500000 {
		score += 20
		reasons = append(reasons, "mid-tier project budget")
	} else if lead.EstimatedBudget > 0 {
		score += 10
		reasons = append(reasons, "entry-level budget specified")
	}

	msgLower := strings.ToLower(lead.Message)
	if strings.Contains(msgLower, "urgent") || strings.Contains(msgLower, "this month") || strings.Contains(msgLower, "ready") {
		score += 15
		reasons = append(reasons, "high purchase readiness")
	}
	if lead.PropertyType != "" {
		score += 5
		reasons = append(reasons, "property type specified")
	}
	if lead.PreferredStyle != "" {
		score += 5
		reasons = append(reasons, "design style preference provided")
	}

	if score > 100 {
		score = 100
	}
	lead.AIScore = score

	if score >= 80 {
		lead.Category = "High-Value"
	} else if score >= 55 {
		lead.Category = "Standard"
	} else {
		lead.Category = "Nurture"
	}

	if len(reasons) == 0 {
		lead.AIScoreReason = "Initial enquiry captured; awaiting detailed requirements."
	} else {
		lead.AIScoreReason = "Scored based on: " + strings.Join(reasons, ", ") + "."
	}

	lead.AISummary = fmt.Sprintf(
		"Lead %s (%s) via %s. Property: %s | Style: %s | Budget: %.0f. %s",
		lead.Name, lead.Category, lead.Source,
		nonEmpty(lead.PropertyType, "Not specified"),
		nonEmpty(lead.PreferredStyle, "Not specified"),
		lead.EstimatedBudget,
		lead.AIScoreReason,
	)
}

// DraftCommunication implements CRM-003 & CRM-006 (Email, WhatsApp, Project Update, Meeting Summary).
func (a *CRMAgent) DraftCommunication(ctx context.Context, lead models.Lead, commType string) string {
	switch strings.ToLower(commType) {
	case "whatsapp":
		return fmt.Sprintf(
			"Hi %s, thank you for reaching out to LuxehomeDesigner! We loved learning about your %s project (%s style). Would you be available for a quick 15-min consultation this week?",
			lead.Name, nonEmpty(lead.PropertyType, "interior design"), nonEmpty(lead.PreferredStyle, "bespoke"),
		)
	case "email":
		return fmt.Sprintf(
			"Subject: Your Interior Design Consultation with LuxehomeDesigner\n\nDear %s,\n\nThank you for your enquiry regarding your %s project. Based on your preference for %s interiors, our design team would be delighted to walk you through tailored concepts and material options.\n\nWarm regards,\nLuxehomeDesigner Team",
			lead.Name, nonEmpty(lead.PropertyType, "home"), nonEmpty(lead.PreferredStyle, "modern luxury"),
		)
	case "update":
		return fmt.Sprintf(
			"Project Update for %s: Concept moodboard and spatial layout review are on track. Next step: material & finish selection.",
			lead.Name,
		)
	case "meeting_summary":
		return fmt.Sprintf(
			"Meeting Summary (%s): Discussed %s requirements, preferred %s aesthetic, and next steps for consultation.",
			lead.Name, nonEmpty(lead.PropertyType, "residential"), nonEmpty(lead.PreferredStyle, "contemporary"),
		)
	default:
		resp, _ := a.llm.Complete(ctx, "You are a CRM assistant for LuxehomeDesigner.", "Draft a follow-up for "+lead.Name)
		return resp
	}
}

// GetFollowUpInsights implements CRM-003 (Pending follow-ups & inactive leads).
func (a *CRMAgent) GetFollowUpInsights(leads []models.Lead) map[string]any {
	now := time.Now()
	pending := []models.Lead{}
	inactive := []models.Lead{}

	for _, l := range leads {
		if l.Status == "New" || l.Status == "Contacted" {
			pending = append(pending, l)
		}
		if now.Sub(l.UpdatedAt) > 7*24*time.Hour && l.Status != "Converted" {
			inactive = append(inactive, l)
		}
	}

	return map[string]any{
		"pendingCount":  len(pending),
		"inactiveCount": len(inactive),
		"pendingLeads":  pending,
		"inactiveLeads": inactive,
	}
}

// AnalyzeSatisfaction implements CRM-005 (Customer Satisfaction Monitoring).
func (a *CRMAgent) AnalyzeSatisfaction(leads []models.Lead) map[string]any {
	positive, neutral, complaints := 0, 0, 0
	complaintNotes := []string{}

	for _, l := range leads {
		switch l.Satisfaction {
		case "Positive":
			positive++
		case "Complaint":
			complaints++
			if l.Feedback != "" {
				complaintNotes = append(complaintNotes, fmt.Sprintf("%s: %s", l.Name, l.Feedback))
			}
		case "Neutral":
			neutral++
		}
	}

	recommendations := []string{
		"Send proactive weekly progress summaries to active leads.",
		"Follow up within 24 hours on any neutral or complaint feedback.",
	}

	return map[string]any{
		"positive":        positive,
		"neutral":         neutral,
		"complaints":      complaints,
		"complaintNotes":  complaintNotes,
		"recommendations": recommendations,
	}
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
