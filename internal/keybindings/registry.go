package keybindings

import (
	"fmt"
	"strings"
	"sync"

	"github.com/gdamore/tcell/v2"
)

// Mode represents the context where a keybinding is active.
type Mode int

const (
	ModeNormal Mode = iota
	ModeCopy
	ModeResize
	ModeGlobal
)

// String returns the string representation of the mode.
func (m Mode) String() string {
	switch m {
	case ModeNormal:
		return "normal"
	case ModeCopy:
		return "copy"
	case ModeResize:
		return "resize"
	case ModeGlobal:
		return "global"
	default:
		return "unknown"
	}
}

// Key represents a key combination.
type Key struct {
	Rune      rune
	Key       tcell.Key
	Modifiers tcell.ModMask
}

// String returns a human-readable representation of the key.
func (k Key) String() string {
	var parts []string

	if k.Modifiers&tcell.ModCtrl != 0 {
		parts = append(parts, "ctrl")
	}
	if k.Modifiers&tcell.ModAlt != 0 {
		parts = append(parts, "alt")
	}
	if k.Modifiers&tcell.ModShift != 0 {
		parts = append(parts, "shift")
	}

	if k.Key != tcell.KeyRune {
		parts = append(parts, keyName(k.Key))
	} else if k.Rune != 0 {
		parts = append(parts, string(k.Rune))
	}

	return strings.Join(parts, "+")
}

// Binding represents a key-to-action mapping.
type Binding struct {
	Key         Key
	Mode        Mode
	Action      string
	Description string
}

// Registry manages keybinding registration and lookup.
type Registry struct {
	mu       sync.RWMutex
	bindings map[Mode]map[Key]Binding
	parser   *Parser
}

// NewRegistry creates a new keybinding registry.
func NewRegistry() *Registry {
	return &Registry{
		bindings: make(map[Mode]map[Key]Binding),
		parser:   NewParser(),
	}
}

// Register adds a keybinding.
func (r *Registry) Register(binding Binding) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.bindings[binding.Mode] == nil {
		r.bindings[binding.Mode] = make(map[Key]Binding)
	}

	r.bindings[binding.Mode][binding.Key] = binding
	return nil
}

// RegisterFromString parses and registers a keybinding from string format.
func (r *Registry) RegisterFromString(keyStr string, mode Mode, action, description string) error {
	key, err := r.parser.Parse(keyStr)
	if err != nil {
		return fmt.Errorf("failed to parse key %q: %w", keyStr, err)
	}

	return r.Register(Binding{
		Key:         key,
		Mode:        mode,
		Action:      action,
		Description: description,
	})
}

// Unregister removes a keybinding.
func (r *Registry) Unregister(key Key, mode Mode) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.bindings[mode] == nil {
		return nil
	}

	delete(r.bindings[mode], key)
	return nil
}

// Lookup finds the action for a key in a mode.
// It first checks the specific mode, then falls back to global mode.
func (r *Registry) Lookup(key Key, mode Mode) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if modeBindings, ok := r.bindings[mode]; ok {
		if binding, ok := modeBindings[key]; ok {
			return binding.Action, true
		}
	}

	if mode != ModeGlobal {
		if globalBindings, ok := r.bindings[ModeGlobal]; ok {
			if binding, ok := globalBindings[key]; ok {
				return binding.Action, true
			}
		}
	}

	return "", false
}

// GetAll returns all keybindings.
func (r *Registry) GetAll() []Binding {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var all []Binding
	for _, modeBindings := range r.bindings {
		for _, binding := range modeBindings {
			all = append(all, binding)
		}
	}
	return all
}

// GetByMode returns keybindings for a specific mode.
func (r *Registry) GetByMode(mode Mode) []Binding {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []Binding
	if modeBindings, ok := r.bindings[mode]; ok {
		for _, binding := range modeBindings {
			result = append(result, binding)
		}
	}
	return result
}

// LoadPreset loads a keybinding preset by name.
func (r *Registry) LoadPreset(preset string) error {
	r.Clear()

	switch preset {
	case "default":
		return LoadDefaultPreset(r)
	case "tmux":
		return LoadTmuxPreset(r)
	default:
		return fmt.Errorf("unknown preset: %s", preset)
	}
}

// Clear removes all keybindings.
func (r *Registry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bindings = make(map[Mode]map[Key]Binding)
}

// keyName returns the name of a tcell key.
func keyName(key tcell.Key) string {
	switch key {
	case tcell.KeyEscape:
		return "escape"
	case tcell.KeyEnter:
		return "enter"
	case tcell.KeyTab:
		return "tab"
	case tcell.KeyBackspace:
		return "backspace"
	case tcell.KeyBackspace2:
		return "backspace"
	case tcell.KeyDelete:
		return "delete"
	case tcell.KeyInsert:
		return "insert"
	case tcell.KeyUp:
		return "up"
	case tcell.KeyDown:
		return "down"
	case tcell.KeyLeft:
		return "left"
	case tcell.KeyRight:
		return "right"
	case tcell.KeyHome:
		return "home"
	case tcell.KeyEnd:
		return "end"
	case tcell.KeyPgUp:
		return "pageup"
	case tcell.KeyPgDn:
		return "pagedown"
	case tcell.KeyF1:
		return "f1"
	case tcell.KeyF2:
		return "f2"
	case tcell.KeyF3:
		return "f3"
	case tcell.KeyF4:
		return "f4"
	case tcell.KeyF5:
		return "f5"
	case tcell.KeyF6:
		return "f6"
	case tcell.KeyF7:
		return "f7"
	case tcell.KeyF8:
		return "f8"
	case tcell.KeyF9:
		return "f9"
	case tcell.KeyF10:
		return "f10"
	case tcell.KeyF11:
		return "f11"
	case tcell.KeyF12:
		return "f12"
	default:
		return fmt.Sprintf("key(%d)", key)
	}
}
