package scrollback

import "sync"

// Viewport represents the visible portion of a scrollback buffer.
type Viewport struct {
	mu           sync.RWMutex
	buffer       *Buffer
	topLine      int
	height       int
	scrollOffset int
}

// NewViewport creates a new viewport for the given buffer.
// The viewport starts at the bottom of the buffer.
func NewViewport(buffer *Buffer, height int) *Viewport {
	if height < 1 {
		height = 1
	}

	v := &Viewport{
		buffer:       buffer,
		topLine:      0,
		height:       height,
		scrollOffset: 0,
	}

	v.jumpToBottom()
	return v
}

// TopLine returns the index of the first visible line.
func (v *Viewport) TopLine() int {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.topLine
}

// SetTopLine sets the first visible line.
func (v *Viewport) SetTopLine(line int) {
	v.mu.Lock()
	defer v.mu.Unlock()

	bufLen := v.buffer.Len()
	if line < 0 {
		line = 0
	}

	maxTop := bufLen - v.height
	if maxTop < 0 {
		maxTop = 0
	}
	if line > maxTop {
		line = maxTop
	}

	v.topLine = line
	v.updateScrollOffset()
}

// Height returns the number of visible lines.
func (v *Viewport) Height() int {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.height
}

// SetHeight sets the viewport height.
func (v *Viewport) SetHeight(height int) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if height < 1 {
		height = 1
	}

	wasAtBottom := v.atBottom()
	v.height = height

	if wasAtBottom {
		v.jumpToBottom()
	} else {
		v.updateScrollOffset()
	}
}

// ScrollOffset returns lines scrolled from bottom.
func (v *Viewport) ScrollOffset() int {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.scrollOffset
}

// AtBottom returns whether viewing the latest output.
func (v *Viewport) AtBottom() bool {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.atBottom()
}

// atBottom is the internal non-locking version.
func (v *Viewport) atBottom() bool {
	bufLen := v.buffer.Len()
	if bufLen <= v.height {
		return true
	}
	return v.topLine >= bufLen-v.height
}

// ScrollUp scrolls the viewport up by n lines.
func (v *Viewport) ScrollUp(n int) {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.topLine -= n
	if v.topLine < 0 {
		v.topLine = 0
	}

	v.updateScrollOffset()
}

// ScrollDown scrolls the viewport down by n lines.
func (v *Viewport) ScrollDown(n int) {
	v.mu.Lock()
	defer v.mu.Unlock()

	bufLen := v.buffer.Len()
	maxTop := bufLen - v.height
	if maxTop < 0 {
		maxTop = 0
	}

	v.topLine += n
	if v.topLine > maxTop {
		v.topLine = maxTop
	}

	v.updateScrollOffset()
}

// JumpToBottom scrolls to the latest output.
func (v *Viewport) JumpToBottom() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.jumpToBottom()
}

// jumpToBottom is the internal non-locking version.
func (v *Viewport) jumpToBottom() {
	bufLen := v.buffer.Len()
	maxTop := bufLen - v.height
	if maxTop < 0 {
		maxTop = 0
	}

	v.topLine = maxTop
	v.scrollOffset = 0
}

// JumpToTop scrolls to the oldest output.
func (v *Viewport) JumpToTop() {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.topLine = 0
	v.updateScrollOffset()
}

// updateScrollOffset calculates the scroll offset from bottom.
func (v *Viewport) updateScrollOffset() {
	bufLen := v.buffer.Len()
	if bufLen <= v.height {
		v.scrollOffset = 0
		return
	}

	bottomLine := bufLen - v.height
	v.scrollOffset = bottomLine - v.topLine
}

// VisibleLines returns the lines currently in the viewport.
func (v *Viewport) VisibleLines() []Line {
	v.mu.RLock()
	defer v.mu.RUnlock()

	end := v.topLine + v.height
	bufLen := v.buffer.Len()
	if end > bufLen {
		end = bufLen
	}

	return v.buffer.GetRange(v.topLine, end)
}

// ScrollPageUp scrolls up by one page (viewport height).
func (v *Viewport) ScrollPageUp() {
	v.ScrollUp(v.Height())
}

// ScrollPageDown scrolls down by one page (viewport height).
func (v *Viewport) ScrollPageDown() {
	v.ScrollDown(v.Height())
}

// ScrollHalfPageUp scrolls up by half a page.
func (v *Viewport) ScrollHalfPageUp() {
	v.ScrollUp(v.Height() / 2)
}

// ScrollHalfPageDown scrolls down by half a page.
func (v *Viewport) ScrollHalfPageDown() {
	v.ScrollDown(v.Height() / 2)
}

// EnsureVisible ensures a given line is visible in the viewport.
// If scrollOff > 0, maintains that many lines of context above/below.
func (v *Viewport) EnsureVisible(line int, scrollOff int) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if scrollOff < 0 {
		scrollOff = 0
	}

	if line < v.topLine+scrollOff {
		v.topLine = line - scrollOff
		if v.topLine < 0 {
			v.topLine = 0
		}
	} else if line >= v.topLine+v.height-scrollOff {
		v.topLine = line - v.height + scrollOff + 1
		bufLen := v.buffer.Len()
		maxTop := bufLen - v.height
		if maxTop < 0 {
			maxTop = 0
		}
		if v.topLine > maxTop {
			v.topLine = maxTop
		}
	}

	v.updateScrollOffset()
}

// Follow ensures new content is visible when at bottom.
// Call this after appending to the buffer.
func (v *Viewport) Follow() {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.scrollOffset == 0 {
		v.jumpToBottom()
	}
}
