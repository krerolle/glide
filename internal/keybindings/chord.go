package keybindings

import (
	"strings"
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
)

// ChordState represents the state of chord-based keybinding input.
type ChordState int

const (
	ChordNormal  ChordState = iota // Normal state, all input forwarded to PTY
	ChordPending                   // After prefix key, waiting for command key
)

// ChordAction represents an action that can be executed after a chord.
type ChordAction struct {
	Key         rune
	Action      string
	Description string
}

// ChordHandler manages chord-based keybindings with a prefix key.
// All Glide commands use a prefix (default Ctrl+G) to avoid conflicts with shell.
type ChordHandler struct {
	mu sync.Mutex

	state      ChordState
	prefixKey  tcell.Key
	prefixRune rune
	prefixMod  tcell.ModMask
	timeout    time.Duration
	timer      *time.Timer

	bindings map[rune]ChordAction

	onTimeout     func()
	onStateChange func(ChordState)
}

// ChordConfig holds configuration for the chord handler.
type ChordConfig struct {
	PrefixKey  tcell.Key
	PrefixRune rune
	PrefixMod  tcell.ModMask
	Timeout    time.Duration
}

// DefaultChordConfig returns the default chord configuration (Ctrl+B prefix).
func DefaultChordConfig() ChordConfig {
	return ChordConfig{
		PrefixKey:  tcell.KeyRune,
		PrefixRune: 'b',
		PrefixMod:  tcell.ModCtrl,
		Timeout:    500 * time.Millisecond,
	}
}

// NewChordHandler creates a new chord handler with the given configuration.
func NewChordHandler(cfg ChordConfig) *ChordHandler {
	return &ChordHandler{
		state:      ChordNormal,
		prefixKey:  cfg.PrefixKey,
		prefixRune: cfg.PrefixRune,
		prefixMod:  cfg.PrefixMod,
		timeout:    cfg.Timeout,
		bindings:   make(map[rune]ChordAction),
	}
}

// Bind registers an action for a key after the prefix.
func (h *ChordHandler) Bind(key rune, action, description string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.bindings[key] = ChordAction{
		Key:         key,
		Action:      action,
		Description: description,
	}
}

// SetOnTimeout sets the callback for when prefix times out.
func (h *ChordHandler) SetOnTimeout(fn func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onTimeout = fn
}

// SetOnStateChange sets the callback for state changes.
func (h *ChordHandler) SetOnStateChange(fn func(ChordState)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onStateChange = fn
}

// State returns the current chord state.
func (h *ChordHandler) State() ChordState {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state
}

// IsPending returns true if waiting for a chord key.
func (h *ChordHandler) IsPending() bool {
	return h.State() == ChordPending
}

// ChordResult represents the result of handling a key event.
type ChordResult int

const (
	ChordResultForward  ChordResult = iota // Forward key to PTY
	ChordResultConsumed                    // Key consumed (entered pending state)
	ChordResultAction                      // Action should be executed
)

// HandleKey processes a key event and returns what to do with it.
// Returns:
// - ChordResultForward: Forward the key to PTY
// - ChordResultConsumed: Key consumed (entered pending state)
// - ChordResultAction: Execute the returned action string
func (h *ChordHandler) HandleKey(key tcell.Key, r rune, mod tcell.ModMask) (ChordResult, string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	switch h.state {
	case ChordNormal:
		return h.handleNormal(key, r, mod)
	case ChordPending:
		return h.handlePending(key, r, mod)
	}

	return ChordResultForward, ""
}

func (h *ChordHandler) handleNormal(key tcell.Key, r rune, mod tcell.ModMask) (ChordResult, string) {
	// Check if this is the prefix key
	if h.isPrefix(key, r, mod) {
		h.state = ChordPending
		h.startTimer()
		h.notifyStateChange()
		return ChordResultConsumed, ""
	}

	return ChordResultForward, ""
}

