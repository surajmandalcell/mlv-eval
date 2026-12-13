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
		return HitAtK(n, p.RankKey), nil
	}
	if name == "mrr" {
		return mrrOn(p.RankKey), nil
	}
	if IsPath(name) {
		if filepath.IsAbs(name) {
			return Exec(name)
		}
		return Exec(filepath.Join(p.Dir, name)) // relative to the config file
	}
	if name == "schema" {
		if p.Schema == "" {
			return nil, fmt.Errorf("scorer \"schema\" needs a schema file: add \"schema: <file>\" to the suite")
		}
		return Schema(filepath.Join(p.Dir, p.Schema))
	}
	return nil, fmt.Errorf("unknown scorer %q", name)
}

// NeedsExpected reports whether a scorer compares against the case's expected
// value. Schema checks shape only, and an executable scorer decides for itself.
func NeedsExpected(name string) bool {
	return name != "schema" && !IsPath(name)
}

// noExpected handles a case with an empty or missing expected value: it only
// matches an empty output. Without this, "every expected key matches" is true
// of any output at all.
func noExpected(in Input) (Result, bool) {
	if len(in.Expected) > 0 {
		return Result{}, false
	}
	if len(in.Output) == 0 {
		return perfect(), true
	}
	return miss("case has no expected value, but the output is not empty"), true
}

func perfect() Result { return Result{Score: 1} }

func miss(format string, args ...any) Result {
	return Result{Score: 0, Reason: fmt.Sprintf(format, args...)}
}
