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
