package repository

import (
	"context"
	"time"

	"luxehomedesigner/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ResearchRepository struct {
	col *mongo.Collection
}

func NewResearchRepository(db *mongo.Database) *ResearchRepository {
	return &ResearchRepository{col: db.Collection("research_reports")}
}

func (r *ResearchRepository) Save(ctx context.Context, report *models.ResearchReport) error {
	report.CreatedAt = time.Now()
	res, err := r.col.InsertOne(ctx, report)
	if err != nil {
		return err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		report.ID = oid
	}
	return nil
}

func (r *ResearchRepository) List(ctx context.Context) ([]models.ResearchReport, error) {
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(25)
	cur, err := r.col.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var reports []models.ResearchReport
	if err := cur.All(ctx, &reports); err != nil {
		return nil, err
	}
	if reports == nil {
		reports = []models.ResearchReport{}
	}
	return reports, nil
}
