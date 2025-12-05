//go:build tests

package layout

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockPane implements PaneInfo for testing
type mockPane struct {
	id  string
	cwd string
}

func (m *mockPane) ID() string  { return m.id }
func (m *mockPane) CWD() string { return m.cwd }

// mockPaneFactory implements PaneFactory for testing
type mockPaneFactory struct {
	counter int
}

func (f *mockPaneFactory) CreatePane() (PaneInfo, error) {
	f.counter++
	return &mockPane{id: string(rune('A' + f.counter - 1)), cwd: "/tmp"}, nil
}

func TestNodeType_String(t *testing.T) {
	tests := []struct {
		nodeType NodeType
		expected string
	}{
		{NodeTypeLeaf, "leaf"},
		{NodeTypeHSplit, "hsplit"},
		{NodeTypeVSplit, "vsplit"},
		{NodeType(99), "unknown"},
	}

	for _, tc := range tests {
		t.Run(tc.expected, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.nodeType.String())
		})
	}
}

func TestRectangle(t *testing.T) {
	t.Run("Width and Height", func(t *testing.T) {
		r := Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}
		assert.Equal(t, 100, r.Width())
		assert.Equal(t, 50, r.Height())
	})

	t.Run("IsEmpty", func(t *testing.T) {
		assert.True(t, Rectangle{X0: 0, Y0: 0, X1: 0, Y1: 0}.IsEmpty())
		assert.True(t, Rectangle{X0: 5, Y0: 5, X1: 5, Y1: 10}.IsEmpty())
		assert.False(t, Rectangle{X0: 0, Y0: 0, X1: 10, Y1: 10}.IsEmpty())
	})

	t.Run("Contains", func(t *testing.T) {
		r := Rectangle{X0: 10, Y0: 10, X1: 20, Y1: 20}
		assert.True(t, r.Contains(15, 15))
		assert.True(t, r.Contains(10, 10))
		assert.False(t, r.Contains(20, 20)) // X1, Y1 are exclusive
		assert.False(t, r.Contains(5, 15))
		assert.False(t, r.Contains(15, 25))
	})
}

func TestNewLeafNode(t *testing.T) {
	pane := &mockPane{id: "test", cwd: "/home"}
	node := NewLeafNode(pane)

	assert.Equal(t, NodeTypeLeaf, node.Type())
	assert.Equal(t, 0.5, node.Ratio())
	assert.Nil(t, node.Parent())
	assert.Nil(t, node.Left())
	assert.Nil(t, node.Right())
	assert.Equal(t, pane, node.Pane())
	assert.True(t, node.IsLeaf())
	assert.True(t, node.IsRoot())
}

func TestNewSplitNode(t *testing.T) {
	left := NewLeafNode(&mockPane{id: "left"})
	right := NewLeafNode(&mockPane{id: "right"})

	t.Run("HSplit", func(t *testing.T) {
		split := NewSplitNode(NodeTypeHSplit, left, right, 0.3)
		assert.Equal(t, NodeTypeHSplit, split.Type())
		assert.Equal(t, 0.3, split.Ratio())
		assert.Equal(t, left, split.Left())
		assert.Equal(t, right, split.Right())
		assert.Equal(t, split, left.Parent())
		assert.Equal(t, split, right.Parent())
		assert.False(t, split.IsLeaf())
	})

	t.Run("VSplit", func(t *testing.T) {
		left2 := NewLeafNode(&mockPane{id: "left2"})
		right2 := NewLeafNode(&mockPane{id: "right2"})
		split := NewSplitNode(NodeTypeVSplit, left2, right2, 0.7)
		assert.Equal(t, NodeTypeVSplit, split.Type())
		assert.Equal(t, 0.7, split.Ratio())
	})

	t.Run("Invalid ratio defaults to 0.5", func(t *testing.T) {
		l := NewLeafNode(&mockPane{id: "l"})
		r := NewLeafNode(&mockPane{id: "r"})
		split := NewSplitNode(NodeTypeHSplit, l, r, 0)
		assert.Equal(t, 0.5, split.Ratio())

		l2 := NewLeafNode(&mockPane{id: "l2"})
		r2 := NewLeafNode(&mockPane{id: "r2"})
		split2 := NewSplitNode(NodeTypeHSplit, l2, r2, 1.5)
		assert.Equal(t, 0.5, split2.Ratio())
	})
}

