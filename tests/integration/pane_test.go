//go:build tests

package integration

import (
	"testing"

	"github.com/glide-term/glide/internal/layout"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testPane struct {
	id  string
	cwd string
}

func (p *testPane) ID() string {
	return p.id
}

func (p *testPane) CWD() string {
	return p.cwd
}

type testPaneFactory struct {
	counter int
}

func (f *testPaneFactory) CreatePane() (layout.PaneInfo, error) {
	f.counter++
	return &testPane{id: string(rune('A' + f.counter - 1)), cwd: "/tmp"}, nil
}

func TestMultiPaneLayout(t *testing.T) {
	factory := &testPaneFactory{}
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}
	l := layout.NewLayout(initialPane, bounds)

	assert.Equal(t, 1, l.PaneCount())
	assert.Equal(t, initialPane, l.FocusedPane())

	_, err := l.SplitVertical(factory)
	require.NoError(t, err)
	assert.Equal(t, 2, l.PaneCount())

	_, err = l.SplitHorizontal(factory)
	require.NoError(t, err)
	assert.Equal(t, 3, l.PaneCount())
}

func TestPaneNavigation(t *testing.T) {
	factory := &testPaneFactory{}
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}
	l := layout.NewLayout(initialPane, bounds)

	_, err := l.SplitHorizontal(factory)
	require.NoError(t, err)

	allPanes := l.AllPanes()
	require.Len(t, allPanes, 2)

	l.SetFocusedPane(allPanes[0])
	assert.Equal(t, allPanes[0].ID(), l.FocusedPane().ID())

	err = l.NavigateRight()
	require.NoError(t, err)
	assert.Equal(t, allPanes[1].ID(), l.FocusedPane().ID())

	err = l.NavigateLeft()
	require.NoError(t, err)
	assert.Equal(t, allPanes[0].ID(), l.FocusedPane().ID())
}

func TestPaneClose(t *testing.T) {
	factory := &testPaneFactory{}
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}
	l := layout.NewLayout(initialPane, bounds)

	newPane, err := l.SplitVertical(factory)
	require.NoError(t, err)
	assert.Equal(t, 2, l.PaneCount())

	err = l.ClosePane(newPane)
	require.NoError(t, err)
	assert.Equal(t, 1, l.PaneCount())
}

func TestPaneResize(t *testing.T) {
	factory := &testPaneFactory{}
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}
	l := layout.NewLayout(initialPane, bounds)

	newPane, err := l.SplitHorizontal(factory)
	require.NoError(t, err)

	rootNode := l.Root()
	require.NotNil(t, rootNode)
	assert.Equal(t, 0.5, rootNode.Ratio())

	err = l.ResizePane(newPane, 10, 0)
	require.NoError(t, err)

	newRatio := rootNode.Ratio()
	assert.NotEqual(t, 0.5, newRatio)
}

func TestComplexLayout(t *testing.T) {
	factory := &testPaneFactory{}
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 120, Y1: 60}
	l := layout.NewLayout(initialPane, bounds)

	_, err := l.SplitHorizontal(factory)
	require.NoError(t, err)

	_, err = l.SplitVertical(factory)
	require.NoError(t, err)

	allPanes := l.AllPanes()
	assert.Equal(t, 3, len(allPanes))

	for i, pane := range allPanes {
		l.SetFocusedPane(pane)
		assert.Equal(t, pane.ID(), l.FocusedPane().ID(), "Failed to focus pane %d", i)
	}
}

func TestLayoutBoundsCalculation(t *testing.T) {
	factory := &testPaneFactory{}
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}
	l := layout.NewLayout(initialPane, bounds)

	_, err := l.SplitHorizontal(factory)
	require.NoError(t, err)

	allPanes := l.AllPanes()
	require.Len(t, allPanes, 2)

	leftNode := l.FindNode(allPanes[0])
	rightNode := l.FindNode(allPanes[1])

	require.NotNil(t, leftNode)
	require.NotNil(t, rightNode)

	assert.True(t, leftNode.Bounds().Width() > 0)
	assert.True(t, rightNode.Bounds().Width() > 0)

	assert.Equal(t, leftNode.Bounds().X1, rightNode.Bounds().X0)
}

func TestLayoutAfterMultipleOperations(t *testing.T) {
	factory := &testPaneFactory{}
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}
	l := layout.NewLayout(initialPane, bounds)

	_, err := l.SplitHorizontal(factory)
	require.NoError(t, err)

	_, err = l.SplitVertical(factory)
	require.NoError(t, err)

	_, err = l.SplitHorizontal(factory)
	require.NoError(t, err)

	assert.Equal(t, 4, l.PaneCount())

	for l.PaneCount() > 1 {
		panes := l.AllPanes()
		err := l.ClosePane(panes[0])
		require.NoError(t, err)
	}

	assert.Equal(t, 1, l.PaneCount())
}

func TestNavigationInComplexLayout(t *testing.T) {
	factory := &testPaneFactory{}
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 120, Y1: 80}
	l := layout.NewLayout(initialPane, bounds)

	_, err := l.SplitHorizontal(factory)
	require.NoError(t, err)

	_, err = l.SplitVertical(factory)
	require.NoError(t, err)

	panes := l.AllPanes()
	require.Equal(t, 3, len(panes))

	l.SetFocusedPane(panes[0])

	l.NavigateRight()
	l.NavigateUp()
	l.NavigateDown()
	l.NavigateLeft()

	assert.NotNil(t, l.FocusedPane())
}

func TestCannotCloseLastPane(t *testing.T) {
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}
	l := layout.NewLayout(initialPane, bounds)

	err := l.ClosePane(initialPane)
	assert.Equal(t, layout.ErrCannotCloseLast, err)
	assert.Equal(t, 1, l.PaneCount())
}

func TestFindPaneAt(t *testing.T) {
	factory := &testPaneFactory{}
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}
	l := layout.NewLayout(initialPane, bounds)

	_, err := l.SplitHorizontal(factory)
	require.NoError(t, err)

	leftPane := l.FindPaneAt(10, 25)
	rightPane := l.FindPaneAt(75, 25)

	assert.NotNil(t, leftPane)
	assert.NotNil(t, rightPane)
	assert.NotEqual(t, leftPane.ID(), rightPane.ID())
}

func TestValidateLayout(t *testing.T) {
	factory := &testPaneFactory{}
	initialPane := &testPane{id: "initial", cwd: "/tmp"}
	bounds := layout.Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}
	l := layout.NewLayout(initialPane, bounds)

	err := l.Validate()
	require.NoError(t, err)

	_, err = l.SplitHorizontal(factory)
	require.NoError(t, err)

	_, err = l.SplitVertical(factory)
	require.NoError(t, err)

	err = l.Validate()
	require.NoError(t, err)
}
