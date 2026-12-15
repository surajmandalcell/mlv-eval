package harness

import (
	"os"
	"path/filepath"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "mlv-eval.yaml")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRelativeConfigResolvesCommandInputs(t *testing.T) {
	c, err := Load("../../examples/image2meta/mlv-eval.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(c.Dir) {
		t.Fatalf("resolve %q before the target changes working directory", c.Dir)
	}
}

func TestLoadScalarTarget(t *testing.T) {
	c, err := Load(writeConfig(t, `
target: http://localhost:9000/eval
suites:
  - name: search
    dataset: cases.jsonl
    scorers: [exact]
    gate: { exact: 0.9 }
`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Target.HTTP != "http://localhost:9000/eval" {
		t.Fatalf("http target = %q", c.Target.HTTP)
	}
	if got := c.Suites[0].Gate["exact"]; got != 0.9 {
		t.Fatalf("gate = %v", got)
	}
}

func TestLoadCommandTarget(t *testing.T) {
	c, err := Load(writeConfig(t, `
target:
  command: ./mock
suites:
  - dataset: cases.jsonl
`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Target.Command != "./mock" {
		t.Fatalf("command target = %q", c.Target.Command)
	}
	if c.Suites[0].Name != "suite1" {
		t.Fatalf("fallback name = %q", c.Suites[0].Name)
	}
}

func TestLoadRejectsGateOutsideZeroToOne(t *testing.T) {
	for _, v := range []string{"1.5", "-0.1", "85"} {
		_, err := Load(writeConfig(t, "target: http://x\nsuites:\n  - dataset: c.jsonl\n    scorers: [exact]\n    gate: { exact: "+v+" }\n"))
		if err == nil {
			t.Errorf("gate %s: expected an error, scores are in [0,1]", v)
		}
	}
}

func TestLoadRejectsEmptyTarget(t *testing.T) {
	if _, err := Load(writeConfig(t, "suites:\n  - dataset: c.jsonl\n")); err == nil {
		t.Fatal("expected an error for a missing target")
	}
}
