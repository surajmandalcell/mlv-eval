package harness

import (
	"context"
	"testing"
	"time"
)

func TestCommandCallerRoundTrip(t *testing.T) {
	caller, err := NewCaller(Target{Command: "cat"}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	out, err := caller.Call(context.Background(), Case{ID: "abc123", Input: map[string]any{"q": "oat milk"}})
	if err != nil {
		t.Fatal(err)
	}
	if out["case_id"] != "abc123" {
		t.Fatalf("case id not passed on stdin: %v", out)
	}
}

func TestCommandCallerSetsCaseEnv(t *testing.T) {
	caller, _ := NewCaller(Target{Command: `printf '{"seen":"%s"}' "$MLV_CASE"`}, t.TempDir())
	out, err := caller.Call(context.Background(), Case{ID: "deadbeef"})
	if err != nil {
		t.Fatal(err)
	}
	if out["seen"] != "deadbeef" {
		t.Fatalf("MLV_CASE = %v", out["seen"])
	}
}

func TestCommandCallerSurfacesFailure(t *testing.T) {
	caller, _ := NewCaller(Target{Command: "echo nope >&2; exit 3"}, t.TempDir())
	if _, err := caller.Call(context.Background(), Case{ID: "x"}); err == nil {
		t.Fatal("expected an error from a failing command")
	}
}

func TestCommandTimeoutKillsTheWholeGroup(t *testing.T) {
	// the backgrounded sleep keeps stdout open after sh is killed
	caller, _ := NewCaller(Target{Command: "sleep 3 & wait"}, t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := caller.Call(ctx, Case{ID: "x"}); err == nil {
		t.Fatal("expected a timeout error")
	}
	if took := time.Since(start); took > time.Second {
		t.Fatalf("call took %v, the child group was not killed on timeout", took)
	}
}

func TestSelfCommandUsesTheRunningBinary(t *testing.T) {
	cases := map[string]string{
		"mlv-eval mock text2json": `'/opt/x y/mlv-eval' mock text2json`,
		"mlv-eval":                `'/opt/x y/mlv-eval'`,
		"./my-agent --fast":       "./my-agent --fast",
		"mlv-evaluator run":       "mlv-evaluator run",
	}
	for in, want := range cases {
		if got := SelfCommand(in, "/opt/x y/mlv-eval"); got != want {
			t.Errorf("SelfCommand(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCommandNullOutputIsAnError(t *testing.T) {
	caller, _ := NewCaller(Target{Command: "echo null"}, t.TempDir())
	if _, err := caller.Call(context.Background(), Case{ID: "x"}); err == nil {
		t.Fatal("a null answer must be an error, not an empty output")
	}
}
