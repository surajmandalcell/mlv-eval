// Package scorer turns one case plus one target output into a number between
// 0 and 1. Scorers know nothing about the runner, so they stay easy to test.
package scorer

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// Input is everything a scorer is allowed to look at.
type Input struct {
	Input    map[string]any
	Expected map[string]any
	Output   map[string]any
}

type Result struct {
	Score  float64
	Reason string
}

type Scorer func(Input) Result

var builtin = map[string]Scorer{
	"exact":  Exact,
	"fuzzy":  Fuzzy,
	"fields": Fields,
	"mrr":    MRR,
	"iou":    IoU,
}

// Get resolves a scorer by the name used in mlv-eval.yaml.
func Get(name string, p Params) (Scorer, error) {
	if s, ok := builtin[name]; ok {
		return s, nil
	}
	if k, ok := strings.CutPrefix(name, "hit@"); ok {
		n, err := strconv.Atoi(k)
		if err != nil || n < 1 {
			return nil, fmt.Errorf("scorer %q: k must be a positive number, as in hit@5", name)
		}
		return HitAtK(n), nil
	}
	if IsPath(name) {
		if filepath.IsAbs(name) {
			return Exec(name)
		}
		return Exec(filepath.Join(p.Dir, name))
	}
	if name == "schema" {
		if p.Schema == "" {
			return nil, fmt.Errorf("scorer \"schema\" needs a schema file: add \"schema: <file>\" to the suite")
		}
		return Schema(filepath.Join(p.Dir, p.Schema))
	}
	return nil, fmt.Errorf("unknown scorer %q", name)
}

func perfect() Result { return Result{Score: 1} }

func miss(format string, args ...any) Result {
	return Result{Score: 0, Reason: fmt.Sprintf(format, args...)}
}
