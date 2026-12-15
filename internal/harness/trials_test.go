package harness

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrialDemo(t *testing.T) {
	var report bytes.Buffer
	if err := Diff(&report, "../../demo/baseline.json", "../../demo/candidate.json"); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"pass@3 0.7500 1.0000", "pass^3 0.5000 0.7500", "refund duplicate charge 3/3 1/3 regressed", "track parcel 0/3 3/3 improved", "check pass rate 0.5000 [0.5000, 0.7500] 0.7500"} {
		if !strings.Contains(strings.Join(strings.Fields(report.String()), " "), text) {
			t.Errorf("missing %q in %s", text, report.String())
		}
	}
}

func TestTrialIntegrity(t *testing.T) {
	path := "../../demo/baseline.json"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "other.json")
	for from, to := range map[string]string{"a2": "a1", "true": "null", "track parcel": "different", "synthetic-support-v1": "v2", "fixture": "replay", "demo": "validation", "refund duplicate charge": "missing"} {
		if err := os.WriteFile(other, bytes.Replace(data, []byte(from), []byte(to), 1), 0600); err != nil {
			t.Fatal(err)
		}
		if Diff(&bytes.Buffer{}, path, other) == nil {
			t.Errorf("accepted %s", from)
		}
	}
}

func TestTrialScoring(t *testing.T) {
	trial := Trial{Checks: map[string]bool{}, Metrics: map[string]float64{}}
	suite := SuiteResult{Name: "rank", Metrics: []Metric{{Name: "mrr", Mean: 0.5}}, Cases: []CaseResult{{Case: Case{ID: "abc"}, Scores: map[string]float64{"mrr": 0.5}}}}
	if err := trial.Add(suite); err != nil || trial.Checks["rank/mrr/abc"] || trial.Metrics["rank/mrr"] != 0.5 {
		t.Fatal(err, trial)
	}
	if trial.Add(suite) == nil {
		t.Fatal("duplicate case")
	}
	suite.Errors = 1
	if trial.Add(suite) == nil {
		t.Fatal("target error")
	}
	if median([]float64{1, 0, 0, 1}) != 0.5 {
		t.Fatal("even median")
	}
}
