package layout

import (
	"fmt"
)

// NodeType represents the type of layout node.
type NodeType int

const (
	// NodeTypeLeaf is a leaf node containing a pane.
	NodeTypeLeaf NodeType = iota
	// NodeTypeHSplit is a horizontal split (left/right children).
	NodeTypeHSplit
	// NodeTypeVSplit is a vertical split (top/bottom children).
	NodeTypeVSplit
)

// String returns the string representation of NodeType.
func (t NodeType) String() string {
	switch t {
	case NodeTypeLeaf:
		return "leaf"
	case NodeTypeHSplit:
		return "hsplit"
	case NodeTypeVSplit:
		return "vsplit"
	default:
		return "unknown"
	}
}

// Rectangle represents screen bounds.
type Rectangle struct {
	X0, Y0, X1, Y1 int
}

// Width returns the width of the rectangle.
func (r Rectangle) Width() int {
	return r.X1 - r.X0
}

// Height returns the height of the rectangle.
func (r Rectangle) Height() int {
	return r.Y1 - r.Y0
}

// IsEmpty returns true if the rectangle has no area.
func (r Rectangle) IsEmpty() bool {
	return r.Width() <= 0 || r.Height() <= 0
}

// Contains returns true if the point is within the rectangle.
func (r Rectangle) Contains(x, y int) bool {
	return x >= r.X0 && x < r.X1 && y >= r.Y0 && y < r.Y1
}

// PaneInfo provides pane information for layout nodes.
// This interface decouples layout from the pane implementation.
type PaneInfo interface {
	ID() string
	CWD() string
}

// Node represents a node in the layout binary tree.
type Node struct {
	nodeType NodeType
	ratio    float64
	parent   *Node
	left     *Node
	right    *Node
	pane     PaneInfo
	bounds   Rectangle
}

// NewLeafNode creates a new leaf node containing a pane.
func NewLeafNode(pane PaneInfo) *Node {
	return &Node{
		nodeType: NodeTypeLeaf,
		ratio:    0.5,
		pane:     pane,
	}
}

// NewSplitNode creates a new split node.
func NewSplitNode(nodeType NodeType, left, right *Node, ratio float64) *Node {
	if nodeType == NodeTypeLeaf {
		panic("cannot create split node with leaf type")
	}
	if ratio <= 0 || ratio >= 1 {
		ratio = 0.5
	}
	node := &Node{
		nodeType: nodeType,
		ratio:    ratio,
		left:     left,
		right:    right,
	}
	if left != nil {
		left.parent = node
	}
	if right != nil {
		right.parent = node
	}
	return node
}

// Type returns the node type.
func (n *Node) Type() NodeType {
	return n.nodeType
}

// Ratio returns the split ratio (0.0-1.0).
func (n *Node) Ratio() float64 {
	return n.ratio
}

// SetRatio sets the split ratio.
func (n *Node) SetRatio(ratio float64) {
	if ratio <= 0 {
		ratio = 0.1
	}
	if ratio >= 1 {
		ratio = 0.9
	}
	n.ratio = ratio
}

// Parent returns the parent node.
func (n *Node) Parent() *Node {
	return n.parent
}

// Left returns the left/top child.
func (n *Node) Left() *Node {
	return n.left
}

// Right returns the right/bottom child.
func (n *Node) Right() *Node {
	return n.right
}

// Pane returns the pane (for leaf nodes).
func (n *Node) Pane() PaneInfo {
	return n.pane
}

// SetPane sets the pane for a leaf node.
func (n *Node) SetPane(pane PaneInfo) {
	n.pane = pane
}

// Bounds returns the calculated screen bounds.
func (n *Node) Bounds() Rectangle {
	return n.bounds
}

// SetBounds sets the screen bounds.
func (n *Node) SetBounds(bounds Rectangle) {
	n.bounds = bounds
}

// IsLeaf returns whether this is a leaf node.
func (n *Node) IsLeaf() bool {
	return n.nodeType == NodeTypeLeaf
}

// IsRoot returns whether this is the root node.
func (n *Node) IsRoot() bool {
	return n.parent == nil
}

// Sibling returns the sibling node (other child of parent).
func (n *Node) Sibling() *Node {
	if n.parent == nil {
		return nil
	}
	if n.parent.left == n {
		return n.parent.right
	}
	return n.parent.left
}

// FindLeaf finds a leaf node containing the given pane.
func (n *Node) FindLeaf(pane PaneInfo) *Node {
	if n == nil {
		return nil
	}
	if n.IsLeaf() {
		if n.pane != nil && pane != nil && n.pane.ID() == pane.ID() {
			return n
		}
		return nil
	}
	if found := n.left.FindLeaf(pane); found != nil {
		return found
	}
	return n.right.FindLeaf(pane)
}

// FindLeafByID finds a leaf node by pane ID.
func (n *Node) FindLeafByID(id string) *Node {
	if n == nil {
		return nil
	}
	if n.IsLeaf() {
		if n.pane != nil && n.pane.ID() == id {
			return n
		}
		return nil
	}
	if found := n.left.FindLeafByID(id); found != nil {
		return found
	}
	return n.right.FindLeafByID(id)
}

