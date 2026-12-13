package scorer

import (
	"encoding/json"
	"reflect"
	"strings"
)

// Exact passes when every key the case expects is present in the output and
// deep-equals it. Keys the case does not mention are ignored, so a target may
// return extra fields.
func Exact(in Input) Result {
	if r, done := noExpected(in); done {
		return r
	}
	for k, want := range in.Expected {
		got, ok := in.Output[k]
		if !ok {
			return miss("output has no %q", k)
		}
		if !reflect.DeepEqual(want, got) {
			return miss("%s: want %s, got %s", k, brief(want), brief(got))
		}
	}
	return perfect()
}

// Fuzzy scores string similarity instead of equality, for fields where wording
// drifts but meaning does not. It averages over the expected keys.
func Fuzzy(in Input) Result {
	if r, done := noExpected(in); done {
		return r
	}
	total, worstKey, worst := 0.0, "", 1.0
	for k, want := range in.Expected {
		got := in.Output[k]
		s := similarity(normalize(brief(want)), normalize(brief(got)))
		if s < worst {
			worst, worstKey = s, k
		}
		total += s
	}
	r := Result{Score: total / float64(len(in.Expected))}
	if r.Score < 1 {
		r.Reason = worstKey + " differs"
	}
	return r
}

func normalize(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(s))), " ")
}

// similarity is 1 minus normalized Levenshtein distance, over characters
// rather than bytes so accented and non-latin text is not over-penalised.
func similarity(sa, sb string) float64 {
	a, b := []rune(sa), []rune(sb)
	longest := max(len(a), len(b))
	if longest == 0 {
		return 1
	}
	return 1 - float64(levenshtein(a, b))/float64(longest)
}

func levenshtein(a, b []rune) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(min(cur[j-1]+1, prev[j]+1), prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

// brief renders any json value as a short comparable string.
func brief(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}
