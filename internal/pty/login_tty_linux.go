//go:build linux

package pty

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

// loginTty implements login_tty(3) in pure Go without CGO.
// This makes the PTY slave the controlling terminal for the process.
//
// Equivalent to the C function:
//   int login_tty(int fd) {
//       setsid();
//       ioctl(fd, TIOCSCTTY, 0);
//       dup2(fd, 0); dup2(fd, 1); dup2(fd, 2);
//       if (fd > 2) close(fd);
//       return 0;
//   }
//
// This is required for programs like fzf that need to read from /dev/tty.
// Without login_tty, /dev/tty has wrong permissions (write-only instead of read+write).
func loginTty(fd int) error {
	// 1. Create a new session and make this process the session leader
	if _, err := unix.Setsid(); err != nil {
		return fmt.Errorf("setsid: %w", err)
	}

	// 2. Make the PTY slave the controlling terminal (TIOCSCTTY)
	if err := unix.IoctlSetInt(fd, unix.TIOCSCTTY, 0); err != nil {
		return fmt.Errorf("ioctl TIOCSCTTY: %w", err)
	}

	// 3. Redirect stdin, stdout, stderr to the PTY slave
	for i := 0; i < 3; i++ {
		if err := unix.Dup2(fd, i); err != nil {
			return fmt.Errorf("dup2(%d, %d): %w", fd, i, err)
		}
	}

	// 4. Close the original fd if it's not stdin/stdout/stderr
	if fd > 2 {
		unix.Close(fd)
	}

	return nil
}

// startWithLoginTty starts a command with login_tty setup in the child process.
// This enables /dev/tty access for interactive programs like fzf.
func startWithLoginTty(cmd *exec.Cmd) (*os.File, error) {
	// Open PTY master
	ptmx, tty, err := pty.Open()
	if err != nil {
		return nil, fmt.Errorf("pty.Open: %w", err)
	}

	// Get the slave fd for passing to child
	slaveFd := int(tty.Fd())

	// Setup command stdin/stdout/stderr to use the slave
	cmd.Stdin = tty
	cmd.Stdout = tty
	cmd.Stderr = tty

	// Setup SysProcAttr with a function to call in the child process
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}

	// We can't call Go functions directly in the child after fork,
	// but we can use Setsid + Setctty which is what login_tty does
	cmd.SysProcAttr.Setsid = true
	cmd.SysProcAttr.Setctty = true
	cmd.SysProcAttr.Ctty = slaveFd

	// Start the command
	if err := cmd.Start(); err != nil {
		ptmx.Close()
		tty.Close()
		return nil, fmt.Errorf("cmd.Start: %w", err)
	}

	// Close the slave in the parent process
	tty.Close()

	return ptmx, nil
}

