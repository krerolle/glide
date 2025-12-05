//go:build tests

package contexts

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockContext struct {
	mock.Mock
	mode Mode
}

func (m *MockContext) Mode() Mode {
	return m.mode
}

func (m *MockContext) HandleKey(ev *tcell.EventKey) bool {
	args := m.Called(ev)
	return args.Bool(0)
}

func (m *MockContext) OnEnter() {
	m.Called()
}

func (m *MockContext) OnExit() {
	m.Called()
}

type MockHandler struct {
	mock.Mock
}

func (h *MockHandler) FocusedPaneWrite(data []byte) error {
	args := h.Called(data)
	return args.Error(0)
}

func (h *MockHandler) ExecuteAction(action string) error {
	args := h.Called(action)
	return args.Error(0)
}

func (h *MockHandler) RequestMode(mode Mode) {
	h.Called(mode)
}

func TestNewManager(t *testing.T) {
	handler := &MockHandler{}
	manager := NewManager(handler)

	assert.NotNil(t, manager)
	assert.Equal(t, ModeNormal, manager.CurrentMode())
	assert.Nil(t, manager.CurrentContext())
}

func TestManager_RegisterContext(t *testing.T) {
	handler := &MockHandler{}
	manager := NewManager(handler)

	ctx := &MockContext{mode: ModeNormal}
	manager.RegisterContext(ctx)

	assert.Equal(t, ctx, manager.CurrentContext())
}

func TestManager_SetMode(t *testing.T) {
	handler := &MockHandler{}
	manager := NewManager(handler)

	normalCtx := &MockContext{mode: ModeNormal}
	normalCtx.On("OnExit").Return()

	copyCtx := &MockContext{mode: ModeCopy}
	copyCtx.On("OnEnter").Return()

	manager.RegisterContext(normalCtx)
	manager.RegisterContext(copyCtx)

	manager.SetMode(ModeCopy)

	assert.Equal(t, ModeCopy, manager.CurrentMode())
	assert.Equal(t, copyCtx, manager.CurrentContext())

	normalCtx.AssertExpectations(t)
	copyCtx.AssertExpectations(t)
}

func TestManager_HandleKey(t *testing.T) {
	handler := &MockHandler{}
	manager := NewManager(handler)

	ev := tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone)

	handled := manager.HandleKey(ev)
	assert.False(t, handled)

	ctx := &MockContext{mode: ModeNormal}
	ctx.On("HandleKey", ev).Return(true)

	manager.RegisterContext(ctx)

	handled = manager.HandleKey(ev)
	assert.True(t, handled)

	ctx.AssertExpectations(t)
}

func TestManager_HandleKeyNotHandled(t *testing.T) {
	handler := &MockHandler{}
	manager := NewManager(handler)

	ctx := &MockContext{mode: ModeNormal}

	ev := tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone)
	ctx.On("HandleKey", ev).Return(false)

	manager.RegisterContext(ctx)

	handled := manager.HandleKey(ev)
	assert.False(t, handled)

	ctx.AssertExpectations(t)
}

func TestManager_CurrentModeDefault(t *testing.T) {
	handler := &MockHandler{}
	manager := NewManager(handler)
	assert.Equal(t, ModeNormal, manager.CurrentMode())
}

func TestManager_ModeChanges(t *testing.T) {
	handler := &MockHandler{}
	manager := NewManager(handler)

	normalCtx := &MockContext{mode: ModeNormal}
	normalCtx.On("OnExit").Return().Maybe()
	normalCtx.On("OnEnter").Return().Maybe()

	copyCtx := &MockContext{mode: ModeCopy}
	copyCtx.On("OnEnter").Return()
	copyCtx.On("OnExit").Return()

	resizeCtx := &MockContext{mode: ModeResize}
	resizeCtx.On("OnEnter").Return()
	resizeCtx.On("OnExit").Return().Maybe()

	manager.RegisterContext(normalCtx)
	manager.RegisterContext(copyCtx)
	manager.RegisterContext(resizeCtx)

	manager.SetMode(ModeCopy)
	assert.Equal(t, ModeCopy, manager.CurrentMode())

	manager.SetMode(ModeResize)
	assert.Equal(t, ModeResize, manager.CurrentMode())

	manager.SetMode(ModeNormal)
	assert.Equal(t, ModeNormal, manager.CurrentMode())

	normalCtx.AssertExpectations(t)
	copyCtx.AssertExpectations(t)
	resizeCtx.AssertExpectations(t)
}

func TestMode_String(t *testing.T) {
	assert.Equal(t, "NORMAL", ModeNormal.String())
	assert.Equal(t, "COPY", ModeCopy.String())
	assert.Equal(t, "RESIZE", ModeResize.String())
	assert.Equal(t, "UNKNOWN", Mode(99).String())
}

func TestManager_OnModeChange(t *testing.T) {
	handler := &MockHandler{}
	manager := NewManager(handler)

	var changedMode Mode
	manager.OnModeChange(func(m Mode) {
		changedMode = m
	})

	normalCtx := &MockContext{mode: ModeNormal}
	normalCtx.On("OnExit").Return()

	copyCtx := &MockContext{mode: ModeCopy}
	copyCtx.On("OnEnter").Return()

	manager.RegisterContext(normalCtx)
	manager.RegisterContext(copyCtx)

	manager.SetMode(ModeCopy)

	assert.Equal(t, ModeCopy, changedMode)
}

func TestManager_SetModeSame(t *testing.T) {
	handler := &MockHandler{}
	manager := NewManager(handler)

	normalCtx := &MockContext{mode: ModeNormal}
	manager.RegisterContext(normalCtx)

	manager.SetMode(ModeNormal)

	assert.Equal(t, ModeNormal, manager.CurrentMode())
}

func TestManager_Handler(t *testing.T) {
	handler := &MockHandler{}
	manager := NewManager(handler)

	assert.Equal(t, handler, manager.Handler())
}
