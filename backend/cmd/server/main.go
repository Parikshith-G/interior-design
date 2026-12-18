package main

import (
	"log"
	"net/http"
	"os"

	"luxehomedesigner/internal/ai"
	"luxehomedesigner/internal/config"
	"luxehomedesigner/internal/db"
	"luxehomedesigner/internal/handlers"
	"luxehomedesigner/internal/middleware"
	"luxehomedesigner/internal/repository"
)

func main() {
	cfg := config.Load()

	mongoConn, err := db.Connect(cfg.MongoURI, cfg.MongoDBName)
	if err != nil {
		log.Fatalf("failed to initialize MongoDB client: %v", err)
	}

	// Repositories
	leadRepo := repository.NewLeadRepository(mongoConn.DB)
	consultRepo := repository.NewConsultationRepository(mongoConn.DB)
	portfolioRepo := repository.NewPortfolioRepository(mongoConn.DB)
	researchRepo := repository.NewResearchRepository(mongoConn.DB)

	// AI Agents
	llm := ai.NewProvider(cfg.LLMAPIKey, cfg.LLMModel)
	crmAgent := ai.NewCRMAgent(llm)
	researchAgent := ai.NewResearchAgent(llm)

	// Handlers
	portfolioH := handlers.NewPortfolioHandler(portfolioRepo)
	enquiryH := handlers.NewEnquiryHandler(leadRepo, crmAgent)
	consultH := handlers.NewConsultationHandler(consultRepo)
	crmH := handlers.NewCRMHandler(leadRepo, crmAgent)
	researchH := handlers.NewResearchHandler(researchRepo, researchAgent)
	assistantH := handlers.NewAssistantHandler(leadRepo, consultRepo, researchRepo, crmAgent, researchAgent)
	toolsH := handlers.NewToolsHandler(llm)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","service":"LuxehomeDesigner"}`))
	})

	// Customer-Facing APIs
	mux.HandleFunc("GET /api/portfolio", portfolioH.List)
	mux.HandleFunc("POST /api/enquiries", enquiryH.Create)
	mux.HandleFunc("POST /api/consultations", consultH.Create)
	mux.HandleFunc("GET /api/consultations", consultH.List)

	// Owner AI Agent APIs
	mux.HandleFunc("GET /api/crm/leads", crmH.ListLeads)
	mux.HandleFunc("PATCH /api/crm/leads/{id}", crmH.UpdateLead)
	mux.HandleFunc("GET /api/crm/followups", crmH.FollowUps)
	mux.HandleFunc("GET /api/crm/satisfaction", crmH.Satisfaction)
	mux.HandleFunc("POST /api/crm/draft", crmH.DraftMessage)
	mux.HandleFunc("POST /api/research/run", researchH.Run)
	mux.HandleFunc("GET /api/research/reports", researchH.List)
	mux.HandleFunc("POST /api/assistant/query", assistantH.Query)
	mux.HandleFunc("POST /api/tools/recommend", toolsH.RecommendDesign)
	mux.HandleFunc("POST /api/tools/estimate", toolsH.EstimateBudget)
	mux.HandleFunc("GET /api/testimonials", toolsH.ListTestimonials)
	mux.HandleFunc("GET /api/portal/project", toolsH.GetPortalProject)

	// Serve built React frontend in production/Docker if ./static exists
	if _, err := os.Stat("./static"); err == nil {
		mux.Handle("/", http.FileServer(http.Dir("./static")))
	}

	addr := ":" + cfg.Port
	log.Printf("LuxehomeDesigner backend listening on %s", addr)
	if err := http.ListenAndServe(addr, middleware.CORS(cfg.CORSOrigin, mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
