package handlers

import (
	"net/http"

	"luxehomedesigner/internal/repository"
)

type PortfolioHandler struct {
	repo *repository.PortfolioRepository
}

func NewPortfolioHandler(repo *repository.PortfolioRepository) *PortfolioHandler {
	return &PortfolioHandler{repo: repo}
}

// List handles GET /api/portfolio?category=... (WEB-002).
func (h *PortfolioHandler) List(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	items, err := h.repo.List(r.Context(), category)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load portfolio")
		return
	}
	writeJSON(w, http.StatusOK, items)
}
