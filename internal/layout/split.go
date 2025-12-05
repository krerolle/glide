package layout

import (
	"errors"
)

var (
	// ErrNoFocusedPane is returned when there is no focused pane.
	ErrNoFocusedPane = errors.New("no focused pane")
	// ErrPaneNotFound is returned when a pane is not found.
	ErrPaneNotFound = errors.New("pane not found")
	// ErrCannotCloseLast is returned when trying to close the last pane.
	ErrCannotCloseLast = errors.New("cannot close the last pane")
	// ErrNoNavigationTarget is returned when there is no valid navigation target.
	ErrNoNavigationTarget = errors.New("no navigation target")
	// ErrInvalidResize is returned when resize delta is invalid.
	ErrInvalidResize = errors.New("invalid resize delta")
)

// PaneFactory creates new panes.
type PaneFactory interface {
	CreatePane() (PaneInfo, error)
}

// SplitHorizontal splits the focused pane horizontally (left/right).
// Returns the new pane created on the right side.
func (l *Layout) SplitHorizontal(factory PaneFactory) (PaneInfo, error) {
	return l.split(factory, NodeTypeHSplit)
}

// SplitVertical splits the focused pane vertically (top/bottom).
// Returns the new pane created on the bottom side.
func (l *Layout) SplitVertical(factory PaneFactory) (PaneInfo, error) {
	return l.split(factory, NodeTypeVSplit)
}

func (l *Layout) split(factory PaneFactory, splitType NodeType) (PaneInfo, error) {
	if l.focusedPane == nil {
		return nil, ErrNoFocusedPane
	}

	// Find the node containing the focused pane
	node := l.FindNode(l.focusedPane)
	if node == nil {
		return nil, ErrPaneNotFound
	}

	// Save original parent before creating split (which modifies node.parent)
	originalParent := node.parent

	// Create a new pane
	newPane, err := factory.CreatePane()
	if err != nil {
		return nil, err
	}

	// Create new leaf for the new pane
	newLeaf := NewLeafNode(newPane)

	// Create a split node with the original leaf on the left/top
	// and the new leaf on the right/bottom
	splitNode := NewSplitNode(splitType, node, newLeaf, 0.5)

	// Replace the original node in the tree
	if originalParent == nil {
		// Splitting the root
		l.root = splitNode
	} else {
		if originalParent.left == node {
			originalParent.left = splitNode
		} else {
			originalParent.right = splitNode
		}
		splitNode.parent = originalParent
	}

	// Recalculate bounds
	l.Recalculate()

	// Focus the new pane
	l.focusedPane = newPane

	return newPane, nil
}

// ClosePane closes a pane and reorganizes the layout.
func (l *Layout) ClosePane(pane PaneInfo) error {
	if pane == nil {
		return ErrPaneNotFound
	}

	// Find the node containing the pane
	node := l.FindNode(pane)
	if node == nil {
		return ErrPaneNotFound
	}

	// Cannot close the last pane
	if node.IsRoot() {
		return ErrCannotCloseLast
	}

	// Get sibling and parent
	sibling := node.Sibling()
	parent := node.parent

	// Replace parent with sibling
	if parent.IsRoot() {
		// Parent is root, sibling becomes new root
		l.root = sibling
		sibling.parent = nil
	} else {
		grandparent := parent.parent
		if grandparent.left == parent {
			grandparent.left = sibling
		} else {
			grandparent.right = sibling
		}
		sibling.parent = grandparent
	}

	// If the closed pane was focused, focus the sibling or its first leaf
	if l.focusedPane != nil && l.focusedPane.ID() == pane.ID() {
		leaves := sibling.AllLeaves()
		if len(leaves) > 0 && leaves[0].pane != nil {
			l.focusedPane = leaves[0].pane
		}
	}

	// Recalculate bounds
	l.Recalculate()

	return nil
}

// NavigateLeft moves focus to the pane on the left.
func (l *Layout) NavigateLeft() error {
	return l.navigate(func(current, candidate Rectangle) bool {
		// Candidate is to the left of current
		return candidate.X1 <= current.X0
	}, func(current, candidate Rectangle) int {
		// Prefer candidates that overlap vertically and are closest
		return (current.X0 - candidate.X1) + abs(centerY(current)-centerY(candidate))
	})
}

// NavigateRight moves focus to the pane on the right.
func (l *Layout) NavigateRight() error {
	return l.navigate(func(current, candidate Rectangle) bool {
		// Candidate is to the right of current
		return candidate.X0 >= current.X1
	}, func(current, candidate Rectangle) int {
		// Prefer candidates that overlap vertically and are closest
		return (candidate.X0 - current.X1) + abs(centerY(current)-centerY(candidate))
	})
}