func (h *ChordHandler) handlePending(key tcell.Key, r rune, mod tcell.ModMask) (ChordResult, string) {
	h.cancelTimer()

	// Check if this is another prefix (double-prefix sends prefix to PTY)
	if h.isPrefix(key, r, mod) {
		h.state = ChordNormal
		h.notifyStateChange()
		// Return special action to forward the prefix key
		return ChordResultAction, "forward_prefix"
	}

	// Check if we have a binding for this key
	// VS Code style: user keeps Ctrl pressed, so tcell sends KeyCtrl<Letter>
	// We need to convert KeyCtrlA-KeyCtrlZ to their letter equivalent
	lookupRune := r
	if key >= tcell.KeyCtrlA && key <= tcell.KeyCtrlZ {
		// Convert KeyCtrlA (=1) to 'a', KeyCtrlB (=2) to 'b', etc.
		lookupRune = rune('a' + (key - tcell.KeyCtrlA))
	} else if key == tcell.KeyRune && lookupRune >= 'A' && lookupRune <= 'Z' {
		// Also handle uppercase rune input
		lookupRune = lookupRune - 'A' + 'a'
	} else if key == tcell.KeyBackspace {
		// Ctrl+H is often sent as Backspace (ASCII 8)
		// Treat it as 'h' for chord binding purposes
		lookupRune = 'h'
	}

	if action, ok := h.bindings[lookupRune]; ok {
		h.state = ChordNormal
		h.notifyStateChange()
		return ChordResultAction, action.Action
	}

	// Unknown key after prefix - reset and forward both keys
	h.state = ChordNormal
	h.notifyStateChange()
	return ChordResultAction, "forward_prefix_and_key"
}

func (h *ChordHandler) isPrefix(key tcell.Key, r rune, mod tcell.ModMask) bool {
	// tcell sends Ctrl+Letter as KeyCtrlA-KeyCtrlZ, not as KeyRune with ModCtrl
	// So for Ctrl+B prefix, we expect key=KeyCtrlB

	if h.prefixKey == tcell.KeyRune && h.prefixMod == tcell.ModCtrl {
		// We're looking for Ctrl+<letter>
		// tcell represents this as KeyCtrlA + (letter - 'a')
		if h.prefixRune >= 'a' && h.prefixRune <= 'z' {
			expectedKey := tcell.KeyCtrlA + tcell.Key(h.prefixRune-'a')
			if key == expectedKey {
				return true
			}
		}
		// Also check uppercase
		if h.prefixRune >= 'A' && h.prefixRune <= 'Z' {
			expectedKey := tcell.KeyCtrlA + tcell.Key(h.prefixRune-'A')
			if key == expectedKey {
				return true
			}
		}
	}

	// For non-Ctrl prefixes, check directly
	if key == h.prefixKey && mod == h.prefixMod {
		if h.prefixKey == tcell.KeyRune {
			return r == h.prefixRune
		}
		return true
	}

	return false
}

func (h *ChordHandler) startTimer() {
	h.timer = time.AfterFunc(h.timeout, func() {
		h.mu.Lock()
		if h.state == ChordPending {
			h.state = ChordNormal
			callback := h.onTimeout
			h.mu.Unlock()
			if callback != nil {
				callback()
			}
			h.notifyStateChange()
		} else {
			h.mu.Unlock()
		}
	})
}

func (h *ChordHandler) cancelTimer() {
	if h.timer != nil {
		h.timer.Stop()
		h.timer = nil
	}
}

func (h *ChordHandler) notifyStateChange() {
	callback := h.onStateChange
	state := h.state
	if callback != nil {
		go callback(state)
	}
}

// Reset resets the chord handler to normal state.
func (h *ChordHandler) Reset() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.cancelTimer()
	h.state = ChordNormal
}

// GetBindings returns all registered bindings.
func (h *ChordHandler) GetBindings() []ChordAction {
	h.mu.Lock()
	defer h.mu.Unlock()

	result := make([]ChordAction, 0, len(h.bindings))
	for _, action := range h.bindings {
		result = append(result, action)
	}
	return result
}

// PrefixString returns a human-readable string for the prefix key.
func (h *ChordHandler) PrefixString() string {
	var prefix string
	if h.prefixMod&tcell.ModCtrl != 0 {
		prefix = "Ctrl+"
	}
	if h.prefixMod&tcell.ModAlt != 0 {
		prefix += "Alt+"
	}
	if h.prefixKey == tcell.KeyRune {
		prefix += string(h.prefixRune - 'a' + 'A')
	}
	return prefix
}

// ParsePrefixString parses a prefix string like "ctrl+b" into tcell components.
// Returns the key, rune, and modifier mask.
func ParsePrefixString(s string) (tcell.Key, rune, tcell.ModMask) {
	s = strings.ToLower(s)
	var mod tcell.ModMask

	// Parse modifiers
	if strings.Contains(s, "ctrl+") {
		mod |= tcell.ModCtrl
		s = strings.Replace(s, "ctrl+", "", 1)
	}
	if strings.Contains(s, "alt+") {
		mod |= tcell.ModAlt
		s = strings.Replace(s, "alt+", "", 1)
	}
	if strings.Contains(s, "shift+") {
		mod |= tcell.ModShift
		s = strings.Replace(s, "shift+", "", 1)
	}

	// Remaining string should be the key
	if len(s) == 1 {
		return tcell.KeyRune, rune(s[0]), mod
	}

	// Default to 'b' if parsing fails
	return tcell.KeyRune, 'b', mod
}
