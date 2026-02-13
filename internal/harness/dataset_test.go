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
`))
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

func TestLoadDatasetReportsBadLine(t *testing.T) {
	_, err := LoadDataset(writeDataset(t, "{\"input\": {\"q\": 1}}\n{oops\n"))
	if err == nil {
		t.Fatal("expected a parse error naming the line")
	}
}
