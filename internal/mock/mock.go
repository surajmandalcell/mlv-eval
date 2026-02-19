// Package mock is a stand in system under evaluation. It exists so that
// "mlv-eval init" produces a project that runs green with no model, no api key
// and no network. It is deliberately simple and deliberately not perfect.
package mock

import (
	"encoding/json"
	"fmt"
	"io"
)

type req struct {
	CaseID string         `json:"case_id"`
	Input  map[string]any `json:"input"`
}

// Run reads one case request on r and writes one output on w.
func Run(preset string, r io.Reader, w io.Writer) error {
	var in req
	if err := json.NewDecoder(r).Decode(&in); err != nil {
		return fmt.Errorf("mock: bad request: %w", err)
	}
	var out map[string]any
	var err error
	switch preset {
	case "image2meta":
		out, err = detect(in.Input)
	case "query2rank":
		out, err = search(in.Input)
	case "text2json":
		out, err = extract(in.Input)
	default:
		return fmt.Errorf("mock: unknown preset %q", preset)
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(out)
}
