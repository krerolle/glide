//go:build tests

package keybindings

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParser_ParseSimpleKey(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		input    string
		wantRune rune
		wantKey  tcell.Key
		wantMod  tcell.ModMask
	}{
		{"a", 'a', tcell.KeyRune, 0},
		{"z", 'z', tcell.KeyRune, 0},
		{"1", '1', tcell.KeyRune, 0},
		{"/", '/', tcell.KeyRune, 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			key, err := parser.Parse(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.wantRune, key.Rune)
			assert.Equal(t, tt.wantKey, key.Key)
			assert.Equal(t, tt.wantMod, key.Modifiers)
		})
	}
}

func TestParser_ParseModifiers(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		input   string
		wantMod tcell.ModMask
	}{
		{"ctrl+a", tcell.ModCtrl},
		{"alt+a", tcell.ModAlt},
		{"ctrl+alt+a", tcell.ModCtrl | tcell.ModAlt},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			key, err := parser.Parse(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.wantMod, key.Modifiers)
		})
	}
}

func TestParser_ParseSpecialKeys(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		input   string
		wantKey tcell.Key
	}{
		{"escape", tcell.KeyEscape},
		{"enter", tcell.KeyEnter},
		{"tab", tcell.KeyTab},
		{"backspace", tcell.KeyBackspace2},
		{"up", tcell.KeyUp},
		{"down", tcell.KeyDown},
		{"left", tcell.KeyLeft},
		{"right", tcell.KeyRight},
		{"pageup", tcell.KeyPgUp},
		{"pagedown", tcell.KeyPgDn},
		{"f1", tcell.KeyF1},
		{"f12", tcell.KeyF12},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			key, err := parser.Parse(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.wantKey, key.Key)
		})
	}
}

func TestParser_ParseSequence(t *testing.T) {
	parser := NewParser()

	key, err := parser.Parse("ctrl+b %")
	require.NoError(t, err)
	assert.Equal(t, '%', key.Rune)
	assert.Equal(t, tcell.ModMask(0), key.Modifiers)
}

func TestParser_ParseEmpty(t *testing.T) {
	parser := NewParser()

	_, err := parser.Parse("")
	assert.Error(t, err)

	_, err = parser.Parse("   ")
	assert.Error(t, err)
}

func TestParser_Format(t *testing.T) {
	parser := NewParser()

	key := Key{
		Rune:      'a',
		Key:       tcell.KeyRune,
		Modifiers: tcell.ModCtrl,
	}

	formatted := parser.Format(key)
	assert.Equal(t, "ctrl+a", formatted)
}

func TestRegistry_RegisterAndLookup(t *testing.T) {
	reg := NewRegistry()

	binding := Binding{
		Key:    Key{Rune: 'a', Key: tcell.KeyRune},
		Mode:   ModeNormal,
		Action: "test_action",
	}

	err := reg.Register(binding)
	require.NoError(t, err)

	action, found := reg.Lookup(binding.Key, ModeNormal)
	assert.True(t, found)
	assert.Equal(t, "test_action", action)
}

func TestRegistry_LookupNotFound(t *testing.T) {
	reg := NewRegistry()

	key := Key{Rune: 'x', Key: tcell.KeyRune}
	_, found := reg.Lookup(key, ModeNormal)
	assert.False(t, found)
}

func TestRegistry_GlobalFallback(t *testing.T) {
	reg := NewRegistry()

	globalBinding := Binding{
		Key:    Key{Rune: 'q', Key: tcell.KeyRune},
		Mode:   ModeGlobal,
		Action: "quit",
	}

	err := reg.Register(globalBinding)
	require.NoError(t, err)

	action, found := reg.Lookup(globalBinding.Key, ModeNormal)
	assert.True(t, found)
	assert.Equal(t, "quit", action)

	action, found = reg.Lookup(globalBinding.Key, ModeCopy)
	assert.True(t, found)
	assert.Equal(t, "quit", action)
}

