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
	assert.Equal(t, "xterm-256color", cfg.General.TermType)
	assert.Equal(t, "b", cfg.Keybindings.Prefix)
	// Default direct bindings
	assert.Equal(t, "prev_tab", cfg.Keybindings.Direct["shift+left"])
	assert.Equal(t, "next_tab", cfg.Keybindings.Direct["shift+right"])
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

func TestValidate_InvalidPrefix(t *testing.T) {
	cfg := Default()
	cfg.Keybindings.Prefix = "ab" // More than one character

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "prefix")
}

func TestValidate_InvalidChordKey(t *testing.T) {
	cfg := Default()
	cfg.Keybindings.Chord["AB"] = "new_tab" // Invalid: more than one char

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "chord")
}

func TestValidate_UnknownAction(t *testing.T) {
	cfg := Default()
	cfg.Keybindings.Chord["z"] = "unknown_action"

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown action")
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
keybindings:
  prefix: g
  chord:
    t: new_tab
  direct:
    ctrl+t: new_tab
`
	err := os.WriteFile(configPath, []byte(yamlContent), 0644)
	require.NoError(t, err)

	loader := NewLoaderWithPath(configPath)
	cfg, err := loader.Load()

	require.NoError(t, err)
	assert.Equal(t, 20000, cfg.General.ScrollbackLines)
	assert.Equal(t, "g", cfg.Keybindings.Prefix)
	assert.Equal(t, "new_tab", cfg.Keybindings.Chord["t"])
	// User direct binding overrides nothing, but is present
	assert.Equal(t, "new_tab", cfg.Keybindings.Direct["ctrl+t"])
	// Default direct bindings are merged
	assert.Equal(t, "prev_tab", cfg.Keybindings.Direct["shift+left"])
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

func TestMergeWithDefaults(t *testing.T) {
	cfg := &Config{
		Keybindings: KeybindingsConfig{
			Prefix: "g", // Override only prefix
			Chord: map[string]string{
				"z": "quit", // Add new binding
			},
			Direct: map[string]string{
				"ctrl+t": "new_tab", // Add custom direct binding
			},
		},
	}

	merged := MergeWithDefaults(cfg)

	// User override
	assert.Equal(t, "g", merged.Keybindings.Prefix)
	// New user binding
	assert.Equal(t, "quit", merged.Keybindings.Chord["z"])
	// Default preserved
	assert.Equal(t, "new_tab", merged.Keybindings.Chord["t"])
	// Default values filled in
	assert.Equal(t, 10000, merged.General.ScrollbackLines)
	// Default direct bindings merged
	assert.Equal(t, "prev_tab", merged.Keybindings.Direct["shift+left"])
	// User direct binding preserved
	assert.Equal(t, "new_tab", merged.Keybindings.Direct["ctrl+t"])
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

func TestValidate_ScrollbackLinesTooSmall(t *testing.T) {
	cfg := Default()
	cfg.General.ScrollbackLines = 50

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "scrollback_lines")
	assert.Contains(t, err.Error(), "at least 100")
}

func TestValidate_ScrollbackLinesTooLarge(t *testing.T) {
	cfg := Default()
	cfg.General.ScrollbackLines = 2000000

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "scrollback_lines")
	assert.Contains(t, err.Error(), "at most 1000000")
}

func TestValidate_PrefixMultipleCharacters(t *testing.T) {
	cfg := Default()
	cfg.Keybindings.Prefix = "ab"

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "prefix")
	assert.Contains(t, err.Error(), "single lowercase letter")
}

func TestValidate_PrefixUppercase(t *testing.T) {
	cfg := Default()
	cfg.Keybindings.Prefix = "B"

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "prefix")
}

func TestValidate_InvalidStatusBarPosition(t *testing.T) {
	cfg := Default()
	cfg.StatusBar.Position = "left"

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "position")
}

func TestValidate_ConflictPrefixWithChord(t *testing.T) {
	cfg := Default()
	cfg.Keybindings.Prefix = "t"
	cfg.Keybindings.Chord["t"] = "new_tab"

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "conflicts with chord")
}

func TestValidate_ConflictPrefixWithDirect(t *testing.T) {
	cfg := Default()
	cfg.Keybindings.Prefix = "b"
	cfg.Keybindings.Direct["ctrl+b"] = "new_tab"

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "conflicts with chord prefix")
}

func TestLoader_Reload_PreservesOldConfigOnError(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	validYAML := `
general:
  scrollback_lines: 20000
keybindings:
  prefix: g
`
	err := os.WriteFile(configPath, []byte(validYAML), 0644)
	require.NoError(t, err)

	loader := NewLoaderWithPath(configPath)
	cfg, err := loader.Load()
	require.NoError(t, err)
	assert.Equal(t, "g", cfg.Keybindings.Prefix)

	invalidYAML := `
general:
  scrollback_lines: 10
`
	err = os.WriteFile(configPath, []byte(invalidYAML), 0644)
	require.NoError(t, err)

	_, err = loader.Reload()
	assert.Error(t, err)

	current := loader.Current()
	assert.Equal(t, "g", current.Keybindings.Prefix)
	assert.Equal(t, 20000, current.General.ScrollbackLines)
}

func TestDefault_HasValidScrollbackRange(t *testing.T) {
	cfg := Default()
	assert.GreaterOrEqual(t, cfg.General.ScrollbackLines, 1000)
	assert.LessOrEqual(t, cfg.General.ScrollbackLines, 1000000)
}

func TestDefault_HasValidPrefix(t *testing.T) {
	cfg := Default()
	assert.Len(t, cfg.Keybindings.Prefix, 1)
	assert.GreaterOrEqual(t, cfg.Keybindings.Prefix[0], byte('a'))
	assert.LessOrEqual(t, cfg.Keybindings.Prefix[0], byte('z'))
}

func TestValidate_NegativeTimeout(t *testing.T) {
	cfg := Default()
	cfg.Keybindings.TimeoutMs = -100

	err := Validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timeout_ms")
	assert.Contains(t, err.Error(), "non-negative")
}
