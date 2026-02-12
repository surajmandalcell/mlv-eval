package harness

import "testing"

func TestExpandEnvUsesValueThenFallback(t *testing.T) {
	t.Setenv("MLV_TARGET", "http://localhost:9000")
	out, err := expandEnv([]byte("a: ${MLV_TARGET}\nb: ${MLV_MISSING:-fallback}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "a: http://localhost:9000\nb: fallback\n" {
		t.Fatalf("expanded = %q", out)
	}
}

func TestExpandEnvReportsMissing(t *testing.T) {
	_, err := expandEnv([]byte("a: ${MLV_NOPE}\n"))
	if err == nil {
		t.Fatal("expected an error naming the unset variable")
	}
}
