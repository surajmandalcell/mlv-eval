package scorer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeScript(t *testing.T, body string) (dir, name string) {
	t.Helper()
	dir = t.TempDir()
	name = "./score.sh"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, name
}

func runScript(t *testing.T, body string, in Input) Result {
	t.Helper()
	dir, name := writeScript(t, body)
	s, err := Get(name, Params{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	return s(in)
}

func TestExecScorerReadsCaseAndPrintsNumber(t *testing.T) {
	// passes only when stdin carries input, expected and output
	body := `c=$(cat)
echo "$c" | grep -q '"input":{"q":"hello"}' && echo "$c" | grep -q '"expected":{"a":1}' && echo 0.75 || echo 0
`
	r := runScript(t, body, Input{
		Input:    map[string]any{"q": "hello"},
		Expected: map[string]any{"a": 1.0},
		Output:   map[string]any{"a": 2.0},
	})
	if r.Score != 0.75 {
		t.Fatalf("score = %v (%s)", r.Score, r.Reason)
	}
}

func TestExecScorerAcceptsJSONVerdict(t *testing.T) {
	r := runScript(t, `echo '{"score": 0.5, "pass": false, "reason": "half right"}'`+"\n", Input{})
	if r.Score != 0.5 || r.Reason != "half right" {
		t.Fatalf("got %+v", r)
	}
}

func TestExecScorerRejectsOutOfRange(t *testing.T) {
	r := runScript(t, "echo 1.5\n", Input{})
	if r.Score != 0 || !strings.Contains(r.Reason, "[0,1]") {
		t.Fatalf("got %+v, want a miss naming the range", r)
	}
}

func TestExecScorerFailureIsAMiss(t *testing.T) {
	r := runScript(t, "echo broken >&2; exit 3\n", Input{})
	if r.Score != 0 || !strings.Contains(r.Reason, "broken") {
		t.Fatalf("got %+v", r)
	}
}

func TestExecScorerTimesOut(t *testing.T) {
	old := execTimeout
	execTimeout = 100 * time.Millisecond
	defer func() { execTimeout = old }()

	start := time.Now()
	r := runScript(t, "sleep 3 & wait\necho 1\n", Input{})
	if r.Score != 0 {
		t.Fatalf("score = %v, a hung scorer must not pass", r.Score)
	}
	if took := time.Since(start); took > time.Second {
		t.Fatalf("took %v, the scorer's process group was not killed", took)
	}
}

func TestExecScorerWithConfigInCurrentDir(t *testing.T) {
	dir, name := writeScript(t, "echo 0.5\n")
	t.Chdir(dir)
	s, err := Get(name, Params{Dir: "."}) // mlv-eval run with ./mlv-eval.yaml
	if err != nil {
		t.Fatal(err)
	}
	if r := s(Input{}); r.Score != 0.5 {
		t.Fatalf("got %+v, the scorer was looked up on PATH instead of in the config folder", r)
	}
}

func TestExecScorerMissingFileFailsUpFront(t *testing.T) {
	if _, err := Get("./nope.py", Params{Dir: t.TempDir()}); err == nil {
		t.Fatal("expected an error for a scorer path that does not exist")
	}
}
