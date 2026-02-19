package preset

import (
	"testing"

	"github.com/surajmandalcell/mlv-eval/examples"
)

func TestUnknownPreset(t *testing.T) {
	if _, ok := Get("nope"); ok {
		t.Fatal("expected no preset")
	}
	if Defaults("nope") != nil {
		t.Fatal("expected no default scorers")
	}
}

func TestRegisteredPresetsAreUsable(t *testing.T) {
	for _, name := range Names() {
		p, ok := Get(name)
		if !ok {
			t.Fatalf("%s: registered but not gettable", name)
		}
		if p.Summary == "" || len(p.Scorers) == 0 {
			t.Fatalf("%s: needs a summary and scorers", name)
		}
		if _, err := examples.FS.ReadFile(name + "/mlv-eval.yaml"); err != nil {
			t.Fatalf("%s: scaffold is missing mlv-eval.yaml: %v", name, err)
		}
		if _, err := examples.FS.ReadFile(name + "/cases.jsonl"); err != nil {
			t.Fatalf("%s: scaffold is missing cases.jsonl: %v", name, err)
		}
	}
}
