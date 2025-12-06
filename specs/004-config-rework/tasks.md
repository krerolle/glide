# Tasks: Configuration System Rework

**Input**: Design documents from `/specs/004-config-rework/`
**Prerequisites**: spec.md ✅, plan.md ✅

## Progress Summary

| Phase | Status | Notes |
|-------|--------|-------|
| 1. Cleanup | ❌ Not Started | Remove unused config fields |
| 2. New Schema | ❌ Not Started | Implement new keybindings structure |
| 3. Keybinding Registration | ❌ Not Started | ChordHandler updates, DirectHandler |
| 4. Integration | ❌ Not Started | Apply config in gui.go |
| 5. Polish | ❌ Not Started | Error messages, docs |

## Format: `[ID] [P?] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

---

## Phase 1: Config Cleanup 🧹

**Purpose**: Remove unused config fields, establish clean baseline

### Audit Current Usage
- [ ] T101 Review `internal/config/config.go` for all fields
- [ ] T102 Grep codebase for each config field usage
- [ ] T103 Document which fields are actually used

### Remove Unused Fields
- [ ] T104 Remove `GeneralConfig.SessionDir` field
- [ ] T105 Remove `GeneralConfig.ColorMode` field
- [ ] T106 Remove `SessionConfig` struct entirely
- [ ] T107 Remove `ColorsConfig` struct entirely
- [ ] T108 Remove `PresetsConfig` struct entirely
- [ ] T109 Remove old `TabKeybindingsConfig` struct
- [ ] T110 Remove `StatusBarConfig.ColorScheme` field

### Update Config Files
- [ ] T111 Update `internal/config/defaults.go` (create if needed)
- [ ] T112 Update `config.example.yaml` with only working options
- [ ] T113 Add comments explaining each option

### Verification
- [ ] T114 Run `make test` to verify nothing breaks
- [ ] T115 Manual test: Glide starts with cleaned config

---

## Phase 2: New Keybindings Schema 📝

**Purpose**: Implement new keybindings configuration structure

### New Config Types
- [ ] T201 Define new `KeybindingsConfig` struct with mode, prefix, timeout_ms
- [ ] T202 Add `Chord map[string]string` field for chord bindings
- [ ] T203 Add `Direct map[string]string` field for direct bindings
- [ ] T204 Update `Config` struct to use new `KeybindingsConfig`

### Validation
- [ ] T205 Create `internal/config/validate.go`
- [ ] T206 Implement `isValidAction()` with action allowlist
- [ ] T207 Implement prefix validation (single lowercase letter)
- [ ] T208 Implement mode validation ("chord" or "mixed")
- [ ] T209 Implement chord key validation (single char)
- [ ] T210 Implement direct key combo validation

### Defaults and Merging
- [ ] T211 Define default keybindings in `defaults.go`
- [ ] T212 Implement `MergeWithDefaults()` function
- [ ] T213 Test: User config overrides specific bindings only

### Unit Tests
- [ ] T214 [P] Test: Valid config passes validation
- [ ] T215 [P] Test: Invalid mode rejected
- [ ] T216 [P] Test: Invalid prefix rejected
- [ ] T217 [P] Test: Unknown action rejected
- [ ] T218 [P] Test: Merge preserves user overrides

---

## Phase 3: Keybinding Registration 🔑

**Purpose**: Allow dynamic keybinding registration from config

### ChordHandler Updates
- [ ] T301 Add `SetPrefix(key tcell.Key, r rune, mod tcell.ModMask)` method
- [ ] T302 Add `ClearBindings()` method to ChordHandler
- [ ] T303 Add `SetTimeout(d time.Duration)` method
- [ ] T304 Update ChordHandler to support runtime reconfiguration

### Key Parser
- [ ] T305 Create `internal/keybindings/parser.go`
- [ ] T306 Implement `ParseKeyCombo(combo string) (Key, rune, ModMask, error)`
- [ ] T307 Support modifiers: ctrl, shift, alt
- [ ] T308 Support special keys: left, right, up, down, home, end, pageup, pagedown
- [ ] T309 Support letter/number keys

