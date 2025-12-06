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
	TermType        string `yaml:"term_type"`
}

// StatusBarConfig holds status bar settings.
type StatusBarConfig struct {
	Position     string `yaml:"position"`
	UseNerdFonts bool   `yaml:"use_nerd_fonts"`
}

// KeybindingsConfig holds keybinding configuration.
type KeybindingsConfig struct {
	// Prefix: single letter for Ctrl+X prefix (e.g., "b" for Ctrl+B)
	Prefix string `yaml:"prefix"`
	// TimeoutMs: how long to wait for second key after prefix
	TimeoutMs int `yaml:"timeout_ms"`
	// Chord: prefix + key -> action mappings
	Chord map[string]string `yaml:"chord"`
	// Direct: modifier+key -> action mappings (always active)
	Direct map[string]string `yaml:"direct"`
}

// Config holds all application configuration.
type Config struct {
	General     GeneralConfig     `yaml:"general"`
	StatusBar   StatusBarConfig   `yaml:"status_bar"`
	Keybindings KeybindingsConfig `yaml:"keybindings"`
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

	// Merge with defaults (user values take precedence)
	cfg = MergeWithDefaults(cfg)

	if err := Validate(cfg); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	l.config = cfg
	return cfg, nil
}

// Reload reloads configuration from disk.
// On error, the previous configuration is preserved (transactional).
func (l *Loader) Reload() (*Config, error) {
	oldConfig := l.config

	newConfig, err := l.LoadFrom(l.configPath)
	if err != nil {
		l.config = oldConfig
		return nil, fmt.Errorf("reload failed: %w", err)
	}

	l.config = newConfig
	return newConfig, nil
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
