package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"pulsedesk/backend/internal/tickets"
)

func TestClaudeUsesMessagesAPIAndParsesAnalysis(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" || r.Header.Get("x-api-key") != "test-key" || r.Header.Get("anthropic-version") != "2023-06-01" {
			t.Fatalf("unexpected Claude request: %s %#v", r.URL.Path, r.Header)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"{\"category\":\"Bug\",\"priority\":\"High\",\"sentiment\":\"Negative\",\"confidence\":88,\"reason\":\"Request failures\",\"draft\":\"We are investigating.\"}"}]}`))
	}))
	defer provider.Close()

	client := NewClaude(ClaudeConfig{APIKey: "test-key", BaseURL: provider.URL, Model: "test-model", Timeout: time.Second})
	analysis, err := client.Analyze(context.Background(), tickets.CreateInput{Company: "Acme", Subject: "Requests fail", Message: "API errors", Channel: "Email"})
	if err != nil {
		t.Fatal(err)
	}
	if analysis.Category != "Bug" || analysis.Confidence != 88 || analysis.Source != "claude" {
		t.Fatalf("unexpected analysis: %+v", analysis)
	}
}

func TestHeuristicDetectsUrgentProductionBug(t *testing.T) {
	analysis, err := (Heuristic{}).Analyze(context.Background(), tickets.CreateInput{Subject: "Production API down", Message: "Urgent: every request returns a 503 error"})
	if err != nil {
		t.Fatal(err)
	}
	if analysis.Category != "Bug" || analysis.Priority != "Urgent" || analysis.Sentiment != "Frustrated" {
		t.Fatalf("unexpected analysis: %+v", analysis)
	}
	if analysis.Draft == "" || analysis.Source != "heuristic" {
		t.Fatalf("expected draft and source, got %+v", analysis)
	}
}

func TestHeuristicDetectsBilling(t *testing.T) {
	analysis, err := (Heuristic{}).Analyze(context.Background(), tickets.CreateInput{Subject: "Duplicate charge", Message: "Our invoice has two platform fees"})
	if err != nil {
		t.Fatal(err)
	}
	if analysis.Category != "Billing" || analysis.Priority != "High" {
		t.Fatalf("unexpected analysis: %+v", analysis)
	}
}
