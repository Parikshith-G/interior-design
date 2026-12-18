package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// PortfolioItem represents WEB-002 (excludes budget and completion details per BRD).
type PortfolioItem struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title       string             `bson:"title" json:"title"`
	Category    string             `bson:"category" json:"category"` // Residential, Kitchen, Bedroom, Living Room, Before & After
	Description string             `bson:"description" json:"description"`
	ImageURL    string             `bson:"imageUrl" json:"imageUrl"`
	BeforeURL   string             `bson:"beforeUrl,omitempty" json:"beforeUrl,omitempty"`
	AfterURL    string             `bson:"afterUrl,omitempty" json:"afterUrl,omitempty"`
	Style       string             `bson:"style" json:"style"`
	Featured    bool               `bson:"featured" json:"featured"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
}

// Lead represents WEB-007 & CRM-001..006 customer enquiries and CRM state.
type Lead struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name            string             `bson:"name" json:"name"`
	Email           string             `bson:"email" json:"email"`
	Phone           string             `bson:"phone" json:"phone"`
	Source          string             `bson:"source" json:"source"` // Website, WhatsApp
	PropertyType    string             `bson:"propertyType" json:"propertyType"`
	PreferredStyle  string             `bson:"preferredStyle" json:"preferredStyle"`
	EstimatedBudget float64            `bson:"estimatedBudget" json:"estimatedBudget"`
	Message         string             `bson:"message" json:"message"`
	Category        string             `bson:"category" json:"category"` // High-Value, Standard, Nurture
	Status          string             `bson:"status" json:"status"`     // New, Contacted, Qualified, Converted, Inactive
	AIScore         int                `bson:"aiScore" json:"aiScore"`   // 0-100
	AIScoreReason   string             `bson:"aiScoreReason" json:"aiScoreReason"`
	AISummary       string             `bson:"aiSummary" json:"aiSummary"`
	NextFollowUp    *time.Time         `bson:"nextFollowUp,omitempty" json:"nextFollowUp,omitempty"`
	Feedback        string             `bson:"feedback,omitempty" json:"feedback,omitempty"`
	Satisfaction    string             `bson:"satisfaction,omitempty" json:"satisfaction,omitempty"` // Positive, Neutral, Complaint
	CreatedAt       time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt       time.Time          `bson:"updatedAt" json:"updatedAt"`
}

// Consultation represents WEB-006 appointment bookings.
type Consultation struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	CustomerName     string             `bson:"customerName" json:"customerName"`
	Email            string             `bson:"email" json:"email"`
	Phone            string             `bson:"phone" json:"phone"`
	Date             string             `bson:"date" json:"date"` // YYYY-MM-DD
	TimeSlot         string             `bson:"timeSlot" json:"timeSlot"`
	ConsultationType string             `bson:"consultationType" json:"consultationType"` // Online, Physical
	Notes            string             `bson:"notes" json:"notes"`
	Status           string             `bson:"status" json:"status"` // Confirmed, Completed, Cancelled
	ReminderSent     bool               `bson:"reminderSent" json:"reminderSent"`
	ConfirmationCode string             `bson:"confirmationCode" json:"confirmationCode"`
	CreatedAt        time.Time          `bson:"createdAt" json:"createdAt"`
}

// ResearchReport represents AI-RESEARCH-001 & AI-RESEARCH-WF-001 saved research findings.
type ResearchReport struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Topic           string             `bson:"topic" json:"topic"`       // Trend, Material, Competitor, Market
	Query           string             `bson:"query" json:"query"`
	Summary         string             `bson:"summary" json:"summary"`
	Findings        []string           `bson:"findings" json:"findings"`
	Recommendations []string           `bson:"recommendations" json:"recommendations"`
	NextSteps       []string           `bson:"nextSteps" json:"nextSteps"`
	CostInsights    string             `bson:"costInsights" json:"costInsights"`
	Risks           []string           `bson:"risks" json:"risks"`
	CreatedAt       time.Time          `bson:"createdAt" json:"createdAt"`
}
