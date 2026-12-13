package preset

import (
	"testing"

	"github.com/surajmandalcell/mlv-eval/examples"
	"gopkg.in/yaml.v3"
)

func TestUnknownPreset(t *testing.T) {
	if _, ok := Get("nope"); ok {
		t.Fatal("expected no preset")
	}
	if Defaults("nope") != nil {
		t.Fatal("expected no default scorers")
	}
}

func TestImage2metaGatesOnIoUNotFields(t *testing.T) {
	raw, err := examples.FS.ReadFile("image2meta/mlv-eval.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Suites []struct {
			Gate map[string]float64 `yaml:"gate"`
		} `yaml:"suites"`
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	gate := cfg.Suites[0].Gate
	if _, ok := gate["fields"]; ok {
		t.Fatal("fields compares detections by list position, it must not gate image2meta")
	}
	if _, ok := gate["iou"]; !ok {
		t.Fatal("image2meta must gate on iou")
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
