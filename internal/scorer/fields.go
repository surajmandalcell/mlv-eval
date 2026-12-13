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
	r := Result{Score: float64(hits) / float64(len(want))}
	if len(missed) > 0 {
		sort.Strings(missed)
		r.Reason = fmt.Sprintf("%d/%d fields, first miss: %s", hits, len(want), missed[0])
	}
	return r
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
