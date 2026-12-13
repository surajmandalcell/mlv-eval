package harness

import (
	"bytes"
	"errors"
	"testing"
)

func failingSuite() SuiteResult {
	return SuiteResult{
		Name: "search",
		Metrics: []Metric{
			{Name: "hit@5", Mean: 0.4, Threshold: 0.85, Gated: true},
			{Name: "mrr", Mean: 0.9},
		},
		Cases: []CaseResult{
			{Case: Case{ID: "aaa"}, Scores: map[string]float64{"hit@5": 0, "mrr": 0},
				Reasons: map[string]string{"hit@5": "not in top 5", "mrr": "not ranked"}},
			{Case: Case{ID: "bbb"}, Err: errors.New("target down")},
		},
		Errors: 1,
	}
}

func TestReportFailsTheGate(t *testing.T) {
	s := failingSuite()
	s.Cases, s.Errors = s.Cases[:1], 0 // a target error would exit 2 instead
	var buf bytes.Buffer
	if code := Report(&buf, []SuiteResult{s}); code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !bytes.Contains(buf.Bytes(), []byte("GATE FAIL")) {
		t.Fatalf("report did not say GATE FAIL:\n%s", buf.String())
	}
}

func TestReportOrderIsStable(t *testing.T) {
	var first bytes.Buffer
	Report(&first, []SuiteResult{failingSuite()})
	for i := 0; i < 20; i++ {
		var again bytes.Buffer
		Report(&again, []SuiteResult{failingSuite()})
		if first.String() != again.String() {
			t.Fatalf("report changed between runs:\n%s\n---\n%s", first.String(), again.String())
		}
	}
}

func TestReportPassesWhenNoGateBreaks(t *testing.T) {
	s := SuiteResult{Name: "ok", Metrics: []Metric{{Name: "exact", Mean: 1, Threshold: 0.9, Gated: true}}}
	var buf bytes.Buffer
	if code := Report(&buf, []SuiteResult{s}); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
}
