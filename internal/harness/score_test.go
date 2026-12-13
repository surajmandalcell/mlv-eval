package harness

import (
	"errors"
	"io"
	"testing"
	"time"
)

func TestBuildScorersRejectsGateOnMissingScorer(t *testing.T) {
	_, err := BuildScorers(Suite{Name: "s", Scorers: []string{"exact"}, Gate: map[string]float64{"mrr": 0.5}}, t.TempDir())
	if err == nil {
		t.Fatal("expected an error for a gate on a scorer the suite does not run")
	}
}

func TestErroredCasesScoreZero(t *testing.T) {
	suite := Suite{Name: "s", Scorers: []string{"exact"}, Gate: map[string]float64{"exact": 0.9}}
	scorers, err := BuildScorers(suite, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	results := []CaseResult{
		{Case: Case{Expected: map[string]any{"a": 1.0}}, Output: map[string]any{"a": 1.0}},
		{Case: Case{Expected: map[string]any{"a": 1.0}}, Err: errors.New("target down")},
	}
	ScoreAll(results, scorers)
	sum := Summarize(suite, scorers, results, time.Second)

	if sum.Metrics[0].Mean != 0.5 {
		t.Fatalf("mean = %v, want 0.5", sum.Metrics[0].Mean)
	}
	if sum.Errors != 1 {
		t.Fatalf("errors = %d", sum.Errors)
	}
	if sum.Pass() {
		t.Fatal("suite should fail its 0.9 gate")
	}
}

func TestUngatedMetricNeverFailsTheGate(t *testing.T) {
	suite := Suite{Name: "s", Scorers: []string{"exact"}}
	scorers, _ := BuildScorers(suite, t.TempDir())
	results := []CaseResult{{Case: Case{Expected: map[string]any{"a": 1.0}}, Output: map[string]any{"a": 2.0}}}
	ScoreAll(results, scorers)
	sum := Summarize(suite, scorers, results, 0)
	if !sum.Pass() {
		t.Fatal("a suite with no gate should pass")
	}
	if code := Report(io.Discard, []SuiteResult{sum}); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
}

func TestTargetErrorExitsTwoEvenWithoutAGate(t *testing.T) {
	suite := Suite{Name: "s", Scorers: []string{"exact"}}
	scorers, _ := BuildScorers(suite, t.TempDir())
	results := []CaseResult{{Case: Case{Expected: map[string]any{"a": 1.0}}, Err: errors.New("connection refused")}}
	ScoreAll(results, scorers)
	sum := Summarize(suite, scorers, results, 0)
	if code := Report(io.Discard, []SuiteResult{sum}); code != 2 {
		t.Fatalf("text exit code = %d, want 2 for a target error", code)
	}
	if code := ReportJSON(io.Discard, []SuiteResult{sum}); code != 2 {
		t.Fatalf("json exit code = %d, want 2 for a target error", code)
	}
}
