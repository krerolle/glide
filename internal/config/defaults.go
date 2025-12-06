package config

import "os"

// Default returns the default configuration.
func Default() *Config {
	return &Config{
		General: GeneralConfig{
			ScrollbackLines: 10000,
			Shell:           defaultShell(),
			SessionDir:      defaultSessionDir(),
			ColorMode:       "auto",
			TermType:        "xterm-256color",
		},
		StatusBar: StatusBarConfig{
			Position:     "bottom",
			UseNerdFonts: true,
			ColorScheme:  "default",
		},
		Session: SessionConfig{
			AutoSave:    true,
			AutoRestore: false,
		},
		Keybindings: KeybindingsConfig{
			Chord: ChordConfig{
				Enabled: true,
				Prefix:  "ctrl+b",
				Timeout: 500,
			},
			Tabs: TabKeybindingsConfig{
				NewTab:    "t",           // Ctrl+G, T
				CloseTab:  "k",           // Ctrl+G, K
				NextTab:   "shift+right", // Direct (no prefix)
				PrevTab:   "shift+left",  // Direct (no prefix)
				MoveLeft:  "h",           // Ctrl+G, H
				MoveRight: "l",           // Ctrl+G, L
				RenameTab: "r",           // Ctrl+G, R
			},
			Global: map[string]string{
				"q": "quit", // Ctrl+G, Q
			},
		},
		Colors: ColorsConfig{
			Selection:         "blue",
			StatusBarBg:       "#282828",
			StatusBarFg:       "#ebdbb2",
			StatusBarActiveBg: "#458588",
			StatusBarActiveFg: "#ffffff",
		},
		Presets: PresetsConfig{
			Active: "default",
		},
	}
}

// defaultShell returns the user's default shell.
func defaultShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	return "/bin/sh"
}

// defaultSessionDir returns the default session directory.
func defaultSessionDir() string {
	if xdgData := os.Getenv("XDG_DATA_HOME"); xdgData != "" {
		return xdgData + "/glide/sessions"
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return ".glide/sessions"
	}

	return home + "/.local/share/glide/sessions"
}
