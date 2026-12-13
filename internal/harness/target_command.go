package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/surajmandalcell/mlv-eval/internal/proc"
)

// commandCaller runs a local program once per case: request json on stdin,
// output json on stdout. Handy for agents that have no http surface.
type commandCaller struct {
	command string
	dir     string
}

func (c *commandCaller) Call(ctx context.Context, k Case) (map[string]any, error) {
	input, err := resolveImage(k.Input, c.dir, false)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(request{CaseID: k.ID, Input: input})
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "sh", "-c", c.command)
	proc.Group(cmd)
	cmd.Dir = c.dir
	cmd.Stdin = bytes.NewReader(body)
	cmd.Env = append(os.Environ(), "MLV_CASE="+k.ID)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("command failed: %w: %s", err, snippet(stderr.Bytes()))
	}
	return decodeOutput("command", stdout.Bytes())
}