func TestRegistry_ModeOverridesGlobal(t *testing.T) {
	reg := NewRegistry()

	globalBinding := Binding{
		Key:    Key{Rune: 'q', Key: tcell.KeyRune},
		Mode:   ModeGlobal,
		Action: "global_quit",
	}
	modeBinding := Binding{
		Key:    Key{Rune: 'q', Key: tcell.KeyRune},
		Mode:   ModeCopy,
		Action: "exit_copy_mode",
	}

	require.NoError(t, reg.Register(globalBinding))
	require.NoError(t, reg.Register(modeBinding))

	action, found := reg.Lookup(modeBinding.Key, ModeCopy)
	assert.True(t, found)
	assert.Equal(t, "exit_copy_mode", action)

	action, found = reg.Lookup(globalBinding.Key, ModeNormal)
	assert.True(t, found)
	assert.Equal(t, "global_quit", action)
}

func TestRegistry_RegisterFromString(t *testing.T) {
	reg := NewRegistry()

	err := reg.RegisterFromString("ctrl+a", ModeNormal, "test_action", "Test description")
	require.NoError(t, err)

	key := Key{Rune: 'a', Key: tcell.KeyRune, Modifiers: tcell.ModCtrl}
	action, found := reg.Lookup(key, ModeNormal)
	assert.True(t, found)
	assert.Equal(t, "test_action", action)
}

func TestRegistry_Unregister(t *testing.T) {
	reg := NewRegistry()

	binding := Binding{
		Key:    Key{Rune: 'a', Key: tcell.KeyRune},
		Mode:   ModeNormal,
		Action: "test_action",
	}

	require.NoError(t, reg.Register(binding))

	_, found := reg.Lookup(binding.Key, ModeNormal)
	assert.True(t, found)

	require.NoError(t, reg.Unregister(binding.Key, ModeNormal))

	_, found = reg.Lookup(binding.Key, ModeNormal)
	assert.False(t, found)
}

func TestRegistry_GetAll(t *testing.T) {
	reg := NewRegistry()

	require.NoError(t, reg.RegisterFromString("a", ModeNormal, "action_a", ""))
	require.NoError(t, reg.RegisterFromString("b", ModeCopy, "action_b", ""))

	all := reg.GetAll()
	assert.Len(t, all, 2)
}

func TestRegistry_GetByMode(t *testing.T) {
	reg := NewRegistry()

	require.NoError(t, reg.RegisterFromString("a", ModeNormal, "action_a", ""))
	require.NoError(t, reg.RegisterFromString("b", ModeNormal, "action_b", ""))
	require.NoError(t, reg.RegisterFromString("c", ModeCopy, "action_c", ""))

	normalBindings := reg.GetByMode(ModeNormal)
	assert.Len(t, normalBindings, 2)

	copyBindings := reg.GetByMode(ModeCopy)
	assert.Len(t, copyBindings, 1)
}

func TestRegistry_Clear(t *testing.T) {
	reg := NewRegistry()

	require.NoError(t, reg.RegisterFromString("a", ModeNormal, "action_a", ""))
	require.NoError(t, reg.RegisterFromString("b", ModeCopy, "action_b", ""))

	reg.Clear()

	assert.Empty(t, reg.GetAll())
}

func TestRegistry_LoadPreset(t *testing.T) {
	reg := NewRegistry()

	err := reg.LoadPreset("default")
	require.NoError(t, err)

	bindings := reg.GetAll()
	assert.NotEmpty(t, bindings)
}

func TestRegistry_LoadPreset_Unknown(t *testing.T) {
	reg := NewRegistry()

	err := reg.LoadPreset("unknown")
	assert.Error(t, err)
}

func TestMode_String(t *testing.T) {
	assert.Equal(t, "normal", ModeNormal.String())
	assert.Equal(t, "copy", ModeCopy.String())
	assert.Equal(t, "resize", ModeResize.String())
	assert.Equal(t, "global", ModeGlobal.String())
}

func TestKey_String(t *testing.T) {
	key := Key{
		Rune:      'a',
		Key:       tcell.KeyRune,
		Modifiers: tcell.ModCtrl | tcell.ModAlt,
	}

	str := key.String()
	assert.Contains(t, str, "ctrl")
	assert.Contains(t, str, "alt")
	assert.Contains(t, str, "a")
}

func TestGetPresetNames(t *testing.T) {
	names := GetPresetNames()
	assert.Contains(t, names, "default")
	assert.Contains(t, names, "tmux")
}
