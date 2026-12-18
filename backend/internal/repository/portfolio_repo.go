package repository

import (
	"context"
	"time"

	"luxehomedesigner/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type PortfolioRepository struct {
	col *mongo.Collection
}

func NewPortfolioRepository(db *mongo.Database) *PortfolioRepository {
	return &PortfolioRepository{col: db.Collection("portfolio")}
}

func (r *PortfolioRepository) List(ctx context.Context, category string) ([]models.PortfolioItem, error) {
	qCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	filter := bson.M{}
	if category != "" && category != "All" {
		filter["category"] = category
	}
	cur, err := r.col.Find(qCtx, filter)
	if err != nil {
		return filterSeed(defaultPortfolioSeed(), category), nil
	}
	defer cur.Close(qCtx)
	var items []models.PortfolioItem
	if err := cur.All(qCtx, &items); err != nil {
		return filterSeed(defaultPortfolioSeed(), category), nil
	}
	if len(items) == 0 {
		return filterSeed(defaultPortfolioSeed(), category), nil
	}
	return items, nil
}

func filterSeed(items []models.PortfolioItem, category string) []models.PortfolioItem {
	if category == "" || category == "All" {
		return items
	}
	out := []models.PortfolioItem{}
	for _, it := range items {
		if it.Category == category {
			out = append(out, it)
		}
	}
	return out
}

// defaultPortfolioSeed provides AI-generated placeholder portfolio items (WEB-002)
// Strictly excludes project budget and completion details per BRD Section 2.2 & 8.1.
func defaultPortfolioSeed() []models.PortfolioItem {
	now := time.Now()
	return []models.PortfolioItem{
		{
			Title:       "Serene Minimalist Residence",
			Category:    "Residential",
			Description: "Warm oak finishes, travertine accents, and open-plan natural lighting.",
			ImageURL:    "https://images.unsplash.com/photo-1600210492486-724fe5c67fb0?auto=format&fit=crop&w=1200&q=80",
			Style:       "Minimalist Luxury",
			Featured:    true,
			CreatedAt:   now,
		},
		{
			Title:       "Sculptural Modular Kitchen",
			Category:    "Kitchen",
			Description: "Matte charcoal cabinetry with engineered quartz waterfall island.",
			ImageURL:    "https://images.unsplash.com/photo-1556911220-bff31c812dba?auto=format&fit=crop&w=1200&q=80",
			Style:       "Contemporary",
			Featured:    true,
			CreatedAt:   now,
		},
		{
			Title:       "Calm Sanctuary Master Suite",
			Category:    "Bedroom",
			Description: "Layered linen textures, recessed cove lighting, and bespoke headboard.",
			ImageURL:    "https://images.unsplash.com/photo-1616594039964-ae9021a400a0?auto=format&fit=crop&w=1200&q=80",
			Style:       "Modern Classic",
			Featured:    true,
			CreatedAt:   now,
		},
		{
			Title:       "Double-Height Living Lounge",
			Category:    "Living Room",
			Description: "Curated statement chandelier, fluted wall panels, and plush seating.",
			ImageURL:    "https://images.unsplash.com/photo-1600607687939-ce8a6c25118c?auto=format&fit=crop&w=1200&q=80",
			Style:       "Neo-Luxury",
			Featured:    true,
			CreatedAt:   now,
		},
		{
			Title:       "Urban Apartment Transformation",
			Category:    "Before & After",
			Description: "Complete spatial reconfiguration from dated layout to sunlit modern home.",
			ImageURL:    "https://images.unsplash.com/photo-1600585154340-be6161a56a0c?auto=format&fit=crop&w=1200&q=80",
			BeforeURL:   "https://images.unsplash.com/photo-1513694203232-719a280e022f?auto=format&fit=crop&w=900&q=80",
			AfterURL:    "https://images.unsplash.com/photo-1600585154340-be6161a56a0c?auto=format&fit=crop&w=900&q=80",
			Style:       "Transitional",
			Featured:    false,
			CreatedAt:   now,
		},
	}
}
