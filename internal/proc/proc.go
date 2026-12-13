// Package proc runs child programs so that a timeout kills everything they
// started, not just the shell at the top.
package proc

import (
	"os/exec"
	"time"
)

// waitDelay bounds how long Wait blocks on stdout and stderr after the process
// is killed, in case a grandchild kept the pipes open.
const waitDelay = 2 * time.Second

// Group puts cmd in its own process group and makes context cancellation kill
// the whole group. Call it before cmd.Start.
func Group(cmd *exec.Cmd) {
	setGroup(cmd)
	cmd.WaitDelay = waitDelay
}
