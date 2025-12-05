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

// Validate checks configuration validity.
func Validate(cfg *Config) error {
	var errs []error

	if err := validateGeneral(&cfg.General); err != nil {
		errs = append(errs, err)
	}

	if err := validateStatusBar(&cfg.StatusBar); err != nil {
		errs = append(errs, err)
	}

	if err := validateColors(&cfg.Colors); err != nil {
		errs = append(errs, err)
	}

	if err := validatePresets(&cfg.Presets); err != nil {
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

	validColorModes := map[string]bool{
		"auto": true,
		"true": true,
		"256":  true,
		"16":   true,
		"none": true,
	}
	if !validColorModes[g.ColorMode] {
		errs = append(errs, &ValidationError{
			Field:   "general.color_mode",
			Value:   g.ColorMode,
			Message: "must be one of: auto, true, 256, 16, none",
		})
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

func validateStatusBar(sb *StatusBarConfig) error {
	var errs []error

	validPositions := map[string]bool{
		"top":    true,
		"bottom": true,
	}
	if !validPositions[sb.Position] {
		errs = append(errs, &ValidationError{
			Field:   "status_bar.position",
			Value:   sb.Position,
			Message: "must be one of: top, bottom",
		})
	}

	validColorSchemes := map[string]bool{
		"default":    true,
		"gruvbox":    true,
		"tokyonight": true,
	}
	if sb.ColorScheme != "" && !validColorSchemes[sb.ColorScheme] {
		errs = append(errs, &ValidationError{
			Field:   "status_bar.color_scheme",
			Value:   sb.ColorScheme,
			Message: "must be one of: default, gruvbox, tokyonight",
		})
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

func validateColors(c *ColorsConfig) error {
	var errs []error

	validColors := map[string]bool{
		"black":   true,
		"red":     true,
		"green":   true,
		"yellow":  true,
		"blue":    true,
		"magenta": true,
		"cyan":    true,
		"white":   true,
		"default": true,
	}

	colorFields := map[string]string{
		"colors.selection":            c.Selection,
		"colors.status_bar_bg":        c.StatusBarBg,
		"colors.status_bar_fg":        c.StatusBarFg,
		"colors.status_bar_active_bg": c.StatusBarActiveBg,
		"colors.status_bar_active_fg": c.StatusBarActiveFg,
	}

	for field, value := range colorFields {
		if value == "" {
			continue
		}

		lowerValue := strings.ToLower(value)
		if !validColors[lowerValue] && !isHexColor(value) {
			errs = append(errs, &ValidationError{
				Field:   field,
				Value:   value,
				Message: "must be a valid color name or hex code (#RRGGBB)",
			})
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

func validatePresets(p *PresetsConfig) error {
	validPresets := map[string]bool{
		"default": true,
	}

	if !validPresets[p.Active] {
		return &ValidationError{
			Field:   "presets.active",
			Value:   p.Active,
			Message: "must be: default",
		}
	}

	return nil
}

// isHexColor checks if a string is a valid hex color.
func isHexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}

	for i := 1; i < 7; i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}

	return true
}