### DirectHandler (Mixed Mode)
- [ ] T310 Create `internal/keybindings/direct.go`
- [ ] T311 Implement `DirectHandler` struct
- [ ] T312 Implement `Bind(key, mod, action)` method
- [ ] T313 Implement `HandleKey(ev *tcell.EventKey) (action string, handled bool)`
- [ ] T314 Implement `ClearBindings()` method

### Unit Tests
- [ ] T315 [P] Test: ParseKeyCombo("ctrl+t") returns correct values
- [ ] T316 [P] Test: ParseKeyCombo("shift+left") returns correct values
- [ ] T317 [P] Test: ParseKeyCombo("ctrl+shift+x") handles multiple modifiers
- [ ] T318 [P] Test: ParseKeyCombo("invalid") returns error
- [ ] T319 [P] Test: ChordHandler.SetPrefix updates prefix correctly
- [ ] T320 [P] Test: DirectHandler routes keys to actions

---

## Phase 4: GUI Integration 🔌

**Purpose**: Apply configuration in gui.go

### Config Application
- [ ] T401 Update `gui.applyConfig()` to parse new keybindings schema
- [ ] T402 Call `chordHandler.ClearBindings()` before re-registering
- [ ] T403 Call `chordHandler.SetPrefix()` with config prefix
- [ ] T404 Register chord bindings from `config.Keybindings.Chord`
- [ ] T405 Create DirectHandler if mode is "mixed"
- [ ] T406 Register direct bindings from `config.Keybindings.Direct`

### Event Handling
- [ ] T407 Update `handleKeyEvent()` to check DirectHandler first (in mixed mode)
- [ ] T408 Only forward to PTY if neither handler consumed the key

### Hot-Reload
- [ ] T409 Verify hot-reload (Ctrl+B,R) applies new keybindings
- [ ] T410 Show "Config reloaded" on success
- [ ] T411 Show "Config error: <message>" on failure

### Manual Tests
- [ ] T412 Test: Default config works (no config.yaml)
- [ ] T413 Test: Custom chord prefix (e.g., Ctrl+G) works
- [ ] T414 Test: Custom chord binding works
- [ ] T415 Test: Mixed mode direct bindings work
- [ ] T416 Test: Hot-reload applies new prefix
- [ ] T417 Test: Invalid config shows error in status bar

---

## Phase 5: Polish ✨

**Purpose**: Error messages, documentation, edge cases

### Error Messages
- [ ] T501 Include config file path in error messages
- [ ] T502 Include line/field context where possible
- [ ] T503 Suggest fix for common errors (e.g., "did you mean 'new_tab'?")

### Documentation
- [ ] T504 Update `config.example.yaml` with comprehensive comments
- [ ] T505 Document all available actions
- [ ] T506 Document key format for direct bindings
- [ ] T507 Add migration notes for old config format

### Edge Cases
- [ ] T508 Handle empty config file gracefully
- [ ] T509 Handle missing keybindings section (use defaults)
- [ ] T510 Handle partial keybindings (merge with defaults)
- [ ] T511 Warn if chord and direct bind same action differently

---

## Carried Over from 003-terminal-beta

### Environment Setup
- [ ] T601 Add GLIDE_TAB=<tab-id> to PTY spawn environment
- [ ] T602 Manual test: echo $GLIDE_TAB shows tab ID
- [ ] T603 Manual test: Change term_type in config, verify with echo $TERM

### Future Enhancements (Post-Beta)
- [ ] T701 FUTURE: Multiple chord prefixes (Zellij-style)
- [ ] T702 FUTURE: Clipboard backend selection in config
- [ ] T703 INVESTIGATE: Mouse cursor highlight color (T237)
- [ ] T704 POLISH: Hide scroll indicator in alt screen (T219)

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
