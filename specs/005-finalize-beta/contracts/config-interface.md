# Config Interface Contract

**Phase 1 Output** | **Date**: 2025-12-06

## Overview

This document defines the public interface contract for the Configuration component. These methods are called by the GUI layer for loading and reloading configuration.

---

## Config Public Interface

### Package

`internal/config`

### Type: Config

Application configuration loaded from YAML file with defaults.

---

## Core Operations

### Load

**Signature**:
```go
func Load(path string) (*Config, error)
```

**Purpose**: Load configuration from file, or return defaults if file not found.

**Parameters**:
- `path` (string): Absolute path to config.yaml (empty string = use defaults only)

**Preconditions**:
- If `path` non-empty, must be valid file path (may not exist)

**Postconditions**:
- Returns valid Config with all fields populated
- If file not found: returns default config (no error)
- If file malformed: returns error, no Config

**Return Value**:
- `*Config`: Populated configuration (never nil on success)
- `error`: Validation or parsing error (nil on success)

**Side Effects**:
- Reads file from disk
- Logs warning if file not found (non-error case)

**Error Handling**:
- **File not found**: Return defaults, no error (log warning)
- **YAML parse error**: Return nil + descriptive error (line number, unexpected keys)
- **Validation failure**: Return nil + validation error (invalid prefix, conflicting bindings)

---

### Validate

**Signature**:
```go
func (c *Config) Validate() error
```

**Purpose**: Validate configuration fields and relationships.

**Parameters**: None (receiver method)

**Preconditions**:
- Config struct populated (may have invalid values)

**Postconditions**:
- Returns nil if all validation rules pass
- Returns error with specific violation if invalid

**Return Value**:
- `error`: Validation error (nil if valid)

**Side Effects**: None (read-only)

**Error Handling**:
- **Invalid prefix**: Error message includes received value and valid format
- **Unknown action**: Error message lists invalid action name
- **Conflicting bindings**: Error message shows conflicting key and actions
- **Out-of-range scrollback**: Error message shows value and valid range

**Validation Rules**:
1. `Prefix` must be valid tcell key string (e.g., "Ctrl+B", "Alt+Space")
2. All `Keybindings` actions must exist in action registry
3. No two keybindings with same `Key` value (except different modes)
4. `ScrollbackLines` ∈ [1000, 1,000,000]
5. `ScrollOff` ≥ 0

---

### DefaultConfig

**Signature**:
```go
func DefaultConfig() *Config
```

**Purpose**: Return configuration with built-in defaults.

**Parameters**: None

**Preconditions**: None

**Postconditions**:
- Returns Config with defaults matching documented behavior
- Returned Config always passes Validate()

**Return Value**:
- `*Config`: Default configuration (never nil)

**Side Effects**: None

**Error Handling**: None (always succeeds)

**Default Values**:
- `Prefix`: "Ctrl+B"
- `ScrollbackLines`: 100,000
- `ScrollOff`: 3
- `Keybindings`: Standard bindings (split, close, move, resize, etc.)

---

### Apply

**Signature**:
```go
func (c *Config) Apply(registry *keybindings.Registry, terminal *terminal.Terminal) error
```

**Purpose**: Apply configuration to runtime components.

**Parameters**:
- `registry` (*keybindings.Registry): Keybinding registry to update
- `terminal` (*terminal.Terminal): Terminal to reconfigure (resize scrollback)

**Preconditions**:
- Config passed Validate() (caller must validate first)
- `registry` and `terminal` not nil

**Postconditions**:
- Keybindings updated in registry (atomic swap)
- Terminal scrollback buffer resized if `ScrollbackLines` changed
- No visual disruption (buffers preserved, cursor unchanged)

**Return Value**:
- `error`: Application error (nil on success)

**Side Effects**:
- Keybinding registry updated (affects key event handling)
- Terminal scrollback capacity changed (may evict old lines if shrinking)

**Error Handling**:
- **Keybinding registration failure**: Return error (should not happen if validated)
- **Terminal resize failure**: Return error, rollback keybindings

---

### Reload

**Signature**:
```go
func Reload(path string, current *Config, registry *keybindings.Registry, terminal *terminal.Terminal) (*Config, error)
```

**Purpose**: Hot-reload configuration from file, preserving current config on failure.

**Parameters**:
- `path` (string): Path to config file
- `current` (*Config): Currently active config (fallback on error)
- `registry` (*keybindings.Registry): Keybinding registry to update
- `terminal` (*terminal.Terminal): Terminal to reconfigure

