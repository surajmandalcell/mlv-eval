package scorer

import (
	"fmt"
	"sort"
)

// HitAtK is 1 when any expected id appears in the first k results, else 0.
// It answers "did the user see a right answer without scrolling". key names
// the ranked list; empty means pick it as rankKey does.
func HitAtK(k int, key string) Scorer {
	return func(in Input) Result {
		want, got, err := rankLists(in, key)
		if err != nil {
			return miss("%s", err)
		}
		for i, id := range got {
			if i >= k {
				break
			}
			if want[id] {
				return perfect()
			}
		}
		return miss("no expected id in the top %d", k)
	}
}

// MRR is the reciprocal rank of the first correct result: 1, 0.5, 0.33...
// It rewards moving the right answer up, which hit@k cannot see.
func MRR(in Input) Result { return mrrOn("")(in) }

func mrrOn(key string) Scorer {
	return func(in Input) Result {
		want, got, err := rankLists(in, key)
		if err != nil {
			return miss("%s", err)
		}
		for i, id := range got {
			if want[id] {
				if i == 0 {
					return perfect()
				}
				return Result{Score: 1 / float64(i+1), Reason: fmt.Sprintf("first hit at rank %d", i+1)}
			}
		}
		return miss("no expected id in the ranking")
	}
}

// rankLists reads the expected and returned lists under the rank key.
func rankLists(in Input, key string) (map[string]bool, []string, error) {
	if key == "" {
		key = rankKey(in.Expected)
	}
	if key == "" {
		return nil, nil, fmt.Errorf("expected has no list of ids to rank")
	}
	want := map[string]bool{}
	for _, v := range toList(in.Expected[key]) {
		want[v] = true
	}
	if len(want) == 0 {
		return nil, nil, fmt.Errorf("expected %q is empty", key)
	}
	raw, ok := in.Output[key]
	if !ok {
		return nil, nil, fmt.Errorf("output has no %q", key)
	}
	return want, toList(raw), nil
}

// rankKey picks the ranked field when the suite sets no rank_key: "ids" if
// present, else the first list-valued key in sorted order, so the choice never
// depends on map order.
func rankKey(expected map[string]any) string {
	if _, ok := expected["ids"]; ok {
		return "ids"
	}
	keys := make([]string, 0, len(expected))
	for k, v := range expected {
		if _, ok := v.([]any); ok {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return ""
	}
	sort.Strings(keys)
	return keys[0]
}

func toList(v any) []string {
	items, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, brief(item))
	}
	return out
}
