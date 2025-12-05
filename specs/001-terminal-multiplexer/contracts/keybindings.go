package contracts

// Keybinding Interfaces
// =====================

// BindingMode represents the context where a keybinding is active.
type BindingMode int

const (
	BindingModeNormal BindingMode = iota
	BindingModeCopy
	BindingModeResize
	BindingModeGlobal
)

// Key represents a key combination.
type Key struct {
	Rune      rune
	Key       int // tcell.Key value
	Modifiers int // Ctrl, Alt, Shift flags
}

// Keybinding represents a key-to-action mapping.
type Keybinding struct {
	Key         Key
	Mode        BindingMode
	Action      string
	Description string
}

// KeybindingRegistry manages keybinding registration and lookup.
type KeybindingRegistry interface {
	// Register adds a keybinding.
	Register(binding Keybinding) error

	// Unregister removes a keybinding.
	Unregister(key Key, mode BindingMode) error

	// Lookup finds the action for a key in a mode.
	Lookup(key Key, mode BindingMode) (string, bool)

	// GetAll returns all keybindings.
	GetAll() []Keybinding

	// GetByMode returns keybindings for a specific mode.
	GetByMode(mode BindingMode) []Keybinding

	// LoadPreset loads a keybinding preset.
	LoadPreset(preset string) error

	// Clear removes all keybindings.
	Clear()
}

// ActionHandler executes actions triggered by keybindings.
type ActionHandler interface {
	// Execute runs the named action.
	Execute(action string) error

	// RegisterAction registers an action handler.
	RegisterAction(name string, handler func() error)

	// AvailableActions returns all registered action names.
	AvailableActions() []string
}

// KeyParser parses key strings from configuration.
type KeyParser interface {
	// Parse converts a key string to a Key struct.
	// Example: "ctrl+b %" -> Key{...}
	Parse(keyStr string) (Key, error)

	// Format converts a Key to a human-readable string.
	Format(key Key) string
}