// AllLeaves returns all leaf nodes in the tree.
func (n *Node) AllLeaves() []*Node {
	if n == nil {
		return nil
	}
	if n.IsLeaf() {
		return []*Node{n}
	}
	leaves := n.left.AllLeaves()
	return append(leaves, n.right.AllLeaves()...)
}

// CalculateBounds recursively calculates bounds for all nodes.
func (n *Node) CalculateBounds(bounds Rectangle) {
	if n == nil {
		return
	}
	n.bounds = bounds

	if n.IsLeaf() {
		return
	}

	switch n.nodeType {
	case NodeTypeHSplit:
		splitX := bounds.X0 + int(float64(bounds.Width())*n.ratio)
		n.left.CalculateBounds(Rectangle{
			X0: bounds.X0,
			Y0: bounds.Y0,
			X1: splitX,
			Y1: bounds.Y1,
		})
		n.right.CalculateBounds(Rectangle{
			X0: splitX,
			Y0: bounds.Y0,
			X1: bounds.X1,
			Y1: bounds.Y1,
		})
	case NodeTypeVSplit:
		splitY := bounds.Y0 + int(float64(bounds.Height())*n.ratio)
		n.left.CalculateBounds(Rectangle{
			X0: bounds.X0,
			Y0: bounds.Y0,
			X1: bounds.X1,
			Y1: splitY,
		})
		n.right.CalculateBounds(Rectangle{
			X0: bounds.X0,
			Y0: splitY,
			X1: bounds.X1,
			Y1: bounds.Y1,
		})
	}
}

// Layout manages the hierarchical pane arrangement.
type Layout struct {
	root        *Node
	focusedPane PaneInfo
	bounds      Rectangle
}

// NewLayout creates a new layout with an initial pane.
func NewLayout(initialPane PaneInfo, bounds Rectangle) *Layout {
	layout := &Layout{
		root:        NewLeafNode(initialPane),
		focusedPane: initialPane,
		bounds:      bounds,
	}
	layout.Recalculate()
	return layout
}

// Root returns the root node.
func (l *Layout) Root() *Node {
	return l.root
}

// SetRoot sets the root node.
func (l *Layout) SetRoot(root *Node) {
	l.root = root
	if root != nil {
		root.parent = nil
	}
}

// FocusedPane returns the currently focused pane.
func (l *Layout) FocusedPane() PaneInfo {
	return l.focusedPane
}

// SetFocusedPane sets the focused pane.
func (l *Layout) SetFocusedPane(pane PaneInfo) {
	l.focusedPane = pane
}

// Bounds returns the total layout bounds.
func (l *Layout) Bounds() Rectangle {
	return l.bounds
}

// SetBounds sets the total layout bounds.
func (l *Layout) SetBounds(bounds Rectangle) {
	l.bounds = bounds
}

// Recalculate recalculates all bounds from root.
func (l *Layout) Recalculate() {
	if l.root != nil {
		l.root.CalculateBounds(l.bounds)
	}
}

// AllPanes returns all panes in the layout.
func (l *Layout) AllPanes() []PaneInfo {
	leaves := l.root.AllLeaves()
	panes := make([]PaneInfo, 0, len(leaves))
	for _, leaf := range leaves {
		if leaf.pane != nil {
			panes = append(panes, leaf.pane)
		}
	}
	return panes
}

// FindNode finds the node containing the given pane.
func (l *Layout) FindNode(pane PaneInfo) *Node {
	if l.root == nil || pane == nil {
		return nil
	}
	return l.root.FindLeaf(pane)
}

// FindNodeByID finds the node containing the pane with the given ID.
func (l *Layout) FindNodeByID(id string) *Node {
	if l.root == nil {
		return nil
	}
	return l.root.FindLeafByID(id)
}

// FindPaneAt finds the pane at the given screen coordinates.
func (l *Layout) FindPaneAt(x, y int) PaneInfo {
	return l.findPaneAtNode(l.root, x, y)
}

func (l *Layout) findPaneAtNode(node *Node, x, y int) PaneInfo {
	if node == nil {
		return nil
	}
	if !node.bounds.Contains(x, y) {
		return nil
	}
	if node.IsLeaf() {
		return node.pane
	}
	if pane := l.findPaneAtNode(node.left, x, y); pane != nil {
		return pane
	}
	return l.findPaneAtNode(node.right, x, y)
}

// PaneCount returns the number of panes in the layout.
func (l *Layout) PaneCount() int {
	return len(l.root.AllLeaves())
}

// Validate checks the layout tree for consistency.
func (l *Layout) Validate() error {
	return l.validateNode(l.root)
}

func (l *Layout) validateNode(node *Node) error {
	if node == nil {
		return nil
	}
	if node.IsLeaf() {
		if node.left != nil || node.right != nil {
			return fmt.Errorf("leaf node has children")
		}
		return nil
	}
	if node.left == nil || node.right == nil {
		return fmt.Errorf("split node missing children")
	}
	if node.left.parent != node || node.right.parent != node {
		return fmt.Errorf("child parent pointer mismatch")
	}
	if node.ratio <= 0 || node.ratio >= 1 {
		return fmt.Errorf("invalid ratio: %f", node.ratio)
	}
	if err := l.validateNode(node.left); err != nil {
		return err
	}
	return l.validateNode(node.right)
}
