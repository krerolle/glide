package keybindings

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

// Parser parses key strings from configuration.
type Parser struct{}

// NewParser creates a new key parser.
func NewParser() *Parser {
	return &Parser{}
}

// Parse converts a key string to a Key struct.
// Supports formats like:
//   - "a", "A", "1", "/"
//   - "ctrl+a", "ctrl+A"
//   - "alt+a", "shift+a"
//   - "ctrl+alt+a"
//   - "escape", "enter", "tab"
//   - "f1", "f12"
//   - "pageup", "pagedown"
//   - "ctrl+b %" (sequence - only last key is returned)
func (p *Parser) Parse(keyStr string) (Key, error) {
	keyStr = strings.TrimSpace(keyStr)
	if keyStr == "" {
		return Key{}, fmt.Errorf("empty key string")
	}

	if strings.Contains(keyStr, " ") {
		parts := strings.Split(keyStr, " ")
		keyStr = parts[len(parts)-1]
	}

	parts := strings.Split(strings.ToLower(keyStr), "+")

	var modifiers tcell.ModMask
	var keyPart string

	for i, part := range parts {
		switch part {
		case "ctrl", "control":
			modifiers |= tcell.ModCtrl
		case "alt", "meta", "option":
			modifiers |= tcell.ModAlt
		case "shift":
			modifiers |= tcell.ModShift
		default:
			if i == len(parts)-1 {
				keyPart = parts[i]
				if len(keyStr) > 0 && !strings.Contains(keyStr, "+") {
					keyPart = keyStr
				}
			}
		}
	}

	if keyPart == "" {
		keyPart = parts[len(parts)-1]
	}

	specialKey, isSpecial := parseSpecialKey(keyPart)
	if isSpecial {
		return Key{
			Key:       specialKey,
			Modifiers: modifiers,
		}, nil
	}

	if len(keyPart) == 1 {
		r := rune(keyPart[0])

		origParts := strings.Split(keyStr, "+")
		if len(origParts) > 0 {
			lastPart := origParts[len(origParts)-1]
			if len(lastPart) == 1 {
				r = rune(lastPart[0])
			}
		}

		if unicode.IsUpper(r) && modifiers&tcell.ModShift == 0 {
			modifiers |= tcell.ModShift
		}

		return Key{
			Rune:      unicode.ToLower(r),
			Key:       tcell.KeyRune,
			Modifiers: modifiers,
		}, nil
	}

	return Key{}, fmt.Errorf("unknown key: %s", keyPart)
}

// Format converts a Key to a human-readable string.
func (p *Parser) Format(key Key) string {
	return key.String()
}

// parseSpecialKey returns the tcell key for a special key name.
func parseSpecialKey(name string) (tcell.Key, bool) {
	name = strings.ToLower(name)

	specialKeys := map[string]tcell.Key{
		"escape":    tcell.KeyEscape,
		"esc":       tcell.KeyEscape,
		"enter":     tcell.KeyEnter,
		"return":    tcell.KeyEnter,
		"tab":       tcell.KeyTab,
		"backspace": tcell.KeyBackspace2,
		"delete":    tcell.KeyDelete,
		"del":       tcell.KeyDelete,
		"insert":    tcell.KeyInsert,
		"ins":       tcell.KeyInsert,
		"up":        tcell.KeyUp,
		"down":      tcell.KeyDown,
		"left":      tcell.KeyLeft,
		"right":     tcell.KeyRight,
		"home":      tcell.KeyHome,
		"end":       tcell.KeyEnd,
		"pageup":    tcell.KeyPgUp,
		"pgup":      tcell.KeyPgUp,
		"pagedown":  tcell.KeyPgDn,
		"pgdn":      tcell.KeyPgDn,
		"space":     tcell.KeyRune,
		"f1":        tcell.KeyF1,
		"f2":        tcell.KeyF2,
		"f3":        tcell.KeyF3,
		"f4":        tcell.KeyF4,
		"f5":        tcell.KeyF5,
		"f6":        tcell.KeyF6,
		"f7":        tcell.KeyF7,
		"f8":        tcell.KeyF8,
		"f9":        tcell.KeyF9,
		"f10":       tcell.KeyF10,
		"f11":       tcell.KeyF11,
		"f12":       tcell.KeyF12,
	}

	if key, ok := specialKeys[name]; ok {
		return key, true
	}

	return 0, false
}

// ParseSequence parses a key sequence like "ctrl+b %" and returns all keys.
func (p *Parser) ParseSequence(keyStr string) ([]Key, error) {
	parts := strings.Split(keyStr, " ")
	keys := make([]Key, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		key, err := p.parseSingleKey(part)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}

	if len(keys) == 0 {
		return nil, fmt.Errorf("empty key sequence")
	}

	return keys, nil
}

// parseSingleKey parses a single key (no spaces).
func (p *Parser) parseSingleKey(keyStr string) (Key, error) {
	parts := strings.Split(strings.ToLower(keyStr), "+")

	var modifiers tcell.ModMask
	var keyPart string

	for i, part := range parts {
		switch part {
		case "ctrl", "control":
			modifiers |= tcell.ModCtrl
		case "alt", "meta", "option":
			modifiers |= tcell.ModAlt
		case "shift":
			modifiers |= tcell.ModShift
		default:
			if i == len(parts)-1 {
				keyPart = part
			}
		}
	}

	if keyPart == "" && len(parts) > 0 {
		keyPart = parts[len(parts)-1]
	}

	specialKey, isSpecial := parseSpecialKey(keyPart)
	if isSpecial {
		if keyPart == "space" {
			return Key{
				Rune:      ' ',
				Key:       tcell.KeyRune,
				Modifiers: modifiers,
			}, nil
		}
		return Key{
			Key:       specialKey,
			Modifiers: modifiers,
		}, nil
	}

	if len(keyPart) == 1 {
		r := rune(keyPart[0])

		origParts := strings.Split(keyStr, "+")
		if len(origParts) > 0 {
			lastPart := origParts[len(origParts)-1]
			if len(lastPart) == 1 {
				r = rune(lastPart[0])
			}
		}

		return Key{
			Rune:      r,
			Key:       tcell.KeyRune,
			Modifiers: modifiers,
		}, nil
	}

	return Key{}, fmt.Errorf("unknown key: %s", keyPart)
}
