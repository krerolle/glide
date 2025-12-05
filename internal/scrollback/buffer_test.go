//go:build tests

package scrollback

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBuffer(t *testing.T) {
	buf := NewBuffer(100)

	assert.Equal(t, 0, buf.Len())
	assert.Equal(t, 100, buf.Capacity())
}

func TestBuffer_Append(t *testing.T) {
	buf := NewBuffer(10)

	buf.AppendString("line 1")
	buf.AppendString("line 2")
	buf.AppendString("line 3")

	assert.Equal(t, 3, buf.Len())

	line, ok := buf.Get(0)
	require.True(t, ok)
	assert.Equal(t, "line 1", line.Content)

	line, ok = buf.Get(2)
	require.True(t, ok)
	assert.Equal(t, "line 3", line.Content)
}

func TestBuffer_RingBehavior(t *testing.T) {
	buf := NewBuffer(3)

	buf.AppendString("a")
	buf.AppendString("b")
	buf.AppendString("c")
	assert.Equal(t, 3, buf.Len())

	buf.AppendString("d")
	assert.Equal(t, 3, buf.Len())

	line, ok := buf.Get(0)
	require.True(t, ok)
	assert.Equal(t, "b", line.Content)

	line, ok = buf.Get(2)
	require.True(t, ok)
	assert.Equal(t, "d", line.Content)
}

func TestBuffer_GetRange(t *testing.T) {
	buf := NewBuffer(10)

	for i := 0; i < 5; i++ {
		buf.AppendString(string(rune('a' + i)))
	}

	lines := buf.GetRange(1, 4)
	require.Len(t, lines, 3)
	assert.Equal(t, "b", lines[0].Content)
	assert.Equal(t, "c", lines[1].Content)
	assert.Equal(t, "d", lines[2].Content)
}

func TestBuffer_GetRange_OutOfBounds(t *testing.T) {
	buf := NewBuffer(10)
	buf.AppendString("a")
	buf.AppendString("b")

	lines := buf.GetRange(-5, 100)
	assert.Len(t, lines, 2)
}

func TestBuffer_GetRange_Empty(t *testing.T) {
	buf := NewBuffer(10)

	lines := buf.GetRange(0, 10)
	assert.Empty(t, lines)
}

func TestBuffer_Get_OutOfBounds(t *testing.T) {
	buf := NewBuffer(10)
	buf.AppendString("a")

	_, ok := buf.Get(-1)
	assert.False(t, ok)

	_, ok = buf.Get(1)
	assert.False(t, ok)
}

func TestBuffer_Clear(t *testing.T) {
	buf := NewBuffer(10)
	buf.AppendString("a")
	buf.AppendString("b")

	buf.Clear()

	assert.Equal(t, 0, buf.Len())
}

func TestBuffer_LastN(t *testing.T) {
	buf := NewBuffer(10)
	for i := 0; i < 5; i++ {
		buf.AppendString(string(rune('a' + i)))
	}

	lines := buf.LastN(3)
	require.Len(t, lines, 3)
	assert.Equal(t, "c", lines[0].Content)
	assert.Equal(t, "d", lines[1].Content)
	assert.Equal(t, "e", lines[2].Content)
}

func TestBuffer_LastN_MoreThanAvailable(t *testing.T) {
	buf := NewBuffer(10)
	buf.AppendString("a")
	buf.AppendString("b")

	lines := buf.LastN(10)
	assert.Len(t, lines, 2)
}

func TestBuffer_Search(t *testing.T) {
	buf := NewBuffer(10)
	buf.AppendString("hello world")
	buf.AppendString("foo bar")
	buf.AppendString("hello again")
	buf.AppendString("baz")

	matches := buf.Search("hello")
	assert.Equal(t, []int{0, 2}, matches)
}

func TestBuffer_Timestamp(t *testing.T) {
	buf := NewBuffer(10)

	before := time.Now()
	buf.AppendString("test")
	after := time.Now()

	line, ok := buf.Get(0)
	require.True(t, ok)

	assert.True(t, line.Timestamp.After(before) || line.Timestamp.Equal(before))
	assert.True(t, line.Timestamp.Before(after) || line.Timestamp.Equal(after))
}

func TestViewport_Basic(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 50; i++ {
		buf.AppendString(string(rune('a' + (i % 26))))
	}

	vp := NewViewport(buf, 10)

	assert.Equal(t, 10, vp.Height())
	assert.True(t, vp.AtBottom())
	assert.Equal(t, 0, vp.ScrollOffset())
}

