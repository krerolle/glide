# Plan: Configuration System Rework

## Technical Approach

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      config.yaml                             │
│  ┌─────────────┐  ┌─────────────────┐  ┌─────────────────┐  │
│  │   general   │  │   keybindings   │  │   status_bar    │  │
│  │  - shell    │  │  - mode         │  │  - position     │  │
│  │  - term     │  │  - prefix       │  │  - nerd_fonts   │  │
│  │  - scroll   │  │  - chord: {}    │  │                 │  │
│  │             │  │  - direct: {}   │  │                 │  │
│  └─────────────┘  └─────────────────┘  └─────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    config.Loader                             │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  Load() → Validate() → Merge with Defaults()          │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                       gui.Gui                                │
│  ┌─────────────────┐  ┌──────────────────────────────────┐  │
│  │  applyConfig()  │──│  ChordHandler                    │  │
│  │                 │  │  - SetPrefix(key, mod)           │  │
│  │                 │  │  - ClearBindings()               │  │
│  │                 │  │  - Bind(key, action)             │  │
│  │                 │  └──────────────────────────────────┘  │
│  │                 │  ┌──────────────────────────────────┐  │
│  │                 │──│  DirectHandler (mixed mode)      │  │
│  │                 │  │  - Bind(key, mod, action)        │  │
│  │                 │  └──────────────────────────────────┘  │
│  └─────────────────┘                                        │
└─────────────────────────────────────────────────────────────┘
```

### Files to Modify

| File | Changes |
|------|---------|
| `internal/config/config.go` | Remove unused fields, add new keybindings schema |
| `internal/config/defaults.go` | New file for default configuration |
| `internal/config/validate.go` | New file for validation logic |
| `internal/keybindings/chord.go` | Add SetPrefix(), ClearBindings() methods |
| `internal/keybindings/direct.go` | New file for direct keybinding handler |
| `internal/keybindings/parser.go` | New file for key string parsing |
| `internal/gui/gui.go` | Update applyConfig() to use new config |
| `config.example.yaml` | Update with new schema, remove unused |

### New Types

```go
// internal/config/config.go

type Config struct {
    General     GeneralConfig     `yaml:"general"`
    Keybindings KeybindingsConfig `yaml:"keybindings"`
    StatusBar   StatusBarConfig   `yaml:"status_bar"`
}

type GeneralConfig struct {
    Shell           string `yaml:"shell"`
    ScrollbackLines int    `yaml:"scrollback_lines"`
    TermType        string `yaml:"term_type"`
}

type KeybindingsConfig struct {
    Mode      string            `yaml:"mode"`       // "chord" or "mixed"
    Prefix    string            `yaml:"prefix"`     // single letter for Ctrl+X
    TimeoutMs int               `yaml:"timeout_ms"`
    Chord     map[string]string `yaml:"chord"`      // key -> action
    Direct    map[string]string `yaml:"direct"`     // "ctrl+t" -> action
}

type StatusBarConfig struct {
    Position     string `yaml:"position"`
    UseNerdFonts bool   `yaml:"use_nerd_fonts"`
}
```

### Validation Rules

```go
// internal/config/validate.go

func Validate(cfg *Config) error {
    // Mode must be "chord" or "mixed"
    if cfg.Keybindings.Mode != "chord" && cfg.Keybindings.Mode != "mixed" {
        return fmt.Errorf("keybindings.mode must be 'chord' or 'mixed'")
    }
    
    // Prefix must be single lowercase letter
    if len(cfg.Keybindings.Prefix) != 1 || !isLowerLetter(cfg.Keybindings.Prefix[0]) {
        return fmt.Errorf("keybindings.prefix must be single letter (a-z)")
    }
    
    // Validate chord bindings
    for key, action := range cfg.Keybindings.Chord {
        if !isValidChordKey(key) {
            return fmt.Errorf("invalid chord key: %s", key)
        }
        if !isValidAction(action) {
            return fmt.Errorf("unknown action: %s", action)
        }
    }
    
    // Validate direct bindings (only in mixed mode)
    if cfg.Keybindings.Mode == "mixed" {
        for keyCombo, action := range cfg.Keybindings.Direct {
            if _, _, err := ParseKeyCombo(keyCombo); err != nil {
                return fmt.Errorf("invalid key combo '%s': %w", keyCombo, err)
            }
            if !isValidAction(action) {
                return fmt.Errorf("unknown action: %s", action)
            }
        }
    }
    
    return nil
}

