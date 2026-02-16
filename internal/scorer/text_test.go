package scorer

import "testing"

func in(expected, output map[string]any) Input {
	return Input{Expected: expected, Output: output}
}

func TestExactIgnoresExtraOutputKeys(t *testing.T) {
	r := Exact(in(
		map[string]any{"total": 12.0},
		map[string]any{"total": 12.0, "confidence": 0.8},
	))
	if r.Score != 1 {
		t.Fatalf("score = %v (%s)", r.Score, r.Reason)
	}
}

func TestExactFailsOnMismatchAndSaysWhy(t *testing.T) {
	r := Exact(in(map[string]any{"total": 12.0}, map[string]any{"total": 13.0}))
	if r.Score != 0 || r.Reason == "" {
		t.Fatalf("score = %v reason = %q", r.Score, r.Reason)
	}
}

func TestFuzzyScoresNearMisses(t *testing.T) {
	r := Fuzzy(in(
		map[string]any{"label": "greek yogurt"},
		map[string]any{"label": "Greek Yoghurt"},
	))
	if r.Score < 0.85 || r.Score >= 1 {
		t.Fatalf("score = %v, want a high partial score", r.Score)
	}
}

func TestFuzzyIsOneWhenNormalizedEqual(t *testing.T) {
	r := Fuzzy(in(map[string]any{"label": " Oat  Milk "}, map[string]any{"label": "oat milk"}))
	if r.Score != 1 {
		t.Fatalf("score = %v", r.Score)
	}
}

func TestGetUnknownScorer(t *testing.T) {
	if _, err := Get("nope", Params{}); err == nil {
		t.Fatal("expected an error for an unknown scorer")
	}
}

func TestFuzzyHandlesEmptyStrings(t *testing.T) {
	r := Fuzzy(in(map[string]any{"note": ""}, map[string]any{"note": ""}))
	if r.Score != 1 {
		t.Fatalf("two empty strings should match exactly, got %v", r.Score)
	}
}
