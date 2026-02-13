package harness

import (
	"context"
	"testing"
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
