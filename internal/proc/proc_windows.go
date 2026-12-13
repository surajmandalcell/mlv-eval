//go:build windows

package proc

import "os/exec"

// shortcut: windows kills only the direct child, grandchildren survive a
// timeout; use a job object if windows targets spawn helpers.
func setGroup(cmd *exec.Cmd) {}
