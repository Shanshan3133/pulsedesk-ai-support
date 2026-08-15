package main

import (
	"context"
	"testing"
	"time"

	"pulsedesk/backend/internal/tickets"
)

type fixedAnalyzer struct{ result tickets.Analysis }

func (f fixedAnalyzer) Analyze(context.Context, tickets.CreateInput) (tickets.Analysis, error) {
	return f.result, nil
}

func TestPercentile(t *testing.T) {
	values := []time.Duration{time.Millisecond, 2 * time.Millisecond, 3 * time.Millisecond, 4 * time.Millisecond, 5 * time.Millisecond}
	if got := percentile(values, 0.50); got != 3*time.Millisecond {
		t.Fatalf("p50 = %s", got)
	}
	if got := percentile(values, 0.95); got != 4*time.Millisecond {
		t.Fatalf("p95 = %s", got)
	}
}

func TestEvaluateCountsEveryPrediction(t *testing.T) {
	cases := []evalCase{{ID: "case-1", Expected: expected{Category: "Bug", Priority: "High", Sentiment: "Negative"}}}
	analyzer := fixedAnalyzer{result: tickets.Analysis{Category: "Bug", Priority: "High", Sentiment: "Neutral"}}

	result, err := evaluate(context.Background(), analyzer, cases, 3)
	if err != nil {
		t.Fatal(err)
	}
	if result.Predictions != 3 || result.CategoryAccuracy != 100 || result.PriorityAccuracy != 100 || result.SentimentAccuracy != 0 || result.ExactMatch != 0 {
		t.Fatalf("unexpected metrics: %+v", result)
	}
	if len(result.Misses) != 1 {
		t.Fatalf("misses = %d, want one representative miss per case", len(result.Misses))
	}
}

func TestMillisecondsPreservesSubMillisecondPrecision(t *testing.T) {
	if got := milliseconds(250 * time.Microsecond); got != 0.25 {
		t.Fatalf("milliseconds = %f, want 0.25", got)
	}
}

func TestLabeledDatasetIsBalanced(t *testing.T) {
	cases, err := loadCases("../../testdata/eval/tickets.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 36 {
		t.Fatalf("cases = %d, want 36", len(cases))
	}
	counts := make(map[string]int)
	for _, item := range cases {
		counts[item.Expected.Category]++
	}
	for _, category := range tickets.Categories {
		if counts[category] != 6 {
			t.Fatalf("%s cases = %d, want 6", category, counts[category])
		}
	}
}
