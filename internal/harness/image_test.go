package harness

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func imageDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "imgs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "imgs", "yogurt.jpg"), []byte("\xff\xd8\xff not-a-real-jpeg"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestHTTPTargetGetsBase64Image(t *testing.T) {
	var got request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"items": []}`))
	}))
	defer srv.Close()

	dir := imageDir(t)
	caller, _ := NewCaller(Target{HTTP: srv.URL}, dir)
	_, err := caller.Call(context.Background(), Case{ID: "x", Input: map[string]any{"image": "imgs/yogurt.jpg"}})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(got.Input["image"].(string))
	if err != nil {
		t.Fatalf("image was not base64: %v", err)
	}
	if string(raw) != "\xff\xd8\xff not-a-real-jpeg" {
		t.Fatalf("image bytes = %q", raw)
	}
	if got.Input["image_name"] != "yogurt.jpg" {
		t.Fatalf("image_name = %v", got.Input["image_name"])
	}
}

func TestCommandTargetGetsAbsolutePath(t *testing.T) {
	dir := imageDir(t)
	caller, _ := NewCaller(Target{Command: "cat"}, dir)
	out, err := caller.Call(context.Background(), Case{ID: "x", Input: map[string]any{"image": "imgs/yogurt.jpg"}})
	if err != nil {
		t.Fatal(err)
	}
	path := out["input"].(map[string]any)["image"].(string)
	if !filepath.IsAbs(path) {
		t.Fatalf("image path = %q, want absolute", path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("path does not resolve: %v", err)
	}
}

func TestNonFileImageValueIsLeftAlone(t *testing.T) {
	in := map[string]any{"image": "https://example.test/a.jpg"}
	out, err := resolveImage(in, t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	if out["image"] != "https://example.test/a.jpg" {
		t.Fatalf("image = %v", out["image"])
	}
}
