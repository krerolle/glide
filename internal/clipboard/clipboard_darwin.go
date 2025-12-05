//go:build darwin

package clipboard

import (
	"os/exec"
	"strings"
)

type darwinClipboard struct{}

func newClipboard() Clipboard {
	return &darwinClipboard{}
}

// Copy copies text to the clipboard using pbcopy.
func (c *darwinClipboard) Copy(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// CopyPrimary copies text to the primary selection (same as Copy on macOS).
func (c *darwinClipboard) CopyPrimary(text string) error {
	return c.Copy(text)
}

// Paste retrieves text from the clipboard using pbpaste.
func (c *darwinClipboard) Paste() (string, error) {
	cmd := exec.Command("pbpaste")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// PastePrimary retrieves text from the primary selection (same as Paste on macOS).
func (c *darwinClipboard) PastePrimary() (string, error) {
	return c.Paste()
}