func TestNode_SetRatio(t *testing.T) {
	node := NewLeafNode(nil)

	node.SetRatio(0.7)
	assert.Equal(t, 0.7, node.Ratio())

	node.SetRatio(0)
	assert.Equal(t, 0.1, node.Ratio())

	node.SetRatio(1)
	assert.Equal(t, 0.9, node.Ratio())

	node.SetRatio(-0.5)
	assert.Equal(t, 0.1, node.Ratio())
}

func TestNode_Sibling(t *testing.T) {
	left := NewLeafNode(&mockPane{id: "left"})
	right := NewLeafNode(&mockPane{id: "right"})
	NewSplitNode(NodeTypeHSplit, left, right, 0.5)

	assert.Equal(t, right, left.Sibling())
	assert.Equal(t, left, right.Sibling())

	root := NewLeafNode(&mockPane{id: "root"})
	assert.Nil(t, root.Sibling())
}

func TestNode_FindLeaf(t *testing.T) {
	paneA := &mockPane{id: "A"}
	paneB := &mockPane{id: "B"}
	paneC := &mockPane{id: "C"}

	nodeA := NewLeafNode(paneA)
	nodeB := NewLeafNode(paneB)
	nodeC := NewLeafNode(paneC)

	split1 := NewSplitNode(NodeTypeHSplit, nodeA, nodeB, 0.5)
	root := NewSplitNode(NodeTypeVSplit, split1, nodeC, 0.7)

	assert.Equal(t, nodeA, root.FindLeaf(paneA))
	assert.Equal(t, nodeB, root.FindLeaf(paneB))
	assert.Equal(t, nodeC, root.FindLeaf(paneC))
	assert.Nil(t, root.FindLeaf(&mockPane{id: "unknown"}))
	assert.Nil(t, root.FindLeaf(nil))
}

func TestNode_FindLeafByID(t *testing.T) {
	paneA := &mockPane{id: "A"}
	paneB := &mockPane{id: "B"}

	nodeA := NewLeafNode(paneA)
	nodeB := NewLeafNode(paneB)
	root := NewSplitNode(NodeTypeHSplit, nodeA, nodeB, 0.5)

	assert.Equal(t, nodeA, root.FindLeafByID("A"))
	assert.Equal(t, nodeB, root.FindLeafByID("B"))
	assert.Nil(t, root.FindLeafByID("unknown"))
}

func TestNode_AllLeaves(t *testing.T) {
	paneA := &mockPane{id: "A"}
	paneB := &mockPane{id: "B"}
	paneC := &mockPane{id: "C"}

	nodeA := NewLeafNode(paneA)
	nodeB := NewLeafNode(paneB)
	nodeC := NewLeafNode(paneC)

	split1 := NewSplitNode(NodeTypeHSplit, nodeA, nodeB, 0.5)
	root := NewSplitNode(NodeTypeVSplit, split1, nodeC, 0.7)

	leaves := root.AllLeaves()
	assert.Len(t, leaves, 3)
	assert.Contains(t, leaves, nodeA)
	assert.Contains(t, leaves, nodeB)
	assert.Contains(t, leaves, nodeC)
}

func TestNode_CalculateBounds(t *testing.T) {
	paneA := &mockPane{id: "A"}
	paneB := &mockPane{id: "B"}
	paneC := &mockPane{id: "C"}

	nodeA := NewLeafNode(paneA)
	nodeB := NewLeafNode(paneB)
	nodeC := NewLeafNode(paneC)

	// Create layout:
	// +-----+-----+
	// |  A  |  B  |  (HSplit at 0.5)
	// +-----+-----+
	// |     C     |  (VSplit at 0.7)
	// +-----------+
	split1 := NewSplitNode(NodeTypeHSplit, nodeA, nodeB, 0.5)
	root := NewSplitNode(NodeTypeVSplit, split1, nodeC, 0.7)

	bounds := Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 100}
	root.CalculateBounds(bounds)

	// Root should have full bounds
	assert.Equal(t, bounds, root.Bounds())

	// Top split (HSplit) should have top 70% of height
	assert.Equal(t, Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 70}, split1.Bounds())

	// A should have left 50% of the top split
	assert.Equal(t, Rectangle{X0: 0, Y0: 0, X1: 50, Y1: 70}, nodeA.Bounds())

	// B should have right 50% of the top split
	assert.Equal(t, Rectangle{X0: 50, Y0: 0, X1: 100, Y1: 70}, nodeB.Bounds())

	// C should have bottom 30% of height
	assert.Equal(t, Rectangle{X0: 0, Y0: 70, X1: 100, Y1: 100}, nodeC.Bounds())
}

