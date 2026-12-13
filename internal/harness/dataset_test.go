package harness

import (
	"os"
	"path/filepath"
	"testing"
)

func writeDataset(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "cases.jsonl")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadDatasetSkipsBlanksAndComments(t *testing.T) {
	cases, err := LoadDataset(writeDataset(t, `
# two real cases below
{"input": {"q": "oat milk"}, "expected": {"ids": ["p_203"]}}

{"input": {"q": "greek yogurt"}, "expected": {"ids": ["p_812"]}, "tags": ["dairy"]}
`), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 2 {
		t.Fatalf("loaded %d cases, want 2", len(cases))
	}
	if cases[1].Tags[0] != "dairy" {
		t.Fatalf("tags = %v", cases[1].Tags)
	}
	if cases[1].Line != 5 {
		t.Fatalf("line = %d, want 5", cases[1].Line)
	}
}

func TestLoadDatasetRejectsMissingExpected(t *testing.T) {
	for _, line := range []string{
		`{"input": {"q": "a"}}`,
		`{"input": {"q": "a"}, "expected": null}`,
		`{"input": {"q": "a"}, "expected": {}}`,
	} {
		if _, err := LoadDataset(writeDataset(t, line), true); err == nil {
			t.Errorf("%s: expected an error, the case has nothing to compare against", line)
		}
		if _, err := LoadDataset(writeDataset(t, line), false); err != nil {
			t.Errorf("%s: a schema-only suite needs no expected: %v", line, err)
		}
	}
}

func TestLoadDatasetReportsBadLine(t *testing.T) {
	_, err := LoadDataset(writeDataset(t, "{\"input\": {\"q\": 1}}\n{oops\n"), false)
	if err == nil {
		t.Fatal("expected a parse error naming the line")
	}
}

func TestCaseIDIgnoresFormattingAndKeyOrder(t *testing.T) {
	a, err := LoadDataset(writeDataset(t, `{"input":{"q":"oat milk","n":2},"expected":{"ids":["p_203"]}}`), true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadDataset(writeDataset(t, `{"expected": {"ids": ["p_203"]}, "input": {"n": 2, "q": "oat milk"}}`), true)
	if err != nil {
		t.Fatal(err)
	}
	if a[0].ID != b[0].ID {
		t.Fatalf("ids drifted: %s vs %s", a[0].ID, b[0].ID)
	}
	if len(a[0].ID) != 12 {
		t.Fatalf("id = %q, want 12 chars", a[0].ID)
	}
}

func TestCaseIDDiffersByContent(t *testing.T) {
	cs, err := LoadDataset(writeDataset(t, "{\"input\":{\"q\":\"a\"}}\n{\"input\":{\"q\":\"b\"}}\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	if cs[0].ID == cs[1].ID {
		t.Fatal("different cases share an id")
	}
}
