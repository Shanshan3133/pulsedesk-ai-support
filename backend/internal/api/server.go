package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"pulsedesk/backend/internal/store"
	"pulsedesk/backend/internal/tickets"
)

type Dependencies struct {
	Store          tickets.Repository
	Analyzer       tickets.Analyzer
	AllowedOrigins []string
}

type server struct {
	store          tickets.Repository
	analyzer       tickets.Analyzer
	allowedOrigins map[string]bool
}

func New(deps Dependencies) http.Handler {
	s := &server{store: deps.Store, analyzer: deps.Analyzer, allowedOrigins: make(map[string]bool)}
	for _, origin := range deps.AllowedOrigins {
		s.allowedOrigins[origin] = true
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /tickets", s.listTickets)
	mux.HandleFunc("POST /tickets", s.createTicket)
	mux.HandleFunc("PATCH /tickets/{id}", s.updateTicket)
	return s.recoverPanic(s.cors(mux))
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Health(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) listTickets(w http.ResponseWriter, r *http.Request) {
	filter := tickets.Filter{Category: r.URL.Query().Get("category"), Priority: r.URL.Query().Get("priority"), Status: r.URL.Query().Get("status")}
	if filter.Category != "" && !tickets.Valid(filter.Category, tickets.Categories) || filter.Priority != "" && !tickets.Valid(filter.Priority, tickets.Priorities) || filter.Status != "" && !tickets.Valid(filter.Status, tickets.Statuses) {
		writeError(w, http.StatusBadRequest, "invalid filter")
		return
	}
	items, err := s.store.List(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list tickets")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tickets": items, "count": len(items)})
}

func (s *server) createTicket(w http.ResponseWriter, r *http.Request) {
	var input tickets.CreateInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	input.Company = strings.TrimSpace(input.Company)
	input.Subject = strings.TrimSpace(input.Subject)
	input.Message = strings.TrimSpace(input.Message)
	input.Channel = strings.TrimSpace(input.Channel)
	if input.Company == "" || input.Subject == "" || input.Message == "" {
		writeError(w, http.StatusBadRequest, "company, subject, and message are required")
		return
	}
	if input.Channel == "" {
		input.Channel = "Email"
	}
	if len(input.Subject) > 240 || len(input.Message) > 12000 {
		writeError(w, http.StatusBadRequest, "ticket content is too long")
		return
	}

	analysis, err := s.analyzer.Analyze(r.Context(), input)
	if err != nil {
		writeError(w, http.StatusBadGateway, "ticket analysis failed")
		return
	}
	now := time.Now().UTC()
	ticket := tickets.Ticket{ID: newID(), Company: input.Company, Subject: input.Subject, Message: input.Message, Channel: input.Channel, Category: analysis.Category, Priority: analysis.Priority, Sentiment: analysis.Sentiment, Status: "open", Confidence: analysis.Confidence, Reason: analysis.Reason, Draft: analysis.Draft, AnalysisSource: analysis.Source, CreatedAt: now, UpdatedAt: now}
	created, err := s.store.Create(r.Context(), ticket)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save ticket")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *server) updateTicket(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "ticket id is required")
		return
	}
	var input tickets.PatchInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if input.Category != nil && !tickets.Valid(*input.Category, tickets.Categories) || input.Priority != nil && !tickets.Valid(*input.Priority, tickets.Priorities) || input.Sentiment != nil && !tickets.Valid(*input.Sentiment, tickets.Sentiments) || input.Status != nil && !tickets.Valid(*input.Status, tickets.Statuses) {
		writeError(w, http.StatusBadRequest, "unsupported update value")
		return
	}
	updated, err := s.store.Update(r.Context(), id, input)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "ticket not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (s.allowedOrigins[origin] || s.allowedOrigins["*"]) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("panic serving %s: %v", r.URL.Path, recovered)
				writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		return errors.New("invalid JSON body")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func newID() string {
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "TKT-" + time.Now().UTC().Format("20060102150405.000000")
	}
	return "TKT-" + strings.ToUpper(hex.EncodeToString(raw))
}
