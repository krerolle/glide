package config

import "os"

// Default returns the default configuration.
func Default() *Config {
	return &Config{
		General: GeneralConfig{
			ScrollbackLines: 10000,
			Shell:           defaultShell(),
			TermType:        "xterm-256color",
		},
		StatusBar: StatusBarConfig{
			Position:     "bottom",
			UseNerdFonts: true,
		},
		Keybindings: DefaultKeybindings(),
	}
}

// DefaultKeybindings returns the default keybinding configuration.
func DefaultKeybindings() KeybindingsConfig {
	return KeybindingsConfig{
		Prefix:    "b", // Ctrl+B
		TimeoutMs: 500,
		Chord: map[string]string{
			"t": "new_tab",
			"x": "close_tab",
			"q": "quit",
			"n": "next_tab",
			"p": "prev_tab",
			"h": "move_tab_left",
			"l": "move_tab_right",
			"u": "scroll_page_up",
			"d": "scroll_page_down",
			"r": "reload_config",
		},
		Direct: map[string]string{
			// Default direct bindings (always active)
			"shift+left":     "prev_tab",
			"shift+right":    "next_tab",
			"shift+pageup":   "scroll_page_up",
			"shift+pagedown": "scroll_page_down",
		},
	}
}

// MergeWithDefaults merges a user config with default values.
// User values take precedence; missing values are filled from defaults.
func MergeWithDefaults(cfg *Config) *Config {
	defaults := Default()

	// General
	if cfg.General.ScrollbackLines == 0 {
		cfg.General.ScrollbackLines = defaults.General.ScrollbackLines
	}
	if cfg.General.Shell == "" {
		cfg.General.Shell = defaults.General.Shell
	}
	if cfg.General.TermType == "" {
		cfg.General.TermType = defaults.General.TermType
	}

	// StatusBar
	if cfg.StatusBar.Position == "" {
		cfg.StatusBar.Position = defaults.StatusBar.Position
	}
	// UseNerdFonts is a bool, use default only if entire StatusBar was not set
	// (handled by yaml unmarshal into defaults)

	// Keybindings
	if cfg.Keybindings.Prefix == "" {
		cfg.Keybindings.Prefix = defaults.Keybindings.Prefix
	}
	if cfg.Keybindings.TimeoutMs == 0 {
		cfg.Keybindings.TimeoutMs = defaults.Keybindings.TimeoutMs
	}

	// Merge chord bindings: start with defaults, overlay user bindings
	mergedChord := make(map[string]string)
	for k, v := range defaults.Keybindings.Chord {
		mergedChord[k] = v
	}
	for k, v := range cfg.Keybindings.Chord {
		mergedChord[k] = v
	}
	cfg.Keybindings.Chord = mergedChord

	// Merge direct bindings: start with defaults, overlay user bindings
	mergedDirect := make(map[string]string)
	for k, v := range defaults.Keybindings.Direct {
		mergedDirect[k] = v
	}
	for k, v := range cfg.Keybindings.Direct {
		mergedDirect[k] = v
	}
	cfg.Keybindings.Direct = mergedDirect

	return cfg
}

// defaultShell returns the user's default shell.
func defaultShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	return "/bin/sh"
}
