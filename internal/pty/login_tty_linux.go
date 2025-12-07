//go:build linux

package pty

import (
	"os"
	"os/exec"

	"github.com/creack/pty"
)

// startWithLoginTty starts a command with proper PTY setup.
// creack/pty v1.1.24 already sets Setsid=true and Setctty=true which should
// be sufficient for most terminal programs including fzf.
func startWithLoginTty(cmd *exec.Cmd) (*os.File, error) {
	return pty.Start(cmd)
}
