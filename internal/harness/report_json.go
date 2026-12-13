package harness

import (
	"encoding/json"
	"io"
)

type jsonReport struct {
	Pass   bool         `json:"pass"`
	Suites []jsonSuite  `json:"suites"`
	Failed []jsonFailed `json:"failed_cases"`
}

type jsonSuite struct {
	Name      string       `json:"name"`
	Cases     int          `json:"cases"`
	Errors    int          `json:"errors"`
	ElapsedMs int64        `json:"elapsed_ms"`
	Pass      bool         `json:"pass"`
	Metrics   []jsonMetric `json:"metrics"`
}

type jsonMetric struct {
	Name  string   `json:"name"`
	Mean  float64  `json:"mean"`
	Gate  *float64 `json:"gate"`
	Pass  bool     `json:"pass"`
	Gated bool     `json:"gated"`
}

type jsonFailed struct {
	Suite  string             `json:"suite"`
	CaseID string             `json:"case_id"`
	Line   int                `json:"line"`
	Error  string             `json:"error,omitempty"`
	Scores map[string]float64 `json:"scores,omitempty"`
	Whys   map[string]string  `json:"reasons,omitempty"`
}

// ReportJSON writes the same verdict as Report, for CI to post or archive.
func ReportJSON(w io.Writer, suites []SuiteResult) int {
	rep := jsonReport{Pass: true, Suites: []jsonSuite{}, Failed: []jsonFailed{}}
	for _, s := range suites {
		if !s.Pass() {
			rep.Pass = false
		}
		js := jsonSuite{
			Name: s.Name, Cases: len(s.Cases), Errors: s.Errors,
			ElapsedMs: s.Elapsed.Milliseconds(), Pass: s.Pass(),
			Metrics: []jsonMetric{},
		}
		for _, m := range s.Metrics {
			jm := jsonMetric{Name: m.Name, Mean: m.Mean, Pass: m.Pass(), Gated: m.Gated}
			if m.Gated {
				t := m.Threshold
				jm.Gate = &t
			}
			js.Metrics = append(js.Metrics, jm)
		}
		rep.Suites = append(rep.Suites, js)

		for _, c := range s.Cases {
			if c.Err == nil && len(c.Reasons) == 0 {
				continue
			}
			f := jsonFailed{Suite: s.Name, CaseID: c.Case.ID, Line: c.Case.Line, Scores: c.Scores, Whys: c.Reasons}
			if c.Err != nil {
				f.Error = c.Err.Error()
			}
			rep.Failed = append(rep.Failed, f)
		}
	}
	errored := targetErrors(suites) > 0
	if errored {
		rep.Pass = false
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rep); err != nil || errored {
		return 2
	}
	if rep.Pass {
		return 0
	}
	return 1
}
