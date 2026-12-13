package harness

import (
	"fmt"
	"time"

	"github.com/surajmandalcell/mlv-eval/internal/preset"
	"github.com/surajmandalcell/mlv-eval/internal/scorer"
)

type NamedScorer struct {
	Name string
	Fn   scorer.Scorer
}

// SuiteResult is one suite after every case has been called and scored.
type SuiteResult struct {
	Name    string
	Cases   []CaseResult
	Metrics []Metric
	Errors  int
	Elapsed time.Duration
}

// Metric is one scorer's mean across the suite, next to the gate it must clear.
type Metric struct {
	Name      string
	Mean      float64
	Threshold float64
	Gated     bool
}

func (m Metric) Pass() bool { return !m.Gated || m.Mean >= m.Threshold }

func (s SuiteResult) Pass() bool {
	for _, m := range s.Metrics {
		if !m.Pass() {
			return false
		}
	}
	return true
}

// BuildScorers resolves the suite's scorer names once, up front, so a typo in
// the config fails before the first case is sent anywhere.
func BuildScorers(s Suite, dir string) ([]NamedScorer, error) {
	names := s.Scorers
	if len(names) == 0 {
		names = preset.Defaults(s.Type)
	}
	if len(names) == 0 {
		names = []string{"exact"}
	}
	p := scorer.Params{Dir: dir, Schema: s.Schema, RankKey: s.RankKey}

	out := make([]NamedScorer, 0, len(names))
	seen := map[string]bool{}
	for _, n := range names {
		fn, err := scorer.Get(n, p)
		if err != nil {
			return nil, fmt.Errorf("suite %s: %w", s.Name, err)
		}
		out = append(out, NamedScorer{Name: n, Fn: fn})
		seen[n] = true
	}
	for g := range s.Gate {
		if !seen[g] {
			return nil, fmt.Errorf("suite %s: gate on %q but that scorer is not in the suite", s.Name, g)
		}
	}
	return out, nil
}

// NeedsExpected reports whether any of the scorers compares against expected.
func NeedsExpected(scorers []NamedScorer) bool {
	for _, s := range scorers {
		if scorer.NeedsExpected(s.Name) {
			return true
		}
	}
	return false
}

// ScoreAll fills in each case's scores. A case the target could not answer
// scores zero everywhere rather than being dropped, so errors cannot quietly
// raise the average.
func ScoreAll(results []CaseResult, scorers []NamedScorer) {
	for i := range results {
		r := &results[i]
		r.Scores = make(map[string]float64, len(scorers))
		r.Reasons = make(map[string]string, len(scorers))
		if r.Err != nil {
			for _, s := range scorers {
				r.Scores[s.Name] = 0
			}
			continue
		}
		in := scorer.Input{Input: r.Case.Input, Expected: r.Case.Expected, Output: r.Output}
		for _, s := range scorers {
			got := s.Fn(in)
			r.Scores[s.Name] = got.Score
			if got.Reason != "" {
				r.Reasons[s.Name] = got.Reason
			}
		}
	}
}

func Summarize(suite Suite, scorers []NamedScorer, results []CaseResult, elapsed time.Duration) SuiteResult {
	out := SuiteResult{Name: suite.Name, Cases: results, Elapsed: elapsed}
	for _, r := range results {
		if r.Err != nil {
			out.Errors++
		}
	}
	for _, s := range scorers {
		total := 0.0
		for _, r := range results {
			total += r.Scores[s.Name]
		}
		m := Metric{Name: s.Name}
		if len(results) > 0 {
			m.Mean = total / float64(len(results))
		}
		m.Threshold, m.Gated = suite.Gate[s.Name]
		out.Metrics = append(out.Metrics, m)
	}
	return out
}