func TestLayout_NewLayout(t *testing.T) {
	pane := &mockPane{id: "initial", cwd: "/home"}
	bounds := Rectangle{X0: 0, Y0: 0, X1: 80, Y1: 24}

	layout := NewLayout(pane, bounds)

	assert.NotNil(t, layout.Root())
	assert.True(t, layout.Root().IsLeaf())
	assert.Equal(t, pane, layout.FocusedPane())
	assert.Equal(t, bounds, layout.Bounds())
	assert.Equal(t, 1, layout.PaneCount())
}

func TestLayout_SplitHorizontal(t *testing.T) {
	pane := &mockPane{id: "initial"}
	bounds := Rectangle{X0: 0, Y0: 0, X1: 80, Y1: 24}
	layout := NewLayout(pane, bounds)
	factory := &mockPaneFactory{}

	newPane, err := layout.SplitHorizontal(factory)
	require.NoError(t, err)
	require.NotNil(t, newPane)

	assert.Equal(t, 2, layout.PaneCount())
	assert.Equal(t, NodeTypeHSplit, layout.Root().Type())
	assert.Equal(t, newPane, layout.FocusedPane())

	// Check bounds
	assert.Equal(t, Rectangle{X0: 0, Y0: 0, X1: 40, Y1: 24}, layout.Root().Left().Bounds())
	assert.Equal(t, Rectangle{X0: 40, Y0: 0, X1: 80, Y1: 24}, layout.Root().Right().Bounds())
}

func TestLayout_SplitVertical(t *testing.T) {
	pane := &mockPane{id: "initial"}
	bounds := Rectangle{X0: 0, Y0: 0, X1: 80, Y1: 24}
	layout := NewLayout(pane, bounds)
	factory := &mockPaneFactory{}

	newPane, err := layout.SplitVertical(factory)
	require.NoError(t, err)
	require.NotNil(t, newPane)

	assert.Equal(t, 2, layout.PaneCount())
	assert.Equal(t, NodeTypeVSplit, layout.Root().Type())
	assert.Equal(t, newPane, layout.FocusedPane())

	// Check bounds
	assert.Equal(t, Rectangle{X0: 0, Y0: 0, X1: 80, Y1: 12}, layout.Root().Left().Bounds())
	assert.Equal(t, Rectangle{X0: 0, Y0: 12, X1: 80, Y1: 24}, layout.Root().Right().Bounds())
}

func TestLayout_ClosePane(t *testing.T) {
	pane := &mockPane{id: "initial"}
	bounds := Rectangle{X0: 0, Y0: 0, X1: 80, Y1: 24}
	layout := NewLayout(pane, bounds)
	factory := &mockPaneFactory{}

	t.Run("Cannot close last pane", func(t *testing.T) {
		err := layout.ClosePane(pane)
		assert.ErrorIs(t, err, ErrCannotCloseLast)
	})

	// Split and then close
	newPane, _ := layout.SplitHorizontal(factory)

	t.Run("Close second pane", func(t *testing.T) {
		err := layout.ClosePane(newPane)
		require.NoError(t, err)
		assert.Equal(t, 1, layout.PaneCount())
		assert.True(t, layout.Root().IsLeaf())
		assert.Equal(t, pane, layout.FocusedPane())
	})
}

func TestLayout_Navigation(t *testing.T) {
	// Create a 2x2 grid layout:
	// +---+---+
	// | A | B |
	// +---+---+
	// | C | D |
	// +---+---+
	paneA := &mockPane{id: "A"}
	paneB := &mockPane{id: "B"}
	paneC := &mockPane{id: "C"}
	paneD := &mockPane{id: "D"}

	nodeA := NewLeafNode(paneA)
	nodeB := NewLeafNode(paneB)
	nodeC := NewLeafNode(paneC)
	nodeD := NewLeafNode(paneD)

	topSplit := NewSplitNode(NodeTypeHSplit, nodeA, nodeB, 0.5)
	bottomSplit := NewSplitNode(NodeTypeHSplit, nodeC, nodeD, 0.5)
	root := NewSplitNode(NodeTypeVSplit, topSplit, bottomSplit, 0.5)

	bounds := Rectangle{X0: 0, Y0: 0, X1: 80, Y1: 24}

	layout := &Layout{
		root:        root,
		focusedPane: paneA,
		bounds:      bounds,
	}
	layout.Recalculate()

	t.Run("Navigate right from A to B", func(t *testing.T) {
		layout.SetFocusedPane(paneA)
		err := layout.NavigateRight()
		require.NoError(t, err)
		assert.Equal(t, paneB, layout.FocusedPane())
	})

	t.Run("Navigate down from A to C", func(t *testing.T) {
		layout.SetFocusedPane(paneA)
		err := layout.NavigateDown()
		require.NoError(t, err)
		assert.Equal(t, paneC, layout.FocusedPane())
	})

	t.Run("Navigate left from B to A", func(t *testing.T) {
		layout.SetFocusedPane(paneB)
		err := layout.NavigateLeft()
		require.NoError(t, err)
		assert.Equal(t, paneA, layout.FocusedPane())
	})

	t.Run("Navigate up from D to B", func(t *testing.T) {
		layout.SetFocusedPane(paneD)
		err := layout.NavigateUp()
		require.NoError(t, err)
		assert.Equal(t, paneB, layout.FocusedPane())
	})

	t.Run("No target when at edge", func(t *testing.T) {
		layout.SetFocusedPane(paneA)
		err := layout.NavigateLeft()
		assert.ErrorIs(t, err, ErrNoNavigationTarget)

		err = layout.NavigateUp()
		assert.ErrorIs(t, err, ErrNoNavigationTarget)
	})
}

