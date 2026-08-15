package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"pulsedesk/backend/internal/tickets"
)

type ClaudeConfig struct {
	APIKey  string
	BaseURL string
	Model   string
	Timeout time.Duration
}

type Hybrid struct {
	claude   *Claude
	fallback Heuristic
}

func NewHybrid(config ClaudeConfig) *Hybrid {
	return &Hybrid{claude: NewClaude(config)}
}

func (h *Hybrid) Analyze(ctx context.Context, input tickets.CreateInput) (tickets.Analysis, error) {
	if h.claude.apiKey != "" {
		analysis, err := h.claude.Analyze(ctx, input)
		if err == nil {
			return analysis, nil
		}
		log.Printf("Claude analysis failed; using deterministic fallback: %v", err)
	}
	return h.fallback.Analyze(ctx, input)
}

type Claude struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

func NewClaude(config ClaudeConfig) *Claude {
	timeout := config.Timeout
	if timeout == 0 {
		timeout = 20 * time.Second
	}
	return &Claude{apiKey: strings.TrimSpace(config.APIKey), baseURL: strings.TrimRight(config.BaseURL, "/"), model: config.Model, client: &http.Client{Timeout: timeout}}
}

type messageRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	System    string    `json:"system"`
	Messages  []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type messageResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (c *Claude) Analyze(ctx context.Context, input tickets.CreateInput) (tickets.Analysis, error) {
	if c.apiKey == "" {
		return tickets.Analysis{}, errors.New("ANTHROPIC_API_KEY is not configured")
	}

	prompt := fmt.Sprintf("Company: %s\nSubject: %s\nChannel: %s\nCustomer message:\n%s", input.Company, input.Subject, input.Channel, input.Message)
	payload := messageRequest{
		Model:     c.model,
		MaxTokens: 900,
		System: `You are a customer support triage assistant. Analyze the ticket and return ONLY a JSON object with these fields:
category: one of Bug, Feature request, Billing, Technical, How-to, Other
priority: one of Urgent, High, Medium, Low
sentiment: one of Frustrated, Negative, Neutral, Positive
confidence: integer 0-100
reason: concise evidence-based explanation
draft: a professional, empathetic reply ready for a support agent to edit
Do not wrap the JSON in markdown. Do not invent a resolution or promise an outcome that is not known.`,
		Messages: []message{{Role: "user", Content: prompt}},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return tickets.Analysis{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return tickets.Analysis{}, err
	}
	req.Header.Set("content-type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	response, err := c.client.Do(req)
	if err != nil {
		return tickets.Analysis{}, err
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return tickets.Analysis{}, err
	}

	var result messageResponse
	if err := json.Unmarshal(responseBody, &result); err != nil {
		return tickets.Analysis{}, fmt.Errorf("decode Claude response: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		if result.Error != nil {
			return tickets.Analysis{}, fmt.Errorf("Claude API: %s", result.Error.Message)
		}
		return tickets.Analysis{}, fmt.Errorf("Claude API returned %s", response.Status)
	}

	var text string
	for _, block := range result.Content {
		if block.Type == "text" {
			text += block.Text
		}
	}
	text = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(text), "```json"), "```"))
	var analysis tickets.Analysis
	if err := json.Unmarshal([]byte(text), &analysis); err != nil {
		return tickets.Analysis{}, fmt.Errorf("decode Claude analysis: %w", err)
	}
	if err := validate(analysis); err != nil {
		return tickets.Analysis{}, err
	}
	analysis.Source = "claude"
	return analysis, nil
}

func validate(analysis tickets.Analysis) error {
	if !tickets.Valid(analysis.Category, tickets.Categories) || !tickets.Valid(analysis.Priority, tickets.Priorities) || !tickets.Valid(analysis.Sentiment, tickets.Sentiments) {
		return errors.New("Claude returned an unsupported classification")
	}
	if analysis.Confidence < 0 || analysis.Confidence > 100 || strings.TrimSpace(analysis.Draft) == "" {
		return errors.New("Claude returned an invalid confidence or empty draft")
	}
	return nil
}

type Heuristic struct{}

