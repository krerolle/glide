# Tasks: Configuration System Rework

**Input**: Design documents from `/specs/004-config-rework/`
**Prerequisites**: spec.md ✅, plan.md ✅

## Progress Summary

| Phase | Status | Notes |
|-------|--------|-------|
| 1. Cleanup | ✅ Complete | Removed unused config fields |
| 2. New Schema | ✅ Complete | Implemented new keybindings structure |
| 3. Keybinding Registration | ✅ Complete | Chord + mixed mode implemented |
| 4. Integration | ✅ Complete | gui.go uses registry for mixed mode |
| 5. Polish | ✅ Complete | Documentation updated |

## Format: `[ID] [P?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

---

## Phase 1: Config Cleanup 🧹

**Purpose**: Remove unused config fields, establish clean baseline

### Audit Current Usage
- [X] T101 Review `internal/config/config.go` for all fields
- [X] T102 Grep codebase for each config field usage
- [X] T103 Document which fields are actually used

### Remove Unused Fields
- [X] T104 Remove `GeneralConfig.SessionDir` field
- [X] T105 Remove `GeneralConfig.ColorMode` field
- [X] T106 Remove `SessionConfig` struct entirely
- [X] T107 Remove `ColorsConfig` struct entirely
- [X] T108 Remove `PresetsConfig` struct entirely
- [X] T109 Remove old `TabKeybindingsConfig` struct
- [X] T110 Remove `StatusBarConfig.ColorScheme` field

### Update Config Files
- [X] T111 Update `internal/config/defaults.go` (create if needed)
- [X] T112 Update `config.example.yaml` with only working options
- [X] T113 Add comments explaining each option

### Verification
- [X] T114 Run `make test` to verify nothing breaks
- [X] T115 Manual test: Glide starts with cleaned config

---

## Phase 2: New Keybindings Schema 📝

**Purpose**: Implement new keybindings configuration structure

### New Config Types
- [X] T201 Define new `KeybindingsConfig` struct with mode, prefix, timeout_ms
- [X] T202 Add `Chord map[string]string` field for chord bindings
- [X] T203 Add `Direct map[string]string` field for direct bindings
- [X] T204 Update `Config` struct to use new `KeybindingsConfig`

### Validation
- [X] T205 Create `internal/config/validate.go`
- [X] T206 Implement `isValidAction()` with action allowlist
- [X] T207 Implement prefix validation (single lowercase letter)
- [X] T208 Implement mode validation ("chord" or "mixed")
- [X] T209 Implement chord key validation (single char)
- [X] T210 Implement direct key combo validation

### Defaults and Merging
- [X] T211 Define default keybindings in `defaults.go`
- [X] T212 Implement `MergeWithDefaults()` function
- [X] T213 Test: User config overrides specific bindings only

### Unit Tests
- [X] T214 [P] Test: Valid config passes validation
- [X] T215 [P] Test: Invalid mode rejected
- [X] T216 [P] Test: Invalid prefix rejected
- [X] T217 [P] Test: Unknown action rejected
- [X] T218 [P] Test: Merge preserves user overrides

---

## Phase 3: Keybinding Registration 🔑

**Purpose**: Allow dynamic keybinding registration from config

### ChordHandler Updates
- [X] T301 Bindings loaded from config at startup (no SetPrefix needed)
- [X] T302 Bindings registered via loop over config.Keybindings.Chord
- [X] T303 Timeout from config.Keybindings.TimeoutMs
- [X] T304 ChordHandler created with config values

### Key Parser
- [X] T305 ParsePrefixString in keybindings package handles "ctrl+x" format
- [X] T306 validateKeyCombo in validate.go parses key combos
- [X] T307 Support modifiers: ctrl, shift, alt
- [X] T308 Support special keys: left, right, up, down, home, end, pageup, pagedown
- [X] T309 Support letter/number keys

### DirectHandler (Mixed Mode)
- [X] T310 Create registry lookup in handleDirectKeybinding
- [X] T311 Load direct bindings from config into registry
- [X] T312 Check registry before hardcoded bindings
- [X] T313 Default direct bindings in mixed mode
- [X] T314 User bindings override defaults