func TestLayout_Resize(t *testing.T) {
	pane := &mockPane{id: "initial"}
	bounds := Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 100}
	layout := NewLayout(pane, bounds)
	factory := &mockPaneFactory{}

	// Create a horizontal split
	_, _ = layout.SplitHorizontal(factory)

	// Initial ratio is 0.5, left pane has width 50
	assert.Equal(t, 0.5, layout.Root().Ratio())

	t.Run("Grow horizontally", func(t *testing.T) {
		// Focus the left pane and grow it
		layout.SetFocusedPane(pane)
		err := layout.ResizeGrow(true, 10)
		require.NoError(t, err)
		// Ratio should increase (left pane gets bigger)
		assert.Greater(t, layout.Root().Ratio(), 0.5)
	})

	t.Run("Shrink horizontally", func(t *testing.T) {
		layout.Root().SetRatio(0.5)
		layout.SetFocusedPane(pane)
		err := layout.ResizeShrink(true, 10)
		require.NoError(t, err)
		assert.Less(t, layout.Root().Ratio(), 0.5)
	})
}

func TestLayout_FindPaneAt(t *testing.T) {
	paneA := &mockPane{id: "A"}
	paneB := &mockPane{id: "B"}

	nodeA := NewLeafNode(paneA)
	nodeB := NewLeafNode(paneB)
	root := NewSplitNode(NodeTypeHSplit, nodeA, nodeB, 0.5)

	bounds := Rectangle{X0: 0, Y0: 0, X1: 100, Y1: 50}

	layout := &Layout{
		root:        root,
		focusedPane: paneA,
		bounds:      bounds,
	}
	layout.Recalculate()

	// A is at 0-50, B is at 50-100
	assert.Equal(t, paneA, layout.FindPaneAt(25, 25))
	assert.Equal(t, paneB, layout.FindPaneAt(75, 25))
	assert.Nil(t, layout.FindPaneAt(150, 25))
}

func TestLayout_Validate(t *testing.T) {
	t.Run("Valid layout", func(t *testing.T) {
		pane := &mockPane{id: "test"}
		bounds := Rectangle{X0: 0, Y0: 0, X1: 80, Y1: 24}
		layout := NewLayout(pane, bounds)

		err := layout.Validate()
		assert.NoError(t, err)
	})

	t.Run("Valid split layout", func(t *testing.T) {
		pane := &mockPane{id: "test"}
		bounds := Rectangle{X0: 0, Y0: 0, X1: 80, Y1: 24}
		layout := NewLayout(pane, bounds)
		factory := &mockPaneFactory{}
		_, _ = layout.SplitHorizontal(factory)

		err := layout.Validate()
		assert.NoError(t, err)
	})
}

func TestLayout_AllPanes(t *testing.T) {
	pane := &mockPane{id: "initial"}
	bounds := Rectangle{X0: 0, Y0: 0, X1: 80, Y1: 24}
	layout := NewLayout(pane, bounds)
	factory := &mockPaneFactory{}

	panes := layout.AllPanes()
	assert.Len(t, panes, 1)
	assert.Equal(t, pane, panes[0])

	newPane1, _ := layout.SplitHorizontal(factory)
	newPane2, _ := layout.SplitVertical(factory)

	panes = layout.AllPanes()
	assert.Len(t, panes, 3)
	assert.Contains(t, panes, pane)
	assert.Contains(t, panes, newPane1)
	assert.Contains(t, panes, newPane2)
}
