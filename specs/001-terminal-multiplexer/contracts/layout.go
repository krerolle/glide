package contracts

// Layout Interfaces
// =================

// NodeType represents the type of layout node.
type NodeType int

const (
	NodeTypeLeaf NodeType = iota
	NodeTypeHSplit
	NodeTypeVSplit
)

// Rectangle represents screen bounds.
type Rectangle struct {
	X0, Y0, X1, Y1 int
}

// LayoutNode represents a node in the layout tree.
type LayoutNode interface {
	// Type returns the node type.
	Type() NodeType

	// Ratio returns the split ratio (0.0-1.0).
	Ratio() float64

	// SetRatio sets the split ratio.
	SetRatio(ratio float64)

	// Parent returns the parent node.
	Parent() LayoutNode

	// Left returns the left/top child.
	Left() LayoutNode

	// Right returns the right/bottom child.
	Right() LayoutNode

	// Pane returns the pane (for leaf nodes).
	Pane() Pane

	// Bounds returns the calculated screen bounds.
	Bounds() Rectangle

	// SetBounds sets the screen bounds.
	SetBounds(bounds Rectangle)

	// IsLeaf returns whether this is a leaf node.
	IsLeaf() bool
}

// Layout manages the hierarchical pane arrangement.
type Layout interface {
	// Root returns the root node.
	Root() LayoutNode

	// FocusedPane returns the currently focused pane.
	FocusedPane() Pane

	// SetFocusedPane sets the focused pane.
	SetFocusedPane(pane Pane)

	// SplitHorizontal splits the focused pane horizontally.
	SplitHorizontal() (Pane, error)

	// SplitVertical splits the focused pane vertically.
	SplitVertical() (Pane, error)

	// ClosePane closes a pane and reorganizes layout.
	ClosePane(pane Pane) error

	// NavigateLeft moves focus to the pane on the left.
	NavigateLeft() error

	// NavigateRight moves focus to the pane on the right.
	NavigateRight() error

	// NavigateUp moves focus to the pane above.
	NavigateUp() error

	// NavigateDown moves focus to the pane below.
	NavigateDown() error

	// ResizePane resizes a pane by delta.
	ResizePane(pane Pane, deltaX, deltaY int) error

	// Recalculate recalculates all bounds from root.
	Recalculate(totalBounds Rectangle)

	// ToSnapshot creates a serializable snapshot.
	ToSnapshot() LayoutSnapshot

	// FromSnapshot restores layout from a snapshot.
	FromSnapshot(snapshot LayoutSnapshot, spawner PTYSpawner) error

	// AllPanes returns all panes in the layout.
	AllPanes() []Pane
}
