package scorer

import "testing"

func item(label string, x1, y1, x2, y2 float64) any {
	return map[string]any{"label": label, "bbox": []any{x1, y1, x2, y2}}
}

func detections(want, got []any) Input {
	return in(map[string]any{"items": want}, map[string]any{"items": got})
}

func TestIoUIdenticalBoxes(t *testing.T) {
	b := item("yogurt", 0, 0, 10, 10)
	if r := IoU(detections([]any{b}, []any{b})); r.Score != 1 {
		t.Fatalf("score = %v", r.Score)
	}
}

func TestIoUHalfOverlap(t *testing.T) {
	r := IoU(detections(
		[]any{item("yogurt", 0, 0, 10, 10)},
		[]any{item("yogurt", 5, 0, 15, 10)},
	))
	if r.Score < 0.33 || r.Score > 0.34 {
		t.Fatalf("score = %v, want 1/3", r.Score)
	}
}

func TestIoUNoOverlap(t *testing.T) {
	r := IoU(detections(
		[]any{item("yogurt", 0, 0, 10, 10)},
		[]any{item("yogurt", 50, 50, 60, 60)},
	))
	if r.Score != 0 {
		t.Fatalf("score = %v", r.Score)
	}
}

func TestIoUIgnoresDetectionOrder(t *testing.T) {
	a := item("yogurt", 0, 0, 10, 10)
	b := item("oat milk", 100, 100, 120, 120)
	r := IoU(detections([]any{a, b}, []any{b, a}))
	if r.Score != 1 {
		t.Fatalf("score = %v, detections have no meaningful order", r.Score)
	}
}

func TestIoUPenalisesExtraBoxes(t *testing.T) {
	a := item("yogurt", 0, 0, 10, 10)
	ghost := item("yogurt", 500, 500, 510, 510)
	r := IoU(detections([]any{a}, []any{a, ghost}))
	if r.Score != 0.5 {
		t.Fatalf("score = %v, want 0.5 for one hit and one false positive", r.Score)
	}
}

func TestIoUWithoutExpectedBoxesIsAnError(t *testing.T) {
	got := map[string]any{"items": []any{item("cat", 0, 0, 10, 10)}}
	for _, want := range []map[string]any{
		nil,
		{"boxes": []any{item("cat", 0, 0, 10, 10)}},                          // wrong list key
		{"items": []any{map[string]any{"label": "cat", "box": []any{0, 0}}}}, // wrong box key
	} {
		if r := IoU(in(want, got)); r.Score != 0 || r.Reason == "" {
			t.Errorf("expected %v scored %v (%q), want an error", want, r.Score, r.Reason)
		}
	}
	if r := IoU(in(map[string]any{}, map[string]any{})); r.Score != 0 {
		t.Errorf("an expected value with no items list scored %v, want 0", r.Score)
	}
}

func TestIoUEmptyImageIsPerfectWhenNothingPredicted(t *testing.T) {
	if r := IoU(detections([]any{}, []any{})); r.Score != 1 {
		t.Fatalf("score = %v (%s)", r.Score, r.Reason)
	}
}

func TestIoUWrongLabelDoesNotMatch(t *testing.T) {
	r := IoU(detections(
		[]any{item("yogurt", 0, 0, 10, 10)},
		[]any{item("oat milk", 0, 0, 10, 10)},
	))
	if r.Score != 0 {
		t.Fatalf("score = %v, a perfect box with the wrong label is not a hit", r.Score)
	}
}