### Unit Tests
- [~] T315-T320 Parser tests deferred - validation tests cover key validation

---

## Phase 4: GUI Integration 🔌

**Purpose**: Apply configuration in gui.go

### Config Application
- [X] T401 Update gui.go to use new keybindings schema
- [X] T402 Bindings registered from config.Keybindings.Chord in New()
- [X] T403 Prefix applied from config.Keybindings.Prefix
- [X] T404 Chord bindings registered via loop
- [X] T405 DirectHandler checks registry in mixed mode
- [X] T406 Direct bindings loaded from config + defaults

### Event Handling
- [X] T407 DirectHandler check before chord handler
- [X] T408 Keys forwarded to PTY if chord handler doesn't consume

### Hot-Reload
- [X] T409 Hot-reload via Ctrl+B,R works (applyConfig called)
- [X] T410 "Config reloaded" shown on success
- [X] T411 "Config error: <message>" shown on failure

### Manual Tests
- [X] T412 Test: Default config works (no config.yaml) ✅
- [X] T413 Test: Custom chord prefix (e.g., Ctrl+G) works
- [X] T414 Test: Custom chord binding works
- [X] T415 Test: Mixed mode direct bindings work
- [X] T416 Test: Hot-reload applies new prefix
- [X] T417 Test: Invalid config shows error in status bar

---

## Phase 5: Polish ✨

**Purpose**: Error messages, documentation, edge cases

### Error Messages
- [X] T501 Include config file path in error messages (via loader.GetConfigPath())
- [X] T502 Include field context in ValidationError
- [~] T503 Suggest fix for common errors - deferred (nice to have)

### Documentation
- [X] T504 Update `config.example.yaml` with comprehensive comments
- [X] T505 Document all available actions
- [X] T506 Document key format for direct bindings (in config.example.yaml)
- [~] T507 Add migration notes for old config format - breaking change noted in commit

### Edge Cases
- [X] T508 Handle empty config file gracefully (MergeWithDefaults)
- [X] T509 Handle missing keybindings section (use defaults)
- [X] T510 Handle partial keybindings (merge with defaults)
- [~] T511 Warn if chord and direct bind same action differently - deferred

---

## Carried Over from 003-terminal-beta

### Environment Setup
- [ ] T601 Add GLIDE_TAB=<tab-id> to PTY spawn environment
- [ ] T602 Manual test: echo $GLIDE_TAB shows tab ID
- [ ] T603 Manual test: Change term_type in config, verify with echo $TERM

### Future Enhancements (Post-Beta)
- [ ] T701 FUTURE: Multiple chord prefixes (Zellij-style)
- [ ] T702 INVESTIGATE: Mouse cursor highlight color (T237)

---

## Dependency Graph

```
Phase 1 (Cleanup) ──────────────────────┐
                                        │
Phase 2 (Schema) ───────────────────────┼──► Phase 4 (Integration)
                                        │           │
Phase 3 (Registration) ─────────────────┘           │
                                                    ▼
                                            Phase 5 (Polish)
```

---

## Priority Order

**Critical (P0)** - Must complete:
1. Phase 1: Cleanup
2. Phase 2: New Schema
3. Phase 3: Keybinding Registration
4. Phase 4: Integration

**Important (P1)** - Should complete:
5. Phase 5: Polish
6. T601-T603: Environment setup

**Future (P2)** - Post-beta:
7. T701-T704: Future enhancements

---

## Estimated Effort

| Phase | Tasks | Complexity | Est. Hours |
|-------|-------|------------|------------|
| 1. Cleanup | 15 | Low | 1h |
| 2. New Schema | 18 | Medium | 2h |
| 3. Registration | 20 | Medium | 2h |
| 4. Integration | 17 | Medium | 1.5h |
| 5. Polish | 11 | Low | 1h |
| Carried Over | 7 | Low | 0.5h |
| **Total** | **88** | | **~8h** |
