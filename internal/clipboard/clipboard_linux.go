//go:build linux

package clipboard

import (
	"os"
	"os/exec"
	"strings"
	"sync"
)

type linuxClipboard struct {
	isWSL         bool
	hasWin32yank  bool
	win32yankPath string
	detectOnce    sync.Once
}

func newClipboard() Clipboard {
	// Detect WSL by checking for WSL-specific environment or files
	isWSL := false
	if _, err := os.Stat("/proc/sys/fs/binfmt_misc/WSLInterop"); err == nil {
		isWSL = true
	} else if strings.Contains(strings.ToLower(os.Getenv("WSL_DISTRO_NAME")), "") && os.Getenv("WSL_DISTRO_NAME") != "" {
		isWSL = true
	} else if data, err := os.ReadFile("/proc/version"); err == nil && strings.Contains(strings.ToLower(string(data)), "microsoft") {
		isWSL = true
	}

	return &linuxClipboard{isWSL: isWSL}
}

// detectWin32yank checks if win32yank.exe is available for faster clipboard access
func (c *linuxClipboard) detectWin32yank() {
	c.detectOnce.Do(func() {
		// Check common locations for win32yank.exe
		paths := []string{
			"win32yank.exe", // In PATH
			"/mnt/c/Users/" + os.Getenv("USER") + "/bin/win32yank.exe",
			"/mnt/c/Windows/System32/win32yank.exe",
		}
		for _, p := range paths {
			if path, err := exec.LookPath(p); err == nil {
				c.hasWin32yank = true
				c.win32yankPath = path
				return
			}
		}
	})
}

// Copy copies text to the clipboard.
func (c *linuxClipboard) Copy(text string) error {
	if c.isWSL {
		return c.copyWSL(text)
	}
	return c.copyXclip(text, "clipboard")
}

// CopyPrimary copies text to the primary selection.
func (c *linuxClipboard) CopyPrimary(text string) error {
	if c.isWSL {
		// WSL doesn't have PRIMARY selection, just copy to clipboard
		return c.copyWSL(text)
	}
	return c.copyXclip(text, "primary")
}

// Paste retrieves text from the clipboard.
func (c *linuxClipboard) Paste() (string, error) {
	if c.isWSL {
		return c.pasteWSL()
	}
	return c.pasteXclip("clipboard")
}

// PastePrimary retrieves text from the primary selection.
func (c *linuxClipboard) PastePrimary() (string, error) {
	if c.isWSL {
		// WSL doesn't have PRIMARY selection, just paste from clipboard
		return c.pasteWSL()
	}
	return c.pasteXclip("primary")
}

// copyWSL copies text using Windows clipboard via clip.exe
func (c *linuxClipboard) copyWSL(text string) error {
	c.detectWin32yank()

	if c.hasWin32yank {
		cmd := exec.Command(c.win32yankPath, "-i", "--crlf")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	}

	cmd := exec.Command("clip.exe")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// pasteWSL pastes text using Windows clipboard
// Uses win32yank.exe if available (much faster than PowerShell)
func (c *linuxClipboard) pasteWSL() (string, error) {
	c.detectWin32yank()

	if c.hasWin32yank {
		cmd := exec.Command(c.win32yankPath, "-o", "--lf")
		out, err := cmd.Output()
		if err != nil {
			return "", err
		}
		return string(out), nil
	}

	// Fallback to PowerShell (slower but always available)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NoLogo", "-NonInteractive", "-Command", "Get-Clipboard -Raw")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	// PowerShell adds CRLF, convert to LF
	result := strings.ReplaceAll(string(out), "\r\n", "\n")
	result = strings.TrimSuffix(result, "\n")
	return result, nil
}

// copyXclip copies text using xclip
func (c *linuxClipboard) copyXclip(text, selection string) error {
	cmd := exec.Command("xclip", "-selection", selection)
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// pasteXclip pastes text using xclip
func (c *linuxClipboard) pasteXclip(selection string) (string, error) {
	cmd := exec.Command("xclip", "-selection", selection, "-o")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}
