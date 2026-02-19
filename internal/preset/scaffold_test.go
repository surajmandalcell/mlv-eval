package preset

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScaffoldWritesARunnableProject(t *testing.T) {
	dir := t.TempDir()
	written, err := Scaffold("image2meta", dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) < 4 {
		t.Fatalf("wrote %v, expected a config, cases, schema and images", written)
	}
	for _, want := range []string{"mlv-eval.yaml", "cases.jsonl", "schema.json", "imgs/shelf_01.png"} {
		if _, err := os.Stat(filepath.Join(dir, want)); err != nil {
			t.Fatalf("missing %s: %v", want, err)
		}
	}
}

func TestScaffoldRefusesToClobber(t *testing.T) {
	dir := t.TempDir()
	if _, err := Scaffold("query2rank", dir, false); err != nil {
		t.Fatal(err)
	}
	if _, err := Scaffold("query2rank", dir, false); err == nil {
		t.Fatal("expected init to refuse to overwrite")
	}
	if _, err := Scaffold("query2rank", dir, true); err != nil {
		t.Fatalf("-force should overwrite: %v", err)
	}
}

func TestScaffoldUnknownPresetNamesTheOptions(t *testing.T) {
	_, err := Scaffold("nope", t.TempDir(), false)
	if err == nil {
		t.Fatal("expected an error")
	}
}
