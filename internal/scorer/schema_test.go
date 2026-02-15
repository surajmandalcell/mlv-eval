package scorer

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSchema(t *testing.T, body string) (dir, name string) {
	t.Helper()
	dir = t.TempDir()
	name = "schema.json"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, name
}

const itemsSchema = `{
  "type": "object",
  "required": ["items"],
  "properties": {
    "items": {
      "type": "array",
      "items": {"type": "object", "required": ["label"]}
    }
  }
}`

func TestSchemaAcceptsValidOutput(t *testing.T) {
	dir, name := writeSchema(t, itemsSchema)
	s, err := Get("schema", Params{Dir: dir, Schema: name})
	if err != nil {
		t.Fatal(err)
	}
	r := s(Input{Output: map[string]any{"items": []any{map[string]any{"label": "oat milk"}}}})
	if r.Score != 1 {
		t.Fatalf("score = %v (%s)", r.Score, r.Reason)
	}
}

func TestSchemaRejectsWrongShape(t *testing.T) {
	dir, name := writeSchema(t, itemsSchema)
	s, _ := Get("schema", Params{Dir: dir, Schema: name})
	r := s(Input{Output: map[string]any{"items": []any{map[string]any{"name": "oat milk"}}}})
	if r.Score != 0 || r.Reason == "" {
		t.Fatalf("score = %v reason = %q", r.Score, r.Reason)
	}
}

func TestSchemaScorerNeedsAFile(t *testing.T) {
	if _, err := Get("schema", Params{}); err == nil {
		t.Fatal("expected an error when no schema is configured")
	}
}
