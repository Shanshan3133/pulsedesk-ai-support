package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"pulsedesk/backend/internal/ai"
	"pulsedesk/backend/internal/tickets"
)

type expected struct {
	Category  string `json:"category"`
	Priority  string `json:"priority"`
	Sentiment string `json:"sentiment"`
}

type evalCase struct {
	ID       string   `json:"id"`
	Company  string   `json:"company"`
	Subject  string   `json:"subject"`
	Message  string   `json:"message"`
	Channel  string   `json:"channel"`
	Expected expected `json:"expected"`
}

type miss struct {
	ID        string   `json:"id"`
	Expected  expected `json:"expected"`
	Predicted expected `json:"predicted"`
}

type report struct {
	Mode              string  `json:"mode"`
	Model             string  `json:"model,omitempty"`
	Dataset           string  `json:"dataset"`
	Cases             int     `json:"cases"`
	RunsPerCase       int     `json:"runs_per_case"`
	Predictions       int     `json:"predictions"`
	CategoryAccuracy  float64 `json:"category_accuracy_pct"`
	PriorityAccuracy  float64 `json:"priority_accuracy_pct"`
	SentimentAccuracy float64 `json:"sentiment_accuracy_pct"`
	ExactMatch        float64 `json:"exact_match_pct"`
	AverageLatencyMS  float64 `json:"average_latency_ms"`
	P50LatencyMS      float64 `json:"p50_latency_ms"`
	P95LatencyMS      float64 `json:"p95_latency_ms"`
	MeasuredAt        string  `json:"measured_at"`
	Misses            []miss  `json:"misses"`
}

func main() {
	datasetPath := flag.String("dataset", "testdata/eval/tickets.jsonl", "path to labeled JSONL dataset")
	mode := flag.String("mode", "heuristic", "analyzer to evaluate: heuristic or claude")
	runs := flag.Int("runs", 1, "number of measured runs per case")
	output := flag.String("out", "", "optional JSON report path")
	flag.Parse()

	if *runs < 1 {
		fatal(errors.New("runs must be at least 1"))
	}
	cases, err := loadCases(*datasetPath)
	if err != nil {
		fatal(err)
	}

	var analyzer tickets.Analyzer
	model := ""
	switch *mode {
	case "heuristic":
		analyzer = ai.Heuristic{}
	case "claude":
		apiKey := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY"))
		if apiKey == "" {
			fatal(errors.New("ANTHROPIC_API_KEY is required for Claude evaluation"))
		}
		model = env("ANTHROPIC_MODEL", "claude-sonnet-4-20250514")
		analyzer = ai.NewClaude(ai.ClaudeConfig{APIKey: apiKey, BaseURL: env("ANTHROPIC_BASE_URL", "https://api.anthropic.com"), Model: model, Timeout: 30 * time.Second})
	default:
		fatal(fmt.Errorf("unsupported mode %q", *mode))
	}

	result, err := evaluate(context.Background(), analyzer, cases, *runs)
	if err != nil {
		fatal(err)
	}
	result.Mode = *mode
	result.Model = model
	result.Dataset = *datasetPath
	result.MeasuredAt = time.Now().UTC().Format(time.RFC3339)

	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fatal(err)
	}
	fmt.Println(string(encoded))
	if *output != "" {
		if err := os.WriteFile(*output, append(encoded, '\n'), 0o644); err != nil {
			fatal(err)
		}
	}
}

func evaluate(ctx context.Context, analyzer tickets.Analyzer, cases []evalCase, runs int) (report, error) {
	if len(cases) == 0 {
		return report{}, errors.New("dataset is empty")
	}
	var categoryHits, priorityHits, sentimentHits, exactHits int
	latencies := make([]time.Duration, 0, len(cases)*runs)
	misses := make([]miss, 0)

	for _, item := range cases {
		missRecorded := false
		for run := 0; run < runs; run++ {
			started := time.Now()
			prediction, err := analyzer.Analyze(ctx, tickets.CreateInput{Company: item.Company, Subject: item.Subject, Message: item.Message, Channel: item.Channel})
			latencies = append(latencies, time.Since(started))
			if err != nil {
				return report{}, fmt.Errorf("evaluate %s: %w", item.ID, err)
			}

			categoryOK := prediction.Category == item.Expected.Category
			priorityOK := prediction.Priority == item.Expected.Priority
			sentimentOK := prediction.Sentiment == item.Expected.Sentiment
			if categoryOK {
				categoryHits++
			}
			if priorityOK {
				priorityHits++
			}
			if sentimentOK {
				sentimentHits++
			}
			if categoryOK && priorityOK && sentimentOK {
				exactHits++
			} else if !missRecorded {
				misses = append(misses, miss{ID: item.ID, Expected: item.Expected, Predicted: expected{Category: prediction.Category, Priority: prediction.Priority, Sentiment: prediction.Sentiment}})
				missRecorded = true
			}
		}
	}

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	var total time.Duration
	for _, latency := range latencies {
		total += latency
	}
	predictions := len(cases) * runs
	percent := func(hits int) float64 { return float64(hits) * 100 / float64(predictions) }
	return report{
		Cases: len(cases), RunsPerCase: runs, Predictions: predictions,
		CategoryAccuracy: percent(categoryHits), PriorityAccuracy: percent(priorityHits), SentimentAccuracy: percent(sentimentHits), ExactMatch: percent(exactHits),
		AverageLatencyMS: milliseconds(total / time.Duration(len(latencies))), P50LatencyMS: milliseconds(percentile(latencies, 0.50)), P95LatencyMS: milliseconds(percentile(latencies, 0.95)), Misses: misses,
	}, nil
}

func loadCases(path string) ([]evalCase, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var result []evalCase
	seenIDs := make(map[string]struct{})
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var item evalCase
		if err := json.Unmarshal(scanner.Bytes(), &item); err != nil {
			return nil, fmt.Errorf("decode dataset line %d: %w", len(result)+1, err)
		}
		if err := validateCase(item); err != nil {
			return nil, fmt.Errorf("validate dataset line %d: %w", len(result)+1, err)
		}
		if _, exists := seenIDs[item.ID]; exists {
			return nil, fmt.Errorf("validate dataset line %d: duplicate id %q", len(result)+1, item.ID)
		}
		seenIDs[item.ID] = struct{}{}
		result = append(result, item)
	}
	return result, scanner.Err()
}

func validateCase(item evalCase) error {
	if strings.TrimSpace(item.ID) == "" || strings.TrimSpace(item.Company) == "" || strings.TrimSpace(item.Subject) == "" || strings.TrimSpace(item.Message) == "" || strings.TrimSpace(item.Channel) == "" {
		return errors.New("id, company, subject, message, and channel are required")
	}
	if !tickets.Valid(item.Expected.Category, tickets.Categories) {
		return fmt.Errorf("unsupported category %q", item.Expected.Category)
	}
	if !tickets.Valid(item.Expected.Priority, tickets.Priorities) {
		return fmt.Errorf("unsupported priority %q", item.Expected.Priority)
	}
	if !tickets.Valid(item.Expected.Sentiment, tickets.Sentiments) {
		return fmt.Errorf("unsupported sentiment %q", item.Expected.Sentiment)
	}
	return nil
}

func percentile(sorted []time.Duration, fraction float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	index := int(float64(len(sorted)-1) * fraction)
	return sorted[index]
}

func milliseconds(value time.Duration) float64 {
	return float64(value.Nanoseconds()) / float64(time.Millisecond)
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "evaluation failed:", err)
	os.Exit(1)
}
