package handlers

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"luxehomedesigner/internal/ai"
)

type ToolsHandler struct {
	llm ai.LLMProvider
}

func NewToolsHandler(llm ai.LLMProvider) *ToolsHandler {
	return &ToolsHandler{llm: llm}
}

// RecommendDesign handles POST /api/tools/recommend (WEB-004).
func (h *ToolsHandler) RecommendDesign(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RoomType string `json:"roomType"`
		Style    string `json:"style"`
		Budget   string `json:"budget"`
		Notes    string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid payload")
		return
	}
	concept := fmt.Sprintf("A %s %s concept balancing warm architectural lighting, tactile wall finishes, and functional storage tailored to your %s budget.", req.Style, req.RoomType, req.Budget)
	if _, isFallback := h.llm.(*ai.FallbackProvider); !isFallback {
		prompt := fmt.Sprintf("Suggest an interior design concept and moodboard palette for a %s in %s style with budget %s (all budgets are in Indian Rupees INR / ₹, where L = Lakhs and K = Thousands). Notes: %s",
			req.RoomType, req.Style, req.Budget, req.Notes)
		if resp, err := h.llm.Complete(r.Context(), "You are an interior design concept & moodboard expert at LuxehomeDesigner.", prompt); err == nil && strings.TrimSpace(resp) != "" {
			concept = resp
		}
	}

	imageURL, imageNotice := generateCloudflareImage(r.Context(), req.RoomType, req.Style, req.Budget)

	writeJSON(w, http.StatusOK, map[string]any{
		"concept":     concept,
		"palette":     []string{"Warm Ivory #FAF8F5", "Brushed Brass #A67C52", "Charcoal Slate #2C2A29", "Sage Accent #8A9A86"},
		"imageUrl":    imageURL,
		"imageNotice": imageNotice,
	})
}

func generateCloudflareImage(ctx context.Context, roomType, style, budget string) (string, string) {
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	apiToken := os.Getenv("CLOUDFLARE_API_TOKEN")
	if accountID == "" || apiToken == "" {
		return "", "Cannot generate image currently."
	}

	prompt := fmt.Sprintf("Photorealistic interior design render of a %s in %s style, realistically scaled for a %s Indian Rupees budget, tasteful lighting and practical materials.", roomType, style, budget)
	body, _ := json.Marshal(map[string]any{"prompt": prompt})
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/ai/run/@cf/black-forest-labs/flux-1-schnell", accountID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", "Cannot generate image currently."
	}
	req.Header.Set("Authorization", "Bearer "+apiToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 45 * time.Second}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode >= 400 {
		return "", "Cannot generate image currently."
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil || len(raw) == 0 {
		return "", "Cannot generate image currently."
	}

	if strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		var parsed struct {
			Result struct {
				Image string `json:"image"`
			} `json:"result"`
		}
		if err := json.Unmarshal(raw, &parsed); err == nil && parsed.Result.Image != "" {
			return "data:image/png;base64," + parsed.Result.Image, ""
		}
		return "", "Cannot generate image currently."
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw), ""
}

// EstimateBudget handles POST /api/tools/estimate (WEB-005).
func (h *ToolsHandler) EstimateBudget(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SqFt    float64  `json:"sqFt"`
		Rooms   []string `json:"rooms"`
		Quality string   `json:"quality"` // Standard, Premium, Luxury
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SqFt <= 0 {
		writeError(w, http.StatusBadRequest, "valid sqFt is required")
		return
	}

	rate := 1600.0
	switch req.Quality {
	case "Premium":
		rate = 2400.0
	case "Luxury":
		rate = 3500.0
	}
	roomFactor := 1.0 + float64(len(req.Rooms))*0.05
	estimated := req.SqFt * rate * roomFactor

	writeJSON(w, http.StatusOK, map[string]any{
		"estimatedCost": estimated,
		"currency":      "INR",
		"ratePerSqFt":   rate,
		"quality":       req.Quality,
		"breakdown": map[string]float64{
			"Modular & Carpentry": estimated * 0.45,
			"Civil & False Ceiling": estimated * 0.20,
			"Lighting & Electrical": estimated * 0.15,
			"Finishes & Decor":      estimated * 0.20,
		},
	})
}

// ListTestimonials handles GET /api/testimonials (WEB-008).
func (h *ToolsHandler) ListTestimonials(w http.ResponseWriter, r *http.Request) {
	items := []map[string]any{
		{
			"name":    "Aarav Mehta",
			"project": "3BHK Residence, Bengaluru",
			"rating":  5,
			"quote":   "Thoughtful spatial planning and warm, timeless finishes throughout our home.",
		},
		{
			"name":    "Priya Sharma",
			"project": "Modular Kitchen & Living, Mumbai",
			"rating":  5,
			"quote":   "Seamless consultation experience from concept moodboards to material selection.",
		},
		{
			"name":    "Rohan & Neha Kapoor",
			"project": "Villa Renovation, Pune",
			"rating":  5,
			"quote":   "Transparent milestones and zero compromise on material quality.",
		},
	}
	writeJSON(w, http.StatusOK, items)
}

// GetPortalProject handles GET /api/portal/project (WEB-009).
func (h *ToolsHandler) GetPortalProject(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		code = "LHD-2026-01"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"projectCode": code,
		"clientName":  "Aarav Mehta",
		"status":      "Execution in Progress",
		"progressPct": 68,
		"milestones": []map[string]any{
			{"title": "Concept & 3D Moodboard Approval", "status": "Completed", "payment": "Paid (20%)"},
			{"title": "Material Selection & Civil Work", "status": "Completed", "payment": "Paid (40%)"},
			{"title": "Modular Carpentry & Lighting", "status": "In Progress", "payment": "Due (30%)"},
			{"title": "Final Styling & Handover", "status": "Upcoming", "payment": "Pending (10%)"},
		},
		"activities": []string{
			"Kitchen quartz countertop installation scheduled for Friday",
			"Master bedroom cove lighting testing completed",
		},
	})
}
