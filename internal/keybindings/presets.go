package keybindings

// LoadDefaultPreset loads the default keybinding preset.
func LoadDefaultPreset(r *Registry) error {
	normalBindings := map[string]string{
		"ctrl+b %":      "split_horizontal",
		"ctrl+b \"":     "split_vertical",
		"ctrl+b h":      "focus_left",
		"ctrl+b j":      "focus_down",
		"ctrl+b k":      "focus_up",
		"ctrl+b l":      "focus_right",
		"ctrl+b left":   "focus_left",
		"ctrl+b down":   "focus_down",
		"ctrl+b up":     "focus_up",
		"ctrl+b right":  "focus_right",
		"ctrl+b x":      "close_pane",
		"ctrl+b [":      "enter_copy_mode",
		"ctrl+b r":      "enter_resize_mode",
		"ctrl+b ?":      "show_help",
		"ctrl+b s":      "save_session",
		"ctrl+b ctrl+s": "reload_config",
		"ctrl+b H":      "resize_left",
		"ctrl+b J":      "resize_down",
		"ctrl+b K":      "resize_up",
		"ctrl+b L":      "resize_right",
	}

	copyBindings := map[string]string{
		"escape":   "exit_copy_mode",
		"q":        "exit_copy_mode",
		"v":        "begin_selection",
		"V":        "begin_line_selection",
		"ctrl+v":   "begin_rect_selection",
		"y":        "copy_selection",
		"enter":    "copy_selection",
		"k":        "scroll_up",
		"j":        "scroll_down",
		"h":        "scroll_left",
		"l":        "scroll_right",
		"ctrl+u":   "scroll_half_up",
		"ctrl+d":   "scroll_half_down",
		"ctrl+b":   "scroll_page_up",
		"ctrl+f":   "scroll_page_down",
		"g":        "scroll_top",
		"G":        "scroll_bottom",
		"pageup":   "scroll_page_up",
		"pagedown": "scroll_page_down",
	}

	resizeBindings := map[string]string{
		"escape": "exit_resize_mode",
		"enter":  "exit_resize_mode",
		"q":      "exit_resize_mode",
		"h":      "resize_left",
		"j":      "resize_down",
		"k":      "resize_up",
		"l":      "resize_right",
		"H":      "resize_left_big",
		"J":      "resize_down_big",
		"K":      "resize_up_big",
		"L":      "resize_right_big",
		"left":   "resize_left",
		"down":   "resize_down",
		"up":     "resize_up",
		"right":  "resize_right",
	}

	for keyStr, action := range normalBindings {
		if err := r.RegisterFromString(keyStr, ModeNormal, action, ""); err != nil {
			return err
		}
	}

	for keyStr, action := range copyBindings {
		if err := r.RegisterFromString(keyStr, ModeCopy, action, ""); err != nil {
			return err
		}
	}

	for keyStr, action := range resizeBindings {
		if err := r.RegisterFromString(keyStr, ModeResize, action, ""); err != nil {
			return err
		}
	}

	return nil
}

// LoadTmuxPreset loads keybindings that match tmux defaults.
func LoadTmuxPreset(r *Registry) error {
	normalBindings := map[string]string{
		"ctrl+b %":          "split_horizontal",
		"ctrl+b \"":         "split_vertical",
		"ctrl+b o":          "focus_next",
		"ctrl+b ;":          "focus_last",
		"ctrl+b up":         "focus_up",
		"ctrl+b down":       "focus_down",
		"ctrl+b left":       "focus_left",
		"ctrl+b right":      "focus_right",
		"ctrl+b x":          "close_pane",
		"ctrl+b z":          "zoom_pane",
		"ctrl+b [":          "enter_copy_mode",
		"ctrl+b ]":          "paste",
		"ctrl+b ?":          "show_help",
		"ctrl+b d":          "detach",
		"ctrl+b $":          "rename_session",
		"ctrl+b ,":          "rename_pane",
		"ctrl+b ctrl+up":    "resize_up",
		"ctrl+b ctrl+down":  "resize_down",
		"ctrl+b ctrl+left":  "resize_left",
		"ctrl+b ctrl+right": "resize_right",
	}

	copyBindings := map[string]string{
		"q":      "exit_copy_mode",
		"escape": "exit_copy_mode",
		"space":  "begin_selection",
		"enter":  "copy_selection",
		"v":      "begin_selection",
		"V":      "begin_line_selection",
		"ctrl+v": "begin_rect_selection",
		"y":      "copy_selection",
		"k":      "scroll_up",
		"j":      "scroll_down",
		"h":      "scroll_left",
		"l":      "scroll_right",
		"ctrl+u": "scroll_half_up",
		"ctrl+d": "scroll_half_down",
		"ctrl+b": "scroll_page_up",
		"ctrl+f": "scroll_page_down",
		"g":      "scroll_top",
		"G":      "scroll_bottom",
		"w":      "next_word",
		"b":      "prev_word",
		"/":      "search_forward",
		"?":      "search_backward",
		"n":      "search_next",
		"N":      "search_prev",
	}

	for keyStr, action := range normalBindings {
		if err := r.RegisterFromString(keyStr, ModeNormal, action, ""); err != nil {
			return err
		}
	}

	for keyStr, action := range copyBindings {
		if err := r.RegisterFromString(keyStr, ModeCopy, action, ""); err != nil {
			return err
		}
	}

	return nil
}

// GetPresetNames returns the names of available presets.
func GetPresetNames() []string {
	return []string{"default", "tmux"}
}