**Preconditions**:
- `current` is valid (previously loaded or default)
- `registry` and `terminal` not nil

**Postconditions**:
- On success: Returns new config, applied to registry/terminal
- On failure: Returns `current` config, no changes applied

**Return Value**:
- `*Config`: New config on success, `current` config on failure
- `error`: Load/validation/apply error (nil on success)

**Side Effects**:
- If successful: Same as Apply() side effects
- If failed: No side effects (transactional)

**Error Handling**:
- **Load failure**: Return `current` + error, no changes
- **Validation failure**: Return `current` + error, no changes
- **Apply failure**: Return `current` + error, rollback applied changes

---

## Internal Methods (Not Public)

The following methods are internal:

- `parseYAML(data []byte) (*Config, error)` - YAML unmarshaling
- `mergeDefaults(c *Config)` - Fill missing fields with defaults
- `validateKeybinding(kb KeyBinding) error` - Single keybinding validation

---

## Thread Safety

- **Load()**: Thread-safe (no shared state)
- **Validate()**: Thread-safe (read-only)
- **Apply()**: Caller must ensure exclusive access to `registry` and `terminal`
- **Reload()**: Caller must ensure exclusive access to runtime components

**Concurrency Guarantees**:
- Multiple concurrent Load() calls safe (read-only file access)
- Apply() and Reload() require external synchronization (single-writer)

---

## Contract Invariants

1. **Defaults Always Valid**: `DefaultConfig()` always passes `Validate()`
2. **Transactional Apply**: On error, no partial state (all-or-nothing)
3. **Backward Compatibility**: Config files from v1.0 load in all v1.x releases
4. **No Silent Failures**: All errors returned, never logged and ignored

---

## Versioning

**Current Version**: v1.0 (Beta)

**Config Schema Version**: v1

**Breaking Changes**:
- Removing config fields requires major version bump
- Changing validation rules (stricter) requires major version bump

**Non-Breaking Changes**:
- Adding optional fields (with defaults)
- Relaxing validation rules (more permissive)

---

## Example Usage

### Initial Load

```go
cfg, err := config.Load("/home/user/.glide/config.yaml")
if err != nil {
    log.Fatalf("Failed to load config: %v", err)
}

if err := cfg.Apply(keyRegistry, term); err != nil {
    log.Fatalf("Failed to apply config: %v", err)
}
```

### Hot Reload (Ctrl+B,R)

```go
func reloadConfig(path string, current *Config, registry *keybindings.Registry, term *terminal.Terminal) {
    newCfg, err := config.Reload(path, current, registry, term)
    if err != nil {
        statusBar.ShowError(fmt.Sprintf("Config reload failed: %v", err))
        return
    }
    
    statusBar.ShowMessage("Config reloaded successfully")
    return newCfg // Update active config reference
}
```

### Startup with Defaults

```go
// No config file provided
cfg := config.DefaultConfig()
cfg.Apply(keyRegistry, term) // Never fails (defaults valid)
```

---

## Testing Requirements

All public methods must have:
1. Unit tests with valid and invalid inputs
2. Integration tests with real YAML files
3. Hot-reload tests (apply, fail, verify rollback)
4. Concurrency tests (multiple Loads, single Apply)

See `internal/config/config_test.go` for examples.

---

## Error Messages

### Load Errors

```
Failed to parse config: yaml: line 5: unexpected key "unknown_field"
```

### Validation Errors

```
Invalid prefix "BadKey": expected format "Ctrl+Key" or "Alt+Key"
Conflicting keybindings: "Ctrl+C" bound to both "close_pane" and "copy_mode"
ScrollbackLines 500 out of range: expected [1000, 1000000]
```

### Apply Errors

```
Failed to register keybinding "close_pane" -> "Ctrl+C": key already bound
Failed to resize terminal scrollback: allocation failed
```

---

## Configuration File Example

```yaml
# config.yaml
prefix: "Ctrl+B"

scrollback_lines: 100000
scroll_off: 3

keybindings:
  split_pane_horizontal: "Ctrl+B,\""
  split_pane_vertical: "Ctrl+B,%"
  close_pane: "Ctrl+B,X"
  move_tab_left: "Ctrl+B,Ctrl+H"
  move_tab_right: "Ctrl+B,Ctrl+L"
  reload_config: "Ctrl+B,R"
```

---

## References

1. Implementation: `internal/config/config.go`
2. Keybinding Registry: `internal/keybindings/registry.go`
3. Example Config: `config.example.yaml`
4. Feature Spec: `specs/005-finalize-beta/spec.md`
