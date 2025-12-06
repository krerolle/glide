package config

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ValidationError represents a configuration validation error with context.
type ValidationError struct {
	Field   string
	Value   interface{}
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("config.%s: %s (got: %v)", e.Field, e.Message, e.Value)
}

// ValidActions is the list of recognized action names.
var ValidActions = map[string]bool{
	"new_tab":          true,
	"close_tab":        true,
	"quit":             true,
	"next_tab":         true,
	"prev_tab":         true,
	"move_tab_left":    true,
	"move_tab_right":   true,
	"scroll_page_up":   true,
	"scroll_page_down": true,
	"reload_config":    true,
}

// Validate checks configuration validity.
func Validate(cfg *Config) error {
	var errs []error

	if err := validateGeneral(&cfg.General); err != nil {
		errs = append(errs, err)
	}

	if err := validateStatusBar(&cfg.StatusBar); err != nil {
		errs = append(errs, err)
	}

	if err := validateKeybindings(&cfg.Keybindings); err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}

func validateGeneral(g *GeneralConfig) error {
	var errs []error

	if g.ScrollbackLines < 100 {
		errs = append(errs, &ValidationError{
			Field:   "general.scrollback_lines",
			Value:   g.ScrollbackLines,
			Message: "must be at least 100",
		})
	}

	if g.ScrollbackLines > 1000000 {
		errs = append(errs, &ValidationError{
			Field:   "general.scrollback_lines",
			Value:   g.ScrollbackLines,
			Message: "must be at most 1000000 to prevent memory issues",
		})
	}

	if g.Shell != "" {
		if _, err := exec.LookPath(g.Shell); err != nil {
			errs = append(errs, &ValidationError{
				Field:   "general.shell",
				Value:   g.Shell,
				Message: "shell not found in PATH",
			})
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

func validateStatusBar(sb *StatusBarConfig) error {
	validPositions := map[string]bool{
		"top":    true,
		"bottom": true,
	}
	if !validPositions[sb.Position] {
		return &ValidationError{
			Field:   "status_bar.position",
			Value:   sb.Position,
			Message: "must be one of: top, bottom",
		}
	}
	return nil
}

func validateKeybindings(kb *KeybindingsConfig) error {
	var errs []error

	// Validate prefix (must be single lowercase letter)
	if kb.Prefix != "" {
		if len(kb.Prefix) != 1 || !isLowerLetter(kb.Prefix[0]) {
			errs = append(errs, &ValidationError{
				Field:   "keybindings.prefix",
				Value:   kb.Prefix,
				Message: "must be a single lowercase letter (a-z)",
			})
		}
	}

	// Validate timeout
	if kb.TimeoutMs < 0 {
		errs = append(errs, &ValidationError{
			Field:   "keybindings.timeout_ms",
			Value:   kb.TimeoutMs,
			Message: "must be non-negative",
		})
	}

	// Validate chord bindings
	for key, action := range kb.Chord {
		if !isValidChordKey(key) {
			errs = append(errs, &ValidationError{
				Field:   fmt.Sprintf("keybindings.chord.%s", key),
				Value:   key,
				Message: "chord key must be a single lowercase letter (a-z)",
			})
		}
		if !ValidActions[action] {
			errs = append(errs, &ValidationError{
				Field:   fmt.Sprintf("keybindings.chord.%s", key),
				Value:   action,
				Message: fmt.Sprintf("unknown action (valid: %s)", validActionsList()),
			})
		}
	}

	// Validate direct bindings
	for keyCombo, action := range kb.Direct {
		if err := validateKeyCombo(keyCombo); err != nil {
			errs = append(errs, &ValidationError{
				Field:   fmt.Sprintf("keybindings.direct.%s", keyCombo),
				Value:   keyCombo,
				Message: err.Error(),
			})
		}
		if !ValidActions[action] {
			errs = append(errs, &ValidationError{
				Field:   fmt.Sprintf("keybindings.direct.%s", keyCombo),
				Value:   action,
				Message: fmt.Sprintf("unknown action (valid: %s)", validActionsList()),
			})
		}
	}

	// Check for conflicts between chord and direct bindings
	if err := detectKeybindingConflicts(kb); err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

func detectKeybindingConflicts(kb *KeybindingsConfig) error {
	var errs []error

	// Check if prefix key conflicts with any chord key
	if kb.Prefix != "" {
		if _, exists := kb.Chord[kb.Prefix]; exists {
			errs = append(errs, &ValidationError{
				Field:   "keybindings.prefix",
				Value:   kb.Prefix,
				Message: fmt.Sprintf("prefix key '%s' conflicts with chord binding", kb.Prefix),
			})
		}
	}

	// Check for duplicate actions in chord bindings (allowed but warn)
	// Check for duplicate actions across chord and direct (allowed)

	// Check if prefix+key combination conflicts with direct bindings
	if kb.Prefix != "" {
		prefixCombo := fmt.Sprintf("ctrl+%s", kb.Prefix)
		if _, exists := kb.Direct[prefixCombo]; exists {
			errs = append(errs, &ValidationError{
				Field:   "keybindings.direct",
				Value:   prefixCombo,
				Message: fmt.Sprintf("direct binding '%s' conflicts with chord prefix", prefixCombo),
			})
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

func isLowerLetter(c byte) bool {
	return c >= 'a' && c <= 'z'
}

func isValidChordKey(key string) bool {
	return len(key) == 1 && isLowerLetter(key[0])
}

func validateKeyCombo(combo string) error {
	parts := strings.Split(strings.ToLower(combo), "+")
	if len(parts) < 1 {
		return fmt.Errorf("empty key combination")
	}

	keyPart := parts[len(parts)-1]
	modifiers := parts[:len(parts)-1]

	// Validate modifiers
	validMods := map[string]bool{
		"ctrl":  true,
		"shift": true,
		"alt":   true,
	}
	for _, mod := range modifiers {
		if !validMods[mod] {
			return fmt.Errorf("unknown modifier '%s' (valid: ctrl, shift, alt)", mod)
		}
	}

	// Validate key
	validSpecialKeys := map[string]bool{
		"left": true, "right": true, "up": true, "down": true,
		"home": true, "end": true, "pageup": true, "pagedown": true,
		"tab": true, "enter": true, "escape": true, "backspace": true,
		"delete": true, "insert": true, "space": true,
	}

	if len(keyPart) == 1 {
		// Single character key
		return nil
	}
	if !validSpecialKeys[keyPart] {
		return fmt.Errorf("unknown key '%s'", keyPart)
	}

	return nil
}

func validActionsList() string {
	actions := make([]string, 0, len(ValidActions))
	for action := range ValidActions {
		actions = append(actions, action)
	}
	return strings.Join(actions, ", ")
}
