package clipboard

import (
	"encoding/base64"
	"fmt"
	"io"
)

// OSC 52 escape sequence for clipboard operations.
// Format: ESC ] 52 ; c ; <base64-data> ESC \
// The 'c' parameter means system clipboard.
// Terminal emulators like xterm.js, kitty, iTerm2, Alacritty support this.

const (
	// OSC52Start is the beginning of an OSC 52 sequence
	OSC52Start = "\x1b]52;"
	// OSC52End is the string terminator (ST)
	OSC52End = "\x1b\\"
)

// OSC52Writer writes clipboard data using OSC 52 escape sequences.
// This allows copying to the system clipboard through terminal emulators
// that support OSC 52, without needing external tools like xclip or clip.exe.
type OSC52Writer struct {
	// w is the output writer (typically os.Stdout for the parent terminal)
	w io.Writer
}

// NewOSC52Writer creates a new OSC52Writer that writes to the given io.Writer.
func NewOSC52Writer(w io.Writer) *OSC52Writer {
	return &OSC52Writer{w: w}
}

// Copy copies text to the system clipboard using OSC 52.
// The 'c' parameter targets the system clipboard (as opposed to primary selection).
func (o *OSC52Writer) Copy(text string) error {
	return o.write("c", text)
}

// CopyPrimary copies text to the primary selection using OSC 52.
// The 'p' parameter targets the primary selection (X11).
// Note: Not all terminals support primary selection via OSC 52.
func (o *OSC52Writer) CopyPrimary(text string) error {
	return o.write("p", text)
}

// CopyBoth copies text to both clipboard and primary selection.
func (o *OSC52Writer) CopyBoth(text string) error {
	return o.write("pc", text)
}

// write sends an OSC 52 sequence for the given selection target.
// target can be:
//   - "c" for clipboard
//   - "p" for primary selection
//   - "pc" or "cp" for both
func (o *OSC52Writer) write(target, text string) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	seq := fmt.Sprintf("%s%s;%s%s", OSC52Start, target, encoded, OSC52End)
	_, err := o.w.Write([]byte(seq))
	return err
}

// Clear clears the clipboard using OSC 52.
// An empty base64 string signals the terminal to clear the clipboard.
func (o *OSC52Writer) Clear() error {
	seq := fmt.Sprintf("%sc;%s", OSC52Start, OSC52End)
	_, err := o.w.Write([]byte(seq))
	return err
}
