package keybindings

// LoadDefaultPreset loads the default keybinding preset for tab-based architecture.
// All bindings are global (transparent terminal mode).
func LoadDefaultPreset(r *Registry) error {
	bindings := map[string]string{
		// Tab management
		"ctrl+t":           "new_tab",
		"ctrl+w":           "close_tab",
		"shift+right":      "next_tab",
		"shift+left":       "prev_tab",
		"ctrl+shift+left":  "move_tab_left",
		"ctrl+shift+right": "move_tab_right",
		"ctrl+shift+r":     "rename_tab",

		// Scrolling
		"shift+pageup":   "scroll_page_up",
		"shift+pagedown": "scroll_page_down",
		"shift+home":     "scroll_top",
		"shift+end":      "scroll_bottom",

		// Session
		"ctrl+shift+s": "save_session",

		// Help
		"ctrl+shift+?": "show_help",
	}

	for keyStr, action := range bindings {
		if err := r.RegisterFromString(keyStr, ModeGlobal, action, ""); err != nil {
			return err
		}
	}

	return nil
}

// LoadTmuxPreset loads keybindings that mimic tmux behavior.
// Uses Ctrl+B prefix like tmux.
func LoadTmuxPreset(r *Registry) error {
	bindings := map[string]string{
		// Tab management (tmux window style)
		"ctrl+b c": "new_tab",    // Create window
		"ctrl+b &": "close_tab",  // Kill window
		"ctrl+b n": "next_tab",   // Next window
		"ctrl+b p": "prev_tab",   // Previous window
		"ctrl+b ,": "rename_tab", // Rename window

		// Scrolling
		"ctrl+b [":       "scroll_mode", // Copy mode (for scrolling)
		"shift+pageup":   "scroll_page_up",
		"shift+pagedown": "scroll_page_down",

		// Session
		"ctrl+b s": "save_session", // Save session

		// Help
		"ctrl+b ?": "show_help",
	}

	for keyStr, action := range bindings {
		if err := r.RegisterFromString(keyStr, ModeGlobal, action, ""); err != nil {
			return err
		}
	}

	return nil
}

// GetPresetNames returns the names of available presets.
func GetPresetNames() []string {
	return []string{"default", "tmux"}
}
