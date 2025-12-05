package scrollback

import (
	"sync"
	"time"
)

// Line represents a single line of terminal output.
type Line struct {
	Content   string
	Timestamp time.Time
}

// Buffer is a ring buffer that stores terminal output history.
type Buffer struct {
	mu       sync.RWMutex
	lines    []Line
	capacity int
	head     int
	tail     int
	count    int
}

// NewBuffer creates a new scrollback buffer with the given capacity.
func NewBuffer(capacity int) *Buffer {
	if capacity < 1 {
		capacity = 1
	}

	return &Buffer{
		lines:    make([]Line, capacity),
		capacity: capacity,
		head:     0,
		tail:     0,
		count:    0,
	}
}

// Append adds a new line to the buffer.
// If the buffer is full, the oldest line is overwritten.
func (b *Buffer) Append(line Line) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if line.Timestamp.IsZero() {
		line.Timestamp = time.Now()
	}

	b.lines[b.tail] = line
	b.tail = (b.tail + 1) % b.capacity

	if b.count < b.capacity {
		b.count++
	} else {
		b.head = (b.head + 1) % b.capacity
	}
}

// AppendString is a convenience method to append a string as a line.
func (b *Buffer) AppendString(content string) {
	b.Append(Line{
		Content:   content,
		Timestamp: time.Now(),
	})
}

// GetRange returns lines in the specified range.
// Returns lines from start (inclusive) to end (exclusive).
// Indices are logical (0 = oldest line in buffer).
func (b *Buffer) GetRange(start, end int) []Line {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if start < 0 {
		start = 0
	}
	if end > b.count {
		end = b.count
	}
	if start >= end {
		return nil
	}

	result := make([]Line, end-start)
	for i := start; i < end; i++ {
		physicalIdx := (b.head + i) % b.capacity
		result[i-start] = b.lines[physicalIdx]
	}

	return result
}

// Get returns a single line by logical index.
func (b *Buffer) Get(index int) (Line, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if index < 0 || index >= b.count {
		return Line{}, false
	}

	physicalIdx := (b.head + index) % b.capacity
	return b.lines[physicalIdx], true
}

// Len returns the current number of lines in the buffer.
func (b *Buffer) Len() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.count
}

// Capacity returns the maximum buffer size.
func (b *Buffer) Capacity() int {
	return b.capacity
}

// Clear removes all lines from the buffer.
func (b *Buffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.head = 0
	b.tail = 0
	b.count = 0
}

// LastN returns the last n lines from the buffer.
func (b *Buffer) LastN(n int) []Line {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if n <= 0 {
		return nil
	}

	if n > b.count {
		n = b.count
	}

	start := b.count - n
	return b.GetRange(start, b.count)
}

// Search finds lines containing the given substring.
// Returns the line indices (logical).
func (b *Buffer) Search(substr string) []int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	var matches []int
	for i := 0; i < b.count; i++ {
		physicalIdx := (b.head + i) % b.capacity
		if containsSubstring(b.lines[physicalIdx].Content, substr) {
			matches = append(matches, i)
		}
	}

	return matches
}

// containsSubstring checks if haystack contains needle.
func containsSubstring(haystack, needle string) bool {
	if len(needle) == 0 {
		return true
	}
	if len(needle) > len(haystack) {
		return false
	}

	for i := 0; i <= len(haystack)-len(needle); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}

	return false
}
