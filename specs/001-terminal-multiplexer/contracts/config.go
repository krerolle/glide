package contracts

// Config Interfaces
// =================

// GeneralConfig holds general application settings.
type GeneralConfig struct {
	ScrollbackLines int    `yaml:"scrollback_lines"`
	ScrollOffMargin int    `yaml:"scroll_off_margin"`
	ScrollHeight    int    `yaml:"scroll_height"`
	ConfirmOnExit   bool   `yaml:"confirm_on_exit"`
	Shell           string `yaml:"shell"`
	SessionDir      string `yaml:"session_dir"`
	ColorMode       string `yaml:"color_mode"`
}

// KeybindingsConfig holds keybinding mappings per mode.
type KeybindingsConfig struct {
	Normal map[string]string `yaml:"normal"`
	Copy   map[string]string `yaml:"copy"`
	Resize map[string]string `yaml:"resize"`
}

// ColorsConfig holds color scheme settings.
type ColorsConfig struct {
	FocusedBorder   string `yaml:"focused_border"`
	UnfocusedBorder string `yaml:"unfocused_border"`
	Selection       string `yaml:"selection"`
	StatusBarBg     string `yaml:"status_bar_bg"`
	StatusBarFg     string `yaml:"status_bar_fg"`
}

// PresetsConfig holds preset configuration.
type PresetsConfig struct {
	Active string `yaml:"active"`
}

// Config holds all application configuration.
type Config struct {
	General     GeneralConfig     `yaml:"general"`
	Keybindings KeybindingsConfig `yaml:"keybindings"`
	Colors      ColorsConfig      `yaml:"colors"`
	Presets     PresetsConfig     `yaml:"presets"`
}

// ConfigLoader handles configuration loading and validation.
type ConfigLoader interface {
	// Load reads configuration from the default path.
	Load() (*Config, error)

	// LoadFrom reads configuration from a specific path.
	LoadFrom(path string) (*Config, error)

	// Reload reloads configuration from disk.
	Reload() (*Config, error)

	// Validate checks configuration validity.
	Validate(config *Config) error

	// GetDefault returns the default configuration.
	GetDefault() *Config

	// GetConfigPath returns the configuration file path.
	GetConfigPath() string
}

// ConfigWatcher monitors configuration file changes.
type ConfigWatcher interface {
	// Watch starts watching for configuration changes.
	Watch(callback func(*Config, error)) error

	// Stop stops watching.
	Stop()
}
