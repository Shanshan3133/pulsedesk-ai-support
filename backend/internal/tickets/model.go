package tickets

import (
	"context"
	"time"
)

var (
	Categories = []string{"Bug", "Feature request", "Billing", "Technical", "How-to", "Other"}
	Priorities = []string{"Urgent", "High", "Medium", "Low"}
	Sentiments = []string{"Frustrated", "Negative", "Neutral", "Positive"}
	Statuses   = []string{"open", "in_progress", "resolved", "closed"}
)

type Ticket struct {
	ID             string    `json:"id"`
	Company        string    `json:"company"`
	Subject        string    `json:"subject"`
	Message        string    `json:"message"`
	Channel        string    `json:"channel"`
	Category       string    `json:"category"`
	Priority       string    `json:"priority"`
	Sentiment      string    `json:"sentiment"`
	Status         string    `json:"status"`
	Confidence     int       `json:"confidence"`
	Reason         string    `json:"reason"`
	Draft          string    `json:"draft"`
	AnalysisSource string    `json:"analysis_source"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateInput struct {
	Company string `json:"company"`
	Subject string `json:"subject"`
	Message string `json:"message"`
	Channel string `json:"channel"`
}

type PatchInput struct {
	Category  *string `json:"category"`
	Priority  *string `json:"priority"`
	Sentiment *string `json:"sentiment"`
	Status    *string `json:"status"`
	Draft     *string `json:"draft"`
}

type Filter struct {
	Category string
	Priority string
	Status   string
}

type Analysis struct {
	Category   string `json:"category"`
	Priority   string `json:"priority"`
	Sentiment  string `json:"sentiment"`
	Confidence int    `json:"confidence"`
	Reason     string `json:"reason"`
	Draft      string `json:"draft"`
	Source     string `json:"-"`
}

type Repository interface {
	Health(context.Context) error
	List(context.Context, Filter) ([]Ticket, error)
	Create(context.Context, Ticket) (Ticket, error)
	Update(context.Context, string, PatchInput) (Ticket, error)
}

type Analyzer interface {
	Analyze(context.Context, CreateInput) (Analysis, error)
}

func Valid(value string, allowed []string) bool {
	for _, candidate := range allowed {
		if value == candidate {
			return true
		}
	}
	return false
}
