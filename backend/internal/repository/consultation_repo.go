package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"luxehomedesigner/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ConsultationRepository struct {
	col *mongo.Collection
}

func NewConsultationRepository(db *mongo.Database) *ConsultationRepository {
	return &ConsultationRepository{col: db.Collection("consultations")}
}

func (r *ConsultationRepository) Create(ctx context.Context, c *models.Consultation) error {
	c.CreatedAt = time.Now()
	if c.Status == "" {
		c.Status = "Confirmed"
	}
	if c.ConfirmationCode == "" {
		c.ConfirmationCode = generateCode()
	}
	res, err := r.col.InsertOne(ctx, c)
	if err != nil {
		return err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		c.ID = oid
	}
	return nil
}

func (r *ConsultationRepository) List(ctx context.Context) ([]models.Consultation, error) {
	opts := options.Find().SetSort(bson.D{{Key: "date", Value: 1}, {Key: "timeSlot", Value: 1}})
	cur, err := r.col.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var items []models.Consultation
	if err := cur.All(ctx, &items); err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.Consultation{}
	}
	return items, nil
}

func generateCode() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return "LHD-" + strings.ToUpper(hex.EncodeToString(b))
}
