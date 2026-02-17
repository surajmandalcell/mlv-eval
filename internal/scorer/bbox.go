package scorer

// IoU scores detection boxes: the overlap between what the case expects and
// what the model drew, averaged over the expected boxes.
//
// TODO: this pairs boxes by position in the list, which only holds when the
// model happens to return them in dataset order. Needs real matching.
func IoU(in Input) Result {
	want := boxesOf(in.Expected)
	got := boxesOf(in.Output)
	if len(want) == 0 {
		return perfect()
	}
	total := 0.0
	for i, w := range want {
		if i < len(got) {
			total += iou(w.rect, got[i].rect)
		}
	}
	score := total / float64(len(want))
	if score < 1 {
		return Result{Score: score, Reason: "boxes drifted"}
	}
	return perfect()
}

type box struct {
	label string
	rect  [4]float64
}

func boxesOf(m map[string]any) []box {
	items, _ := m["items"].([]any)
	out := make([]box, 0, len(items))
	for _, raw := range items {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		rect, ok := rectOf(item["bbox"])
		if !ok {
			continue
		}
		label, _ := item["label"].(string)
		out = append(out, box{label: label, rect: rect})
	}
	return out
}

func rectOf(v any) ([4]float64, bool) {
	nums, ok := v.([]any)
	if !ok || len(nums) != 4 {
		return [4]float64{}, false
	}
	var r [4]float64
	for i, n := range nums {
		f, ok := n.(float64)
		if !ok {
			return r, false
		}
		r[i] = f
	}
	return r, true
}

// iou is intersection over union for two x1,y1,x2,y2 rectangles.
func iou(a, b [4]float64) float64 {
	ix := overlap(a[0], a[2], b[0], b[2])
	iy := overlap(a[1], a[3], b[1], b[3])
	inter := ix * iy
	union := area(a) + area(b) - inter
	if union <= 0 {
		return 0
	}
	return inter / union
}

func overlap(a1, a2, b1, b2 float64) float64 {
	return max(0, min(a2, b2)-max(a1, b1))
}

func area(r [4]float64) float64 {
	return max(0, r[2]-r[0]) * max(0, r[3]-r[1])
}
