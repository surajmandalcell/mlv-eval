package scorer

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Params carries what a scorer needs beyond the case itself.
type Params struct {
	Dir     string
	Schema  string
	RankKey string // the list hit@k and mrr read, see rankKey
}

// Schema validates the target output against a JSON Schema. It answers the
// question the other scorers assume: is this even the right shape?
func Schema(path string) (Scorer, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	doc, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource(filepath.Base(path), doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	sch, err := c.Compile(filepath.Base(path))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	return func(in Input) Result {
		if err := sch.Validate(anyJSON(in.Output)); err != nil {
			return miss("%s", firstLine(err))
		}
		return perfect()
	}, nil
}

// anyJSON strips Go typing that the validator would otherwise reject.
func anyJSON(m map[string]any) any {
	if m == nil {
		return map[string]any{}
	}
	return map[string]any(m)
}

func firstLine(err error) string {
	s := err.Error()
	for i, r := range s {
		if r == '\n' {
			return s[:i]
		}
	}
	return s
}
