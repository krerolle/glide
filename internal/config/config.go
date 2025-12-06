package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// GeneralConfig holds general application settings.
type GeneralConfig struct {
	ScrollbackLines int    `yaml:"scrollback_lines"`
	Shell           string `yaml:"shell"`
	SessionDir      string `yaml:"session_dir"`
	ColorMode       string `yaml:"color_mode"`
	TermType        string `yaml:"term_type"`
}

// StatusBarConfig holds status bar settings.
type StatusBarConfig struct {
	Position     string `yaml:"position"`
	UseNerdFonts bool   `yaml:"use_nerd_fonts"`
	ColorScheme  string `yaml:"color_scheme"`
}

// SessionConfig holds session persistence settings.
type SessionConfig struct {
	AutoSave    bool `yaml:"auto_save"`
	AutoRestore bool `yaml:"auto_restore"`
}

// TabKeybindingsConfig holds tab-specific keybindings.
type TabKeybindingsConfig struct {
	NewTab    string `yaml:"new_tab"`
	CloseTab  string `yaml:"close_tab"`
	NextTab   string `yaml:"next_tab"`
	PrevTab   string `yaml:"prev_tab"`
	MoveLeft  string `yaml:"move_left"`
	MoveRight string `yaml:"move_right"`
	RenameTab string `yaml:"rename_tab"`
}

// ChordConfig holds chord-based keybinding settings.
type ChordConfig struct {
	Enabled bool   `yaml:"enabled"`
	Prefix  string `yaml:"prefix"`
	Timeout int    `yaml:"timeout_ms"`
}

// KeybindingsConfig holds keybinding mappings.
type KeybindingsConfig struct {
	Chord  ChordConfig          `yaml:"chord"`
	Tabs   TabKeybindingsConfig `yaml:"tabs"`
	Global map[string]string    `yaml:"global"`
}

// ColorsConfig holds color scheme settings.
type ColorsConfig struct {
	Selection         string `yaml:"selection"`
	StatusBarBg       string `yaml:"status_bar_bg"`
	StatusBarFg       string `yaml:"status_bar_fg"`
	StatusBarActiveBg string `yaml:"status_bar_active_bg"`
	StatusBarActiveFg string `yaml:"status_bar_active_fg"`
}

// PresetsConfig holds preset configuration.
type PresetsConfig struct {
	Active string `yaml:"active"`
}

// Config holds all application configuration.
type Config struct {
	General     GeneralConfig     `yaml:"general"`
	StatusBar   StatusBarConfig   `yaml:"status_bar"`
	Session     SessionConfig     `yaml:"session"`
	Keybindings KeybindingsConfig `yaml:"keybindings"`
	Colors      ColorsConfig      `yaml:"colors"`
	Presets     PresetsConfig     `yaml:"presets"`
}

// Loader handles configuration loading and management.
type Loader struct {
	configPath string
	config     *Config
}

// NewLoader creates a new configuration loader.
func NewLoader() *Loader {
	return &Loader{
		configPath: defaultConfigPath(),
	}
}

// NewLoaderWithPath creates a loader with a specific config path.
func NewLoaderWithPath(path string) *Loader {
	return &Loader{
		configPath: path,
	}
}

// Load reads configuration from the default path.
// If the file doesn't exist, returns default configuration.
func (l *Loader) Load() (*Config, error) {
	return l.LoadFrom(l.configPath)
}

// LoadFrom reads configuration from a specific path.
func (l *Loader) LoadFrom(path string) (*Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			l.config = cfg
			return cfg, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := Validate(cfg); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	l.config = cfg
	return cfg, nil
}

// Reload reloads configuration from disk.
func (l *Loader) Reload() (*Config, error) {
	return l.LoadFrom(l.configPath)
}

// GetDefault returns the default configuration.
func (l *Loader) GetDefault() *Config {
	return Default()
}

// GetConfigPath returns the configuration file path.
func (l *Loader) GetConfigPath() string {
	return l.configPath
}

// Current returns the currently loaded configuration.
func (l *Loader) Current() *Config {
	if l.config == nil {
		return Default()
	}
	return l.config
}

// defaultConfigPath returns the default config file location.
func defaultConfigPath() string {
	if xdgConfig := os.Getenv("XDG_CONFIG_HOME"); xdgConfig != "" {
		return filepath.Join(xdgConfig, "glide", "config.yaml")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "config.yaml"
	}

	return filepath.Join(home, ".config", "glide", "config.yaml")
}
