package preset

import "testing"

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
		if len(p.Files) == 0 {
			t.Fatalf("%s: needs scaffold files", name)
		}
		if _, ok := p.Files["mlv-eval.yaml"]; !ok {
			t.Fatalf("%s: scaffold must include mlv-eval.yaml", name)
		}
	}
}
