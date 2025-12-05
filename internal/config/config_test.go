//go:build tests

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	assert.Equal(t, 10000, cfg.General.ScrollbackLines)
	assert.NotEmpty(t, cfg.General.Shell)
	assert.Equal(t, "auto", cfg.General.ColorMode)
	assert.Equal(t, "default", cfg.Presets.Active)
}

func TestValidate_ValidConfig(t *testing.T) {
	cfg := Default()
	err := Validate(cfg)
	assert.NoError(t, err)
}

func TestValidate_InvalidScrollbackLines(t *testing.T) {
	cfg := Default()
	cfg.General.ScrollbackLines = 50

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "scrollback_lines")
}

func TestValidate_InvalidColorMode(t *testing.T) {
	cfg := Default()
	cfg.General.ColorMode = "invalid"

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "color_mode")
}

func TestValidate_InvalidColor(t *testing.T) {
	cfg := Default()
	cfg.Colors.Selection = "invalid_color"

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "selection")
}

func TestValidate_ValidHexColor(t *testing.T) {
	cfg := Default()
	cfg.Colors.Selection = "#00FF00"

	err := Validate(cfg)
	assert.NoError(t, err)
}

func TestValidate_InvalidPreset(t *testing.T) {
	cfg := Default()
	cfg.Presets.Active = "unknown"

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "presets.active")
}

func TestLoader_LoadFrom_NonExistent(t *testing.T) {
	loader := NewLoaderWithPath("/nonexistent/path/config.yaml")
	cfg, err := loader.Load()

	require.NoError(t, err)
	assert.Equal(t, Default().General.ScrollbackLines, cfg.General.ScrollbackLines)
}

func TestLoader_LoadFrom_ValidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	yamlContent := `
general:
  scrollback_lines: 20000
  color_mode: "256"
colors:
  selection: "blue"
presets:
  active: "default"
`
	err := os.WriteFile(configPath, []byte(yamlContent), 0644)
	require.NoError(t, err)

	loader := NewLoaderWithPath(configPath)
	cfg, err := loader.Load()

	require.NoError(t, err)
	assert.Equal(t, 20000, cfg.General.ScrollbackLines)
	assert.Equal(t, "256", cfg.General.ColorMode)
	assert.Equal(t, "blue", cfg.Colors.Selection)
}

func TestLoader_LoadFrom_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	err := os.WriteFile(configPath, []byte("invalid: yaml: content:"), 0644)
	require.NoError(t, err)

	loader := NewLoaderWithPath(configPath)
	_, err = loader.Load()

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parse")
}

func TestLoader_LoadFrom_InvalidConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	yamlContent := `
general:
  scrollback_lines: 10
`
	err := os.WriteFile(configPath, []byte(yamlContent), 0644)
	require.NoError(t, err)

	loader := NewLoaderWithPath(configPath)
	_, err = loader.Load()

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid")
}

func TestIsHexColor(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"#000000", true},
		{"#FFFFFF", true},
		{"#00ff00", true},
		{"#123ABC", true},
		{"000000", false},
		{"#00000", false},
		{"#0000000", false},
		{"#GGGGGG", false},
		{"", false},
		{"red", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, isHexColor(tt.input))
		})
	}
}

func TestLoader_GetConfigPath(t *testing.T) {
	loader := NewLoaderWithPath("/custom/path/config.yaml")
	assert.Equal(t, "/custom/path/config.yaml", loader.GetConfigPath())
}

func TestLoader_Current(t *testing.T) {
	loader := NewLoader()

	cfg := loader.Current()
	assert.NotNil(t, cfg)
	assert.Equal(t, Default().General.ScrollbackLines, cfg.General.ScrollbackLines)
}
