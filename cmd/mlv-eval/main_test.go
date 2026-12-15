package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInvalidTrials(t *testing.T) {
	for _, flags := range [][]string{
		{"-trials", "0"}, {"-trials", "3"}, {"-trials", "3", "-mode", "replay"},
		{"-trials", "3", "-retries", "1"}, {"-split", "demo"},
	} {
		args := append([]string{"-c", "../../examples/query2rank/mlv-eval.yaml"}, flags...)
		if code := cmdRun(args); code != 2 {
			t.Errorf("%v: exit %d", flags, code)
		}
	}
}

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
