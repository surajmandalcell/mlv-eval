package scorer

import (
	"fmt"
	"reflect"
	"sort"
)

// Fields gives partial credit: the share of expected leaf values the output got
// right. Where Exact answers "is this case correct", Fields answers "how close
// was it", which is what you want on a dashboard.
//
// Arrays are compared by position. For detections, where order is not
// meaningful, score the boxes with IoU instead.
//
// Every leaf of a list item the output adds past the expected length counts
// as a miss, so inventing items costs precision as well as recall. Extra keys
// in objects are ignored, as in Exact.
func Fields(in Input) Result {
	if r, done := noExpected(in); done {
		return r
	}
	want := map[string]any{}
	flatten("", in.Expected, want)
	got := map[string]any{}
	flatten("", in.Output, got)

	hits := 0
	var missed []string
	for path, w := range want {
		if leafEqual(w, got[path]) {
			hits++
		} else {
			missed = append(missed, path)
		}
	}
	extra := extraLeaves(map[string]any(in.Expected), map[string]any(in.Output))
	r := Result{Score: float64(hits) / float64(len(want)+extra)}
	if len(missed) > 0 {
		sort.Strings(missed)
		r.Reason = fmt.Sprintf("%d/%d fields, first miss: %s", hits, len(want), missed[0])
	} else if extra > 0 {
		r.Reason = fmt.Sprintf("%d/%d fields, plus %d extra in added list items", hits, len(want), extra)
	}
	return r
}

// extraLeaves counts the leaves of list items got has beyond want's length.
func extraLeaves(want, got any) int {
	switch w := want.(type) {
	case map[string]any:
		g, _ := got.(map[string]any)
		n := 0
		for k, child := range w {
			n += extraLeaves(child, g[k])
		}
		return n
	case []any:
		g, _ := got.([]any)
		n := 0
		for i, child := range g {
			if i < len(w) {
				n += extraLeaves(w[i], child)
				continue
			}
			leaves := map[string]any{}
			flatten("x", child, leaves)
			n += len(leaves)
		}
		return n
	}
	return 0
}

// flatten walks nested json into dotted leaf paths: items.0.label, total, ...
// An empty list or object is a leaf of its own, so "no items" is a value that
// can be right or wrong rather than nothing to check.
func flatten(prefix string, v any, out map[string]any) {
	switch t := v.(type) {
	case map[string]any:
		if len(t) == 0 && prefix != "" {
			out[prefix] = t
		}
		for k, child := range t {
			flatten(join(prefix, k), child, out)
		}
	case []any:
		if len(t) == 0 {
			out[prefix] = t
		}
		for i, child := range t {
			flatten(join(prefix, fmt.Sprint(i)), child, out)
		}
	default:
		out[prefix] = v
	}
}

func join(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}

func leafEqual(want, got any) bool {
	ws, wok := want.(string)
	gs, gok := got.(string)
	if wok && gok {
		return normalize(ws) == normalize(gs)
	}
	return reflect.DeepEqual(want, got) // empty lists and objects are not comparable with ==
}
