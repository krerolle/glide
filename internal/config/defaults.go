package config

import "os"

// Default returns the default configuration.
func Default() *Config {
	return &Config{
		General: GeneralConfig{
			ScrollbackLines: 10000,
			ScrollOffMargin: 5,
			ScrollHeight:    10,
			ConfirmOnExit:   true,
			Shell:           defaultShell(),
			SessionDir:      defaultSessionDir(),
			ColorMode:       "auto",
		},
		Keybindings: KeybindingsConfig{
			Normal: map[string]string{
				"ctrl+b %":      "split_horizontal",
				"ctrl+b \"":     "split_vertical",
				"ctrl+b h":      "focus_left",
				"ctrl+b j":      "focus_down",
				"ctrl+b k":      "focus_up",
				"ctrl+b l":      "focus_right",
				"ctrl+b x":      "close_pane",
				"ctrl+b [":      "enter_copy_mode",
				"ctrl+b r":      "enter_resize_mode",
				"ctrl+b ?":      "show_help",
				"ctrl+b s":      "save_session",
				"ctrl+b ctrl+s": "reload_config",
			},
			Copy: map[string]string{
				"escape": "exit_copy_mode",
				"q":      "exit_copy_mode",
				"v":      "begin_selection",
				"V":      "begin_line_selection",
				"ctrl+v": "begin_rect_selection",
				"y":      "copy_selection",
				"enter":  "copy_selection",
				"k":      "scroll_up",
				"j":      "scroll_down",
				"ctrl+u": "scroll_half_up",
				"ctrl+d": "scroll_half_down",
				"g":      "scroll_top",
				"G":      "scroll_bottom",
			},
			Resize: map[string]string{
				"escape": "exit_resize_mode",
				"enter":  "exit_resize_mode",
				"h":      "resize_left",
				"j":      "resize_down",
				"k":      "resize_up",
				"l":      "resize_right",
				"H":      "resize_left_big",
				"J":      "resize_down_big",
				"K":      "resize_up_big",
				"L":      "resize_right_big",
			},
		},
		Colors: ColorsConfig{
			FocusedBorder:   "green",
			UnfocusedBorder: "white",
			Selection:       "blue",
			StatusBarBg:     "black",
			StatusBarFg:     "white",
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
