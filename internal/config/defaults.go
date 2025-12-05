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
			Tabs: TabKeybindingsConfig{
				NewTab:    "ctrl+t",
				CloseTab:  "ctrl+w",
				NextTab:   "shift+right",
				PrevTab:   "shift+left",
				MoveLeft:  "ctrl+shift+left",
				MoveRight: "ctrl+shift+right",
				RenameTab: "ctrl+r",
			},
			Global: map[string]string{
				"ctrl+shift+pageup":   "scroll_page_up",
				"ctrl+shift+pagedown": "scroll_page_down",
				"ctrl+shift+home":     "scroll_top",
				"ctrl+shift+end":      "scroll_bottom",
				"ctrl+shift+?":        "show_help",
				"ctrl+shift+s":        "save_session",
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
