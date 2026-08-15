package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pulsedesk/backend/internal/tickets"
)

type fakeStore struct{ items []tickets.Ticket }

func (f *fakeStore) Health(context.Context) error { return nil }
func (f *fakeStore) List(_ context.Context, _ tickets.Filter) ([]tickets.Ticket, error) {
	return f.items, nil
}
func (f *fakeStore) Create(_ context.Context, ticket tickets.Ticket) (tickets.Ticket, error) {
	f.items = append(f.items, ticket)
	return ticket, nil
}
func (f *fakeStore) Update(_ context.Context, id string, input tickets.PatchInput) (tickets.Ticket, error) {
	ticket := f.items[0]
	if input.Status != nil {
		ticket.Status = *input.Status
	}
	return ticket, nil
}

type fakeAnalyzer struct{}

func (fakeAnalyzer) Analyze(context.Context, tickets.CreateInput) (tickets.Analysis, error) {
	return tickets.Analysis{Category: "Bug", Priority: "Urgent", Sentiment: "Frustrated", Confidence: 94, Reason: "production outage", Draft: "We are investigating.", Source: "test"}, nil
}

func TestCreateAndListTicket(t *testing.T) {
	store := &fakeStore{}
	handler := New(Dependencies{Store: store, Analyzer: fakeAnalyzer{}, AllowedOrigins: []string{"http://localhost:3000"}})
	body, _ := json.Marshal(tickets.CreateInput{Company: "Northstar", Subject: "API down", Message: "Production is unavailable", Channel: "Slack"})
	request := httptest.NewRequest(http.MethodPost, "/tickets", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", response.Code, response.Body.String())
	}
	if len(store.items) != 1 || store.items[0].AnalysisSource != "test" {
		t.Fatalf("ticket was not saved: %+v", store.items)
	}

	listResponse := httptest.NewRecorder()
	handler.ServeHTTP(listResponse, httptest.NewRequest(http.MethodGet, "/tickets", nil))
	if listResponse.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", listResponse.Code)
	}
}

func TestRejectsInvalidPatch(t *testing.T) {
	handler := New(Dependencies{Store: &fakeStore{items: []tickets.Ticket{{ID: "TKT-1"}}}, Analyzer: fakeAnalyzer{}})
	request := httptest.NewRequest(http.MethodPatch, "/tickets/TKT-1", bytes.NewBufferString(`{"priority":"Critical"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.Code)
	}
}
