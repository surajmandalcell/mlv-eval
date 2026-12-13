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

func TestEmptyExpectedDoesNotPassANonEmptyOutput(t *testing.T) {
	out := map[string]any{"answer": "anything at all"}
	for name, s := range map[string]Scorer{"exact": Exact, "fuzzy": Fuzzy, "fields": Fields} {
		for _, want := range []map[string]any{nil, {}} {
			if r := s(in(want, out)); r.Score != 0 || r.Reason == "" {
				t.Errorf("%s with expected %v scored %v (%q), want 0 with a reason", name, want, r.Score, r.Reason)
			}
		}
		if r := s(in(map[string]any{}, map[string]any{})); r.Score != 1 {
			t.Errorf("%s: empty expected and empty output should agree, got %v", name, r.Score)
		}
	}
}

func TestFieldsEmptyListIsAValue(t *testing.T) {
	r := Fields(in(map[string]any{"tags": []any{}}, map[string]any{"tags": []any{"red", "blue"}}))
	if r.Score == 1 {
		t.Fatal("expected no tags, got two, scored 1")
	}
	if r := Fields(in(map[string]any{"tags": []any{}}, map[string]any{"tags": []any{}})); r.Score != 1 {
		t.Fatalf("two empty lists should match, got %v (%s)", r.Score, r.Reason)
	}
}

func TestFuzzyComparesRunesNotBytes(t *testing.T) {
	// one changed letter in four: 0.75. Counting bytes gives 0.6.
	r := Fuzzy(in(map[string]any{"word": "café"}, map[string]any{"word": "cafe"}))
	if r.Score != 0.75 {
		t.Fatalf("score = %v, want 0.75", r.Score)
	}
}

func TestNeedsExpected(t *testing.T) {
	for name, want := range map[string]bool{"exact": true, "iou": true, "hit@5": true, "schema": false, "./check.py": false} {
		if got := NeedsExpected(name); got != want {
			t.Errorf("NeedsExpected(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestFuzzyHandlesEmptyStrings(t *testing.T) {
	r := Fuzzy(in(map[string]any{"note": ""}, map[string]any{"note": ""}))
	if r.Score != 1 {
		t.Fatalf("two empty strings should match exactly, got %v", r.Score)
	}
}
