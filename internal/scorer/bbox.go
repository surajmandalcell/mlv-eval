package scorer

import (
	"fmt"
	"sort"
	"strings"
)

// IoU scores detection boxes. Each expected box is matched to the best free
// prediction with the same label, then the matched overlaps are averaged over
// max(expected, predicted) so that inventing extra boxes costs you.
//
// Matching is greedy by descending overlap. Optimal assignment would need
// Hungarian, which is not worth it at the handful of boxes per image these
// datasets carry.
//
// The expected value must hold an "items" list whose entries each have a
// "bbox" of [x1, y1, x2, y2]. Anything else is a dataset error and scores 0,
// so a misnamed key cannot turn every case into a perfect score.
func IoU(in Input) Result {
	want, err := expectedBoxes(in.Expected)
	if err != nil {
		return miss("%s", err)
	}
	got := boxesOf(in.Output)
	if len(want) == 0 && len(got) == 0 {
		return perfect()
	}
	if len(want) == 0 {
		return miss("%d box(es) predicted, none expected", len(got))
	}

	matched, total := match(want, got)
	score := total / float64(max(len(want), len(got)))
	if score >= 1 {
		return perfect()
	}
	return Result{
		Score: score,
		Reason: fmt.Sprintf("matched %d/%d boxes, %d predicted",
			matched, len(want), len(got)),
	}
}

type pair struct {
	w, g int
	iou  float64
}

// match greedily pairs expected and predicted boxes, best overlap first.
func match(want, got []box) (count int, total float64) {
	var pairs []pair
	for i, w := range want {
		for j, g := range got {
			if w.label != "" && !strings.EqualFold(w.label, g.label) {
				continue
			}
			if v := iou(w.rect, g.rect); v > 0 {
				pairs = append(pairs, pair{i, j, v})
			}
		}
	}
	sort.Slice(pairs, func(a, b int) bool { return pairs[a].iou > pairs[b].iou })

	usedW := make([]bool, len(want))
	usedG := make([]bool, len(got))
	for _, p := range pairs {
		if usedW[p.w] || usedG[p.g] {
			continue
		}
		usedW[p.w], usedG[p.g] = true, true
		total += p.iou
		count++
	}
	return count, total
}

type box struct {
	label string
	rect  [4]float64
}

func expectedBoxes(m map[string]any) ([]box, error) {
	items, ok := m["items"].([]any)
	if !ok {
		return nil, fmt.Errorf(`expected has no "items" list of boxes`)
	}
	out := boxesOf(m)
	if len(out) != len(items) {
		return nil, fmt.Errorf(`expected items need a "bbox" of [x1, y1, x2, y2], %d of %d have one`, len(out), len(items))
	}
	return out, nil
}

// boxesOf reads the boxes it can. Predictions are read leniently: a malformed
// predicted box is simply not a hit.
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
