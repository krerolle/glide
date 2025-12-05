//go:build linux

package clipboard

import (
	"os/exec"
	"strings"
)

type linuxClipboard struct{}

func newClipboard() Clipboard {
	return &linuxClipboard{}
}

// Copy copies text to the clipboard using xclip.
func (c *linuxClipboard) Copy(text string) error {
	cmd := exec.Command("xclip", "-selection", "clipboard")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// CopyPrimary copies text to the primary selection using xclip.
func (c *linuxClipboard) CopyPrimary(text string) error {
	cmd := exec.Command("xclip", "-selection", "primary")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// Paste retrieves text from the clipboard using xclip.
func (c *linuxClipboard) Paste() (string, error) {
	cmd := exec.Command("xclip", "-selection", "clipboard", "-o")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// PastePrimary retrieves text from the primary selection using xclip.
func (c *linuxClipboard) PastePrimary() (string, error) {
	cmd := exec.Command("xclip", "-selection", "primary", "-o")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}