var validActions = map[string]bool{
    "new_tab":          true,
    "close_tab":        true,
    "quit":             true,
    "next_tab":         true,
    "prev_tab":         true,
    "move_tab_left":    true,
    "move_tab_right":   true,
    "scroll_page_up":   true,
    "scroll_page_down": true,
    "reload_config":    true,
}
```

### Key Parsing

```go
// internal/keybindings/parser.go

// ParseKeyCombo parses "ctrl+t" into (tcell.Key, tcell.ModMask, error)
func ParseKeyCombo(combo string) (tcell.Key, rune, tcell.ModMask, error) {
    parts := strings.Split(strings.ToLower(combo), "+")
    
    var mod tcell.ModMask
    keyPart := parts[len(parts)-1]
    
    for _, p := range parts[:len(parts)-1] {
        switch p {
        case "ctrl":
            mod |= tcell.ModCtrl
        case "shift":
            mod |= tcell.ModShift
        case "alt":
            mod |= tcell.ModAlt
        default:
            return 0, 0, 0, fmt.Errorf("unknown modifier: %s", p)
        }
    }
    
    // Parse key part
    switch keyPart {
    case "left":
        return tcell.KeyLeft, 0, mod, nil
    case "right":
        return tcell.KeyRight, 0, mod, nil
    // ... other special keys
    default:
        if len(keyPart) == 1 {
            return tcell.KeyRune, rune(keyPart[0]), mod, nil
        }
        return 0, 0, 0, fmt.Errorf("unknown key: %s", keyPart)
    }
}
```

## Implementation Phases

### Phase 1: Cleanup (Est. 1h)

1. Create `internal/config/defaults.go` with hardcoded defaults
2. Remove unused fields from `Config` struct
3. Update `config.example.yaml`
4. Run tests to verify nothing breaks

### Phase 2: New Schema (Est. 2h)

1. Add new `KeybindingsConfig` struct
2. Implement `Validate()` function
3. Update `Load()` to use new schema
4. Add `Merge()` function for defaults

### Phase 3: Keybinding Registration (Est. 2h)

1. Add `SetPrefix()` to ChordHandler
2. Add `ClearBindings()` to ChordHandler
3. Create `DirectHandler` for mixed mode
4. Create `ParseKeyCombo()` parser

### Phase 4: Integration (Est. 1h)

1. Update `gui.applyConfig()` to use new config
2. Register keybindings from config
3. Handle mixed mode direct bindings
4. Test hot-reload

### Phase 5: Polish (Est. 1h)

1. Error messages with line numbers
2. Config validation on startup
3. Status bar feedback
4. Update documentation

## Testing Strategy

### Unit Tests

- `config/validate_test.go` - Validation rules
- `keybindings/parser_test.go` - Key combo parsing
- `config/merge_test.go` - Defaults merging

### Integration Tests

- Load valid config → bindings work
- Load invalid config → error message shown
- Hot-reload → new bindings applied
- Mixed mode → direct shortcuts work

### Manual Tests

- [ ] Change prefix in config, reload → new prefix works
- [ ] Add custom chord binding → works
- [ ] Invalid YAML → clear error message
- [ ] Unknown action → error with action name
- [ ] Mixed mode direct bindings → work correctly

## Risks and Mitigations

| Risk | Mitigation |
|------|------------|
| Breaking existing configs | Unknown fields ignored, clear migration docs |
| Performance on hot-reload | Reuse existing handler, only rebind keys |
| Complex key parsing | Start with simple format, extend later |

## Dependencies

- No new external dependencies
- Uses existing tcell for key handling
- Uses existing yaml.v3 for parsing
