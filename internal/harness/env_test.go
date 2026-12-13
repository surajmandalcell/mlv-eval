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

func TestExpandEnvLeavesCommentsAlone(t *testing.T) {
	out, err := expandEnv([]byte("target: local  # or ${MLV_TARGET}\n# also ${MLV_OTHER}\n"))
	if err != nil {
		t.Fatalf("a commented out variable must not fail the run: %v", err)
	}
	if string(out) != "target: local  # or ${MLV_TARGET}\n# also ${MLV_OTHER}\n" {
		t.Fatalf("comments were rewritten: %q", out)
	}
}

func TestExpandEnvApostropheDoesNotHideAComment(t *testing.T) {
	line := "name: it's a test  # set ${MLV_UNSET_EXAMPLE} later\n"
	out, err := expandEnv([]byte(line))
	if err != nil {
		t.Fatalf("an apostrophe in a value opened a fake quote: %v", err)
	}
	if string(out) != line {
		t.Fatalf("expanded = %q", out)
	}
}

func TestExpandEnvStillSeesQuotedHash(t *testing.T) {
	t.Setenv("MLV_TARGET", "http://x")
	out, err := expandEnv([]byte(`a: "# ${MLV_TARGET}"`))
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `a: "# http://x"` {
		t.Fatalf("expanded = %q", out)
	}
}