func TestViewport_ScrollUp(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 50; i++ {
		buf.AppendString(string(rune('a' + (i % 26))))
	}

	vp := NewViewport(buf, 10)

	vp.ScrollUp(5)

	assert.False(t, vp.AtBottom())
	assert.Equal(t, 5, vp.ScrollOffset())
	assert.Equal(t, 35, vp.TopLine())
}

func TestViewport_ScrollDown(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 50; i++ {
		buf.AppendString(string(rune('a' + (i % 26))))
	}

	vp := NewViewport(buf, 10)
	vp.ScrollUp(20)

	vp.ScrollDown(10)

	assert.Equal(t, 10, vp.ScrollOffset())
}

func TestViewport_JumpToBottom(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 50; i++ {
		buf.AppendString(string(rune('a' + (i % 26))))
	}

	vp := NewViewport(buf, 10)
	vp.ScrollUp(30)

	vp.JumpToBottom()

	assert.True(t, vp.AtBottom())
	assert.Equal(t, 0, vp.ScrollOffset())
}

func TestViewport_JumpToTop(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 50; i++ {
		buf.AppendString(string(rune('a' + (i % 26))))
	}

	vp := NewViewport(buf, 10)

	vp.JumpToTop()

	assert.Equal(t, 0, vp.TopLine())
	assert.Equal(t, 40, vp.ScrollOffset())
}

func TestViewport_VisibleLines(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 20; i++ {
		buf.AppendString(string(rune('a' + i)))
	}

	vp := NewViewport(buf, 5)

	lines := vp.VisibleLines()
	require.Len(t, lines, 5)

	assert.Equal(t, "p", lines[0].Content)
	assert.Equal(t, "t", lines[4].Content)
}

func TestViewport_SetHeight(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 50; i++ {
		buf.AppendString(string(rune('a' + (i % 26))))
	}

	vp := NewViewport(buf, 10)
	assert.True(t, vp.AtBottom())

	vp.SetHeight(20)

	assert.True(t, vp.AtBottom())
	assert.Equal(t, 20, vp.Height())
}

func TestViewport_SetHeight_NotAtBottom(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 50; i++ {
		buf.AppendString(string(rune('a' + (i % 26))))
	}

	vp := NewViewport(buf, 10)
	vp.ScrollUp(20)
	topBefore := vp.TopLine()

	vp.SetHeight(15)

	assert.Equal(t, topBefore, vp.TopLine())
}

func TestViewport_Follow(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 20; i++ {
		buf.AppendString(string(rune('a' + i)))
	}

	vp := NewViewport(buf, 10)
	assert.True(t, vp.AtBottom())

	buf.AppendString("new line")
	vp.Follow()

	assert.True(t, vp.AtBottom())

	lines := vp.VisibleLines()
	assert.Equal(t, "new line", lines[len(lines)-1].Content)
}

func TestViewport_Follow_WhenScrolledUp(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 20; i++ {
		buf.AppendString(string(rune('a' + i)))
	}

	vp := NewViewport(buf, 10)
	vp.ScrollUp(5)
	topBefore := vp.TopLine()

	buf.AppendString("new line")
	vp.Follow()

	assert.Equal(t, topBefore, vp.TopLine())
}

func TestViewport_ScrollPageUp(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 50; i++ {
		buf.AppendString(string(rune('a' + (i % 26))))
	}

	vp := NewViewport(buf, 10)

	vp.ScrollPageUp()

	assert.Equal(t, 30, vp.TopLine())
}

func TestViewport_EnsureVisible(t *testing.T) {
	buf := NewBuffer(100)
	for i := 0; i < 50; i++ {
		buf.AppendString(string(rune('a' + (i % 26))))
	}

	vp := NewViewport(buf, 10)

	vp.EnsureVisible(5, 2)

	assert.LessOrEqual(t, vp.TopLine(), 3)
	assert.GreaterOrEqual(t, vp.TopLine()+vp.Height(), 7)
}

func TestViewport_SmallBuffer(t *testing.T) {
	buf := NewBuffer(100)
	buf.AppendString("a")
	buf.AppendString("b")
	buf.AppendString("c")

	vp := NewViewport(buf, 10)

	assert.True(t, vp.AtBottom())
	assert.Equal(t, 0, vp.TopLine())
	assert.Equal(t, 0, vp.ScrollOffset())

	lines := vp.VisibleLines()
	assert.Len(t, lines, 3)
}
