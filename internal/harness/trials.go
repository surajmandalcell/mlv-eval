package harness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
	"unicode"
)

// Trial stores observations, never prompts or target responses.
type Trial struct {
	ID      string             `json:"id"`
	Checks  map[string]bool    `json:"checks"`
	Metrics map[string]float64 `json:"metrics"`
	Notes   []string           `json:"notes,omitempty"`
}

type Series struct {
	Version string  `json:"version"`
	Dataset string  `json:"dataset"`
	Split   string  `json:"split"`
	Mode    string  `json:"mode"`
	Trials  []Trial `json:"trials"`
}

func (t *Trial) Add(s SuiteResult) error {
	if s.Errors != 0 {
		return fmt.Errorf("%s: target errors invalidate this trial", s.Name)
	}
	for _, m := range s.Metrics {
		name := s.Name + "/" + m.Name
		t.Metrics[name] = m.Mean
		for _, c := range s.Cases {
			key := name + "/" + c.Case.ID
			if _, ok := t.Checks[key]; ok {
				return fmt.Errorf("duplicate check %s", key)
			}
			t.Checks[key] = c.Scores[m.Name] == 1
		}
	}
	return nil
}

func sameKeys[T any](a, b map[string]T) bool {
	return maps.EqualFunc(a, b, func(_, _ T) bool { return true })
}

func validLabel(value string) bool {
	return strings.TrimSpace(value) != "" && strings.IndexFunc(value, unicode.IsControl) == -1
}

func (s Series) ValidateHeader() error {
	if !validLabel(s.Version) || !validLabel(s.Dataset) {
		return fmt.Errorf("provide version and dataset")
	}
	switch s.Split {
	case "tuning", "regression", "validation", "demo":
	default:
		return fmt.Errorf("choose tuning, regression, validation or demo")
	}
	switch s.Mode {
	case "independent", "fixture", "replay":
	default:
		return fmt.Errorf("choose independent, replay or fixture")
	}
	return nil
}

func (s Series) Validate() error {
	if err := s.ValidateHeader(); err != nil {
		return err
	}
	if len(s.Trials) == 0 || (s.Mode == "replay" && len(s.Trials) != 1) {
		return fmt.Errorf("provide at least one trial or exactly one replay")
	}
	first := s.Trials[0]
	for key := range first.Checks {
		if !validLabel(key) {
			return fmt.Errorf("invalid check name %q", key)
		}
	}
	for key := range first.Metrics {
		if !validLabel(key) {
			return fmt.Errorf("invalid metric name %q", key)
		}
	}
	seen := map[string]bool{}
	for _, t := range s.Trials {
		if !validLabel(t.ID) || seen[t.ID] {
			return fmt.Errorf("missing or repeated trial ID %q", t.ID)
		}
		seen[t.ID] = true
		if len(t.Checks) == 0 || !sameKeys(first.Checks, t.Checks) || !sameKeys(first.Metrics, t.Metrics) {
			return fmt.Errorf("trial %s: missing or inconsistent checks or metrics", t.ID)
		}
	}
	return nil
}

func readSeries(path string) (Series, error) {
	var s Series
	data, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return s, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return s, fmt.Errorf("expected a single report")
	}
	// Go otherwise silently decodes null into false or zero.
	scan := json.NewDecoder(bytes.NewReader(data))
	for {
		token, err := scan.Token()
		if err == io.EOF {
			break
		}
		if err != nil || token == nil {
			return s, fmt.Errorf("invalid or unknown value in %s", path)
		}
	}
	return s, s.Validate()
}

func (s Series) counts() map[string]int {
	counts := map[string]int{}
	for key := range s.Trials[0].Checks {
		counts[key] = 0
	}
	for _, t := range s.Trials {
		for key, ok := range t.Checks {
			if ok {
				counts[key]++
			}
		}
	}
	return counts
}

func (s Series) summary() map[string][]float64 {
	out := map[string][]float64{}
	for _, t := range s.Trials {
		passed := 0
		for _, ok := range t.Checks {
			if ok {
				passed++
			}
		}
		out["check pass rate"] = append(out["check pass rate"], float64(passed)/float64(len(t.Checks)))
		for key, x := range t.Metrics {
			out["metric/"+key] = append(out["metric/"+key], x)
		}
	}
	if k := len(s.Trials); k > 1 {
		anyPass, allPass := 0, 0
		counts := s.counts()
		for _, n := range counts {
			if n > 0 {
				anyPass++
			}
			if n == k {
				allPass++
			}
		}
		out[fmt.Sprintf("pass@%d", k)] = []float64{float64(anyPass) / float64(len(counts))}
		out[fmt.Sprintf("pass^%d", k)] = []float64{float64(allPass) / float64(len(counts))}
	}
	return out
}

func median(xs []float64) float64 {
	slices.Sort(xs)
	return (xs[(len(xs)-1)/2] + xs[len(xs)/2]) / 2
}

func Diff(w io.Writer, left, right string) error {
	a, err := readSeries(left)
	if err != nil {
		return err
	}
	b, err := readSeries(right)
	if err != nil {
		return err
	}
	if a.Split != b.Split || a.Dataset != b.Dataset || a.Mode != b.Mode ||
		len(a.Trials) != len(b.Trials) || !sameKeys(a.Trials[0].Checks, b.Trials[0].Checks) ||
		!sameKeys(a.Trials[0].Metrics, b.Trials[0].Metrics) {
		return fmt.Errorf("compare the same dataset, split, mode, trial count, metrics and checks")
	}
	k := len(a.Trials)
	table := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintf(table, "%s · %s · %s · runs per version %d · checks %d\n", a.Dataset, a.Split, a.Mode, k, len(a.Trials[0].Checks))
	fmt.Fprintf(table, "Metric (median [min, max])\t%s\t%s\tDelta\n", a.Version, b.Version)
	x, y := a.summary(), b.summary()
	for _, key := range slices.Sorted(maps.Keys(x)) {
		m, n := median(x[key]), median(y[key])
		fmt.Fprintf(table, "%s\t%s\t%s\t%+.4f\n", strings.TrimPrefix(key, "metric/"), spread(x[key], m), spread(y[key], n), n-m)
	}
	ac, bc := a.counts(), b.counts()
	fmt.Fprintln(table, "\nCheck\tBefore\tAfter\tResult")
	for _, key := range slices.Sorted(maps.Keys(ac)) {
		status := "unchanged miss"
		switch {
		case ac[key] < bc[key]:
			status = "improved"
		case ac[key] > bc[key]:
			status = "regressed"
		case ac[key] == k:
			continue
		case ac[key] > 0:
			status = "intermittent"
		}
		fmt.Fprintf(table, "%s\t%d/%d\t%d/%d\t%s\n", key, ac[key], k, bc[key], k, status)
	}
	return table.Flush()
}

func spread(xs []float64, m float64) string {
	if len(xs) == 1 {
		return fmt.Sprintf("%.4f", m)
	}
	return fmt.Sprintf("%.4f [%.4f, %.4f]", m, xs[0], xs[len(xs)-1])
}
