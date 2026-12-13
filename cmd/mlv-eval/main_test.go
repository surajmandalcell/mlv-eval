package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitTakesFlagsAfterThePreset(t *testing.T) {
	dir := t.TempDir()
	if code := cmdInit([]string{"text2json", "-dir", dir}); code != 0 {
		t.Fatalf("first init exit = %d", code)
	}
	if code := cmdInit([]string{"text2json", "-dir", dir, "-force"}); code != 0 {
		t.Fatalf("init <preset> -force exit = %d, want 0", code)
	}
	if _, err := os.Stat(filepath.Join(dir, "schema.json")); err != nil {
		t.Fatalf("wrote the wrong preset: %v", err)
	}
}