func (Heuristic) Analyze(_ context.Context, input tickets.CreateInput) (tickets.Analysis, error) {
	text := strings.ToLower(input.Subject + " " + input.Message)
	analysis := tickets.Analysis{Category: "How-to", Priority: "Low", Sentiment: "Neutral", Confidence: 72, Reason: "Standard product guidance request · No urgency signal detected", Source: "heuristic"}

	switch {
	case containsAny(text, "invoice", "billing", "charge", "charged", "payment", "refund", "receipt", "prorated", "proration", "renewal"):
		analysis.Category = "Billing"
		analysis.Reason = "Billing or payment language detected"
	case containsAny(text, "speak with sales", "enterprise pricing", "security questionnaire", "vendor security", "data processing agreement", "signed dpa", "partnership", "joint launch", "thank you", "close account", "delete data"):
		analysis.Category = "Other"
		analysis.Reason = "Commercial, legal, feedback, or account-lifecycle request"
	case containsAny(text, "sso", "saml", "okta", "webhook signature", "hmac", "dns", "cname", "custom domain", "rate limit", "sdk", "scim", "provisioning", "api token"):
		analysis.Category = "Technical"
		analysis.Reason = "Integration, authentication, or configuration language detected"
	case containsAny(text, "503", "crash", "crashes", "blank screen", "incorrect", "does not match", "duplicate webhook", "duplicate records", "login loop", "redirecting", "unavailable", "error", "broken", "bug"):
		analysis.Category = "Bug"
		analysis.Reason = "Unexpected product behavior or failure language detected"
	case containsAny(text, "would be useful", "could you add", "please add", "would like", "feature request", "dark mode", "dark theme", "bulk edit", "daily digest", "daily summary", "scheduled pdf", "read-only agent", "audit log"):
		analysis.Category = "Feature request"
		analysis.Reason = "Product enhancement language detected · No active incident"
	}

	switch analysis.Category {
	case "Bug":
		analysis.Priority = "High"
		if containsAny(text, "android", "mobile") && containsAny(text, "desktop works", "web works") {
			analysis.Priority = "Medium"
		}
	case "Feature request":
		analysis.Priority = "Medium"
		if containsAny(text, "dark mode", "dark theme", "audit log endpoint", "daily digest", "daily summary") {
			analysis.Priority = "Low"
		}
	case "Billing":
		analysis.Priority = "Medium"
		if containsAny(text, "duplicate charge", "fee twice", "charged again", "refund", "payment failed", "card declined") {
			analysis.Priority = "High"
		} else if containsAny(text, "receipt") {
			analysis.Priority = "Low"
		}
	case "Technical":
		analysis.Priority = "Medium"
		if containsAny(text, "sso", "saml", "webhook signature", "hmac", "unauthorized", "integration is blocked", "rollout is blocked") {
			analysis.Priority = "High"
		}
	case "Other":
		analysis.Priority = "Medium"
		if containsAny(text, "sales", "pricing", "partnership", "joint launch", "thank you") {
			analysis.Priority = "Low"
		} else if containsAny(text, "close account", "delete data") {
			analysis.Priority = "High"
		}
	case "How-to":
		if containsAny(text, "cannot remember", "can't remember", "reset password") {
			analysis.Priority = "Medium"
		}
	}

	if containsAny(text, "urgent", "production", "outage", "immediately") || containsAny(text, "down") && containsAny(text, "all", "every request", "customers cannot") {
		analysis.Priority, analysis.Sentiment, analysis.Confidence = "Urgent", "Frustrated", 91
		analysis.Reason = "Urgent language · Possible production impact · Immediate response recommended"
	} else if containsAny(text, "love", "excited", "would be great", "would be useful", "experience was great", "thank you", "speak with sales") {
		analysis.Sentiment = "Positive"
	} else if containsAny(text, "frustrated", "unacceptable", "angry") ||
		analysis.Category == "Bug" && containsAny(text, "crash", "blank screen", "blocking", "duplicate records", "login loop") ||
		analysis.Category == "Billing" && containsAny(text, "duplicate charge", "fee twice", "charged again", "refund") ||
		analysis.Category == "Technical" && containsAny(text, "unauthorized") ||
		analysis.Category == "How-to" && containsAny(text, "cannot remember", "can't remember") ||
		analysis.Category == "Other" && containsAny(text, "leaving the service") {
		analysis.Sentiment = "Negative"
	}

	analysis.Draft = fmt.Sprintf("Hi there,\n\nThanks for reaching out about %q. I've reviewed the details and routed this to the right team. We'll follow up with a concrete next step shortly.\n\nBest,\nAlex", input.Subject)
	return analysis, nil
}

func containsAny(text string, values ...string) bool {
	for _, value := range values {
		if containsTerm(text, value) {
			return true
		}
	}
	return false
}

func containsTerm(text, term string) bool {
	if strings.ContainsAny(term, " -'") {
		return strings.Contains(text, term)
	}
	for _, token := range strings.FieldsFunc(text, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		if token == term {
			return true
		}
	}
	return false
}
