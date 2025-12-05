package contexts

import (
	"github.com/gdamore/tcell/v2"
	"github.com/glide-term/glide/internal/keybindings"
)

// NormalContext handles input in normal mode.
type NormalContext struct {
	manager  *Manager
	registry *keybindings.Registry
}

// NewNormalContext creates a new normal mode context.
func NewNormalContext(manager *Manager, registry *keybindings.Registry) *NormalContext {
	return &NormalContext{
		manager:  manager,
		registry: registry,
	}
}

// Mode returns the context's mode.
func (c *NormalContext) Mode() Mode {
	return ModeNormal
}

// HandleKey processes a key event.
func (c *NormalContext) HandleKey(ev *tcell.EventKey) bool {
	// Convert tcell key to our Key type
	key := tcellToKey(ev)

	// Look up action in normal mode bindings
	action, found := c.registry.Lookup(key, keybindings.ModeNormal)
	if !found {
		// Try global bindings
		action, found = c.registry.Lookup(key, keybindings.ModeGlobal)
	}

	if !found {
		// No binding, send to focused pane
		if c.manager.handler != nil {
			data := keyToBytes(ev)
			if len(data) > 0 {
				c.manager.handler.FocusedPaneWrite(data)
				return true
			}
		}
		return false
	}

	// Execute the bound action
	if c.manager.handler != nil {
		c.manager.handler.ExecuteAction(action)
	}
	return true
}

// OnEnter is called when entering normal mode.
func (c *NormalContext) OnEnter() {
	// Nothing special needed
}

// OnExit is called when leaving normal mode.
func (c *NormalContext) OnExit() {
	// Nothing special needed
}

// tcellToKey converts a tcell key event to our Key type.
func tcellToKey(ev *tcell.EventKey) keybindings.Key {
	return keybindings.Key{
		Rune:      ev.Rune(),
		Key:       ev.Key(),
		Modifiers: ev.Modifiers(),
	}
}

// keyToBytes converts a key event to bytes for PTY input.
func keyToBytes(ev *tcell.EventKey) []byte {
	// Handle special keys
	switch ev.Key() {
	case tcell.KeyEnter:
		return []byte{'\r'}
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		return []byte{127}
	case tcell.KeyTab:
		return []byte{'\t'}
	case tcell.KeyEscape:
		return []byte{27}
	case tcell.KeyUp:
		return []byte("\x1b[A")
	case tcell.KeyDown:
		return []byte("\x1b[B")
	case tcell.KeyRight:
		return []byte("\x1b[C")
	case tcell.KeyLeft:
		return []byte("\x1b[D")
	case tcell.KeyHome:
		return []byte("\x1b[H")
	case tcell.KeyEnd:
		return []byte("\x1b[F")
	case tcell.KeyPgUp:
		return []byte("\x1b[5~")
	case tcell.KeyPgDn:
		return []byte("\x1b[6~")
	case tcell.KeyDelete:
		return []byte("\x1b[3~")
	case tcell.KeyInsert:
		return []byte("\x1b[2~")
	case tcell.KeyF1:
		return []byte("\x1bOP")
	case tcell.KeyF2:
		return []byte("\x1bOQ")
	case tcell.KeyF3:
		return []byte("\x1bOR")
	case tcell.KeyF4:
		return []byte("\x1bOS")
	case tcell.KeyF5:
		return []byte("\x1b[15~")
	case tcell.KeyF6:
		return []byte("\x1b[17~")
	case tcell.KeyF7:
		return []byte("\x1b[18~")
	case tcell.KeyF8:
		return []byte("\x1b[19~")
	case tcell.KeyF9:
		return []byte("\x1b[20~")
	case tcell.KeyF10:
		return []byte("\x1b[21~")
	case tcell.KeyF11:
		return []byte("\x1b[23~")
	case tcell.KeyF12:
		return []byte("\x1b[24~")
	case tcell.KeyCtrlSpace:
		return []byte{0}
	case tcell.KeyRune:
		// Handle Ctrl+letter combinations
		if ev.Modifiers()&tcell.ModCtrl != 0 {
			r := ev.Rune()
			if r >= 'a' && r <= 'z' {
				return []byte{byte(r - 'a' + 1)}
			}
			if r >= 'A' && r <= 'Z' {
				return []byte{byte(r - 'A' + 1)}
			}
		}
		// Regular rune
		if ev.Rune() != 0 {
			return []byte(string(ev.Rune()))
		}
	}

	return nil
}
