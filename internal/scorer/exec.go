package scorer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/surajmandalcell/mlv-eval/internal/proc"
)

// execTimeout bounds one run of an executable scorer. A var so tests can
// shorten it.
var execTimeout = 30 * time.Second

// IsPath reports whether a scorer name in the config is a program to run
// rather than a built in: it contains a slash or starts with a dot.
func IsPath(name string) bool {
	return strings.Contains(name, "/") || strings.HasPrefix(name, ".")
}

// Exec runs the program at path once per case. The case goes in on stdin as
// {"input", "expected", "output"}; the program prints a number in [0,1] or a
// json object {"score": x, "reason": "..."}. Anything else scores 0, with the
// problem as the reason.
func Exec(path string) (Scorer, error) {
	// absolute, so exec never searches PATH for a bare name like "score.sh"
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("scorer %s: %w", path, err)
	}
	return func(in Input) Result {
		body, err := json.Marshal(map[string]any{"input": in.Input, "expected": in.Expected, "output": in.Output})
		if err != nil {
			return miss("scorer input: %s", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), execTimeout)
		defer cancel()
		cmd := exec.CommandContext(ctx, path)
		proc.Group(cmd)
		cmd.Dir = filepath.Dir(path)
		cmd.Stdin = bytes.NewReader(body)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil {
			if ctx.Err() != nil {
				return miss("scorer timed out after %s", execTimeout)
			}
			return miss("scorer failed: %s: %s", err, strings.TrimSpace(stderr.String()))
		}
		return parseVerdict(stdout.Bytes())
	}, nil
}

func parseVerdict(raw []byte) Result {
	text := strings.TrimSpace(string(raw))
	var v struct {
		Score  *float64 `json:"score"`
		Reason string   `json:"reason"`
	}
	if f, err := strconv.ParseFloat(text, 64); err == nil {
		v.Score = &f
	} else if err := json.Unmarshal([]byte(text), &v); err != nil || v.Score == nil {
		return miss("scorer printed %q, want a number or {\"score\": x}", short(text))
	}
	if !(*v.Score >= 0 && *v.Score <= 1) { // also catches NaN
		return miss("scorer score %v is outside [0,1]", *v.Score)
	}
	return Result{Score: *v.Score, Reason: v.Reason}
}

func short(s string) string {
	if len(s) > 80 {
		return s[:80] + "..."
	}
	return s
}
