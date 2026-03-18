package logs

import (
	"sync"
	"time"
)

// Line represents a single log line
type Line struct {
	Text      string
	Timestamp time.Time
}

// RingBuffer is a thread-safe circular buffer for log lines
type RingBuffer struct {
	mu       sync.RWMutex
	lines    []Line
	capacity int
	head     int  // next write position
	full     bool // whether we've wrapped around
}

// NewRingBuffer creates a new ring buffer with the given capacity
func NewRingBuffer(capacity int) *RingBuffer {
	return &RingBuffer{
		lines:    make([]Line, capacity),
		capacity: capacity,
	}
}

// Append adds a line to the buffer
func (rb *RingBuffer) Append(text string) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	rb.lines[rb.head] = Line{
		Text:      text,
		Timestamp: time.Now(),
	}
	rb.head = (rb.head + 1) % rb.capacity
	if rb.head == 0 {
		rb.full = true
	}
}

// Len returns the number of lines in the buffer
func (rb *RingBuffer) Len() int {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	if rb.full {
		return rb.capacity
	}
	return rb.head
}

// Lines returns all lines in order (oldest to newest)
func (rb *RingBuffer) Lines() []Line {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	if !rb.full {
		// Haven't wrapped yet, just return what we have
		result := make([]Line, rb.head)
		copy(result, rb.lines[:rb.head])
		return result
	}

	// We've wrapped, need to reorder
	result := make([]Line, rb.capacity)
	// Copy from head to end
	copy(result, rb.lines[rb.head:])
	// Copy from start to head
	copy(result[rb.capacity-rb.head:], rb.lines[:rb.head])
	return result
}

// Tail returns the last n lines (or all if n > Len)
func (rb *RingBuffer) Tail(n int) []Line {
	rb.mu.RLock()
	defer rb.mu.RUnlock()

	total := rb.head
	if rb.full {
		total = rb.capacity
	}

	if n > total {
		n = total
	}
	if n == 0 {
		return nil
	}

	result := make([]Line, n)

	if !rb.full {
		// Simple case: copy last n from beginning
		copy(result, rb.lines[rb.head-n:rb.head])
		return result
	}

	// Wrapped case: figure out start position
	// head points to next write (oldest), so newest is at head-1 (mod capacity)
	// we want the last n lines ending at head-1

	end := rb.head // exclusive end (actually start of oldest)
	start := (end - n + rb.capacity) % rb.capacity

	if start < end {
		// Contiguous
		copy(result, rb.lines[start:end])
	} else {
		// Wraps around
		firstPart := rb.capacity - start
		copy(result, rb.lines[start:])
		copy(result[firstPart:], rb.lines[:end])
	}

	return result
}

// Clear empties the buffer
func (rb *RingBuffer) Clear() {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	rb.head = 0
	rb.full = false
}
