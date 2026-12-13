package scorer

import "testing"

func TestFieldsGivesPartialCredit(t *testing.T) {
	r := Fields(in(
		map[string]any{"label": "oat milk", "size": "1L", "brand": "oatly"},
		map[string]any{"label": "oat milk", "size": "1L", "brand": "alpro"},
	))
	if r.Score < 0.66 || r.Score > 0.67 {
		t.Fatalf("score = %v, want 2/3", r.Score)
	}
	if r.Reason == "" {
		t.Fatal("expected the reason to name the missed field")
	}
}

func TestFieldsWalksNestedValues(t *testing.T) {
	expected := map[string]any{"items": []any{map[string]any{"label": "yogurt", "qty": 2.0}}}
	r := Fields(in(expected, map[string]any{"items": []any{map[string]any{"label": "Yogurt", "qty": 2.0}}}))
	if r.Score != 1 {
		t.Fatalf("score = %v (%s)", r.Score, r.Reason)
	}
}

func TestFieldsCountsExtraPredictedItems(t *testing.T) {
	want := map[string]any{"items": []any{map[string]any{"label": "cat"}}}
	got := map[string]any{"items": []any{map[string]any{"label": "cat"}, map[string]any{"label": "dog"}}}
	if r := Fields(in(want, got)); r.Score != 0.5 {
		t.Fatalf("score = %v (%s), want 0.5 for one right item and one extra", r.Score, r.Reason)
	}
}

func TestFieldsIgnoresExtraTopLevelKeys(t *testing.T) {
	r := Fields(in(map[string]any{"total": 3.0}, map[string]any{"total": 3.0, "confidence": 0.9}))
	if r.Score != 1 {
		t.Fatalf("score = %v, extra keys are allowed as in exact", r.Score)
	}
}

func TestFieldsMissingKeyCountsAsMiss(t *testing.T) {
	r := Fields(in(map[string]any{"total": 3.0}, map[string]any{}))
	if r.Score != 0 {
		t.Fatalf("score = %v", r.Score)
	}
}