// NavigateUp moves focus to the pane above.
func (l *Layout) NavigateUp() error {
	return l.navigate(func(current, candidate Rectangle) bool {
		// Candidate is above current
		return candidate.Y1 <= current.Y0
	}, func(current, candidate Rectangle) int {
		// Prefer candidates that overlap horizontally and are closest
		return (current.Y0 - candidate.Y1) + abs(centerX(current)-centerX(candidate))
	})
}

// NavigateDown moves focus to the pane below.
func (l *Layout) NavigateDown() error {
	return l.navigate(func(current, candidate Rectangle) bool {
		// Candidate is below current
		return candidate.Y0 >= current.Y1
	}, func(current, candidate Rectangle) int {
		// Prefer candidates that overlap horizontally and are closest
		return (candidate.Y0 - current.Y1) + abs(centerX(current)-centerX(candidate))
	})
}

type directionFilter func(current, candidate Rectangle) bool
type distanceFunc func(current, candidate Rectangle) int

func (l *Layout) navigate(filter directionFilter, distance distanceFunc) error {
	if l.focusedPane == nil {
		return ErrNoFocusedPane
	}

	currentNode := l.FindNode(l.focusedPane)
	if currentNode == nil {
		return ErrPaneNotFound
	}

	currentBounds := currentNode.bounds

	// Find all candidate panes
	var bestPane PaneInfo
	bestDistance := int(^uint(0) >> 1) // max int

	leaves := l.root.AllLeaves()
	for _, leaf := range leaves {
		if leaf.pane == nil || leaf.pane.ID() == l.focusedPane.ID() {
			continue
		}
		if !filter(currentBounds, leaf.bounds) {
			continue
		}
		d := distance(currentBounds, leaf.bounds)
		if d < bestDistance {
			bestDistance = d
			bestPane = leaf.pane
		}
	}

	if bestPane == nil {
		return ErrNoNavigationTarget
	}

	l.focusedPane = bestPane
	return nil
}

// ResizePane resizes a pane by adjusting its parent's split ratio.
// deltaX is for horizontal resize, deltaY is for vertical resize.
// The delta is in screen units (columns/rows).
func (l *Layout) ResizePane(pane PaneInfo, deltaX, deltaY int) error {
	if pane == nil {
		return ErrPaneNotFound
	}

	node := l.FindNode(pane)
	if node == nil {
		return ErrPaneNotFound
	}

	// Cannot resize the root pane
	if node.IsRoot() {
		return nil
	}

	// Find the appropriate parent to resize
	parent := node.parent

	if deltaX != 0 && parent.Type() == NodeTypeHSplit {
		l.adjustRatio(parent, node, deltaX)
	}

	if deltaY != 0 && parent.Type() == NodeTypeVSplit {
		l.adjustRatio(parent, node, deltaY)
	}

	// If parent type doesn't match, try grandparent
	if parent.parent != nil {
		grandparent := parent.parent
		if deltaX != 0 && grandparent.Type() == NodeTypeHSplit {
			l.adjustRatio(grandparent, parent, deltaX)
		}
		if deltaY != 0 && grandparent.Type() == NodeTypeVSplit {
			l.adjustRatio(grandparent, parent, deltaY)
		}
	}

	l.Recalculate()
	return nil
}

func (l *Layout) adjustRatio(split *Node, child *Node, delta int) {
	// Calculate delta as a ratio change
	var totalSize int
	if split.Type() == NodeTypeHSplit {
		totalSize = split.bounds.Width()
	} else {
		totalSize = split.bounds.Height()
	}

	if totalSize <= 0 {
		return
	}

	ratioChange := float64(delta) / float64(totalSize)

	// If child is on the left/top, growing it increases the ratio
	// If child is on the right/bottom, growing it decreases the ratio
	if split.left == child || (split.left != nil && split.left.FindLeaf(child.pane) != nil) {
		split.SetRatio(split.ratio + ratioChange)
	} else {
		split.SetRatio(split.ratio - ratioChange)
	}
}

// ResizeGrow increases the focused pane size.
func (l *Layout) ResizeGrow(horizontal bool, delta int) error {
	if l.focusedPane == nil {
		return ErrNoFocusedPane
	}
	if horizontal {
		return l.ResizePane(l.focusedPane, delta, 0)
	}
	return l.ResizePane(l.focusedPane, 0, delta)
}

// ResizeShrink decreases the focused pane size.
func (l *Layout) ResizeShrink(horizontal bool, delta int) error {
	if l.focusedPane == nil {
		return ErrNoFocusedPane
	}
	if horizontal {
		return l.ResizePane(l.focusedPane, -delta, 0)
	}
	return l.ResizePane(l.focusedPane, 0, -delta)
}

// Helper functions

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func centerX(r Rectangle) int {
	return (r.X0 + r.X1) / 2
}

func centerY(r Rectangle) int {
	return (r.Y0 + r.Y1) / 2
}
