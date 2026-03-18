package logs

import (
	"testing"
)

func TestRingBuffer_Basic(t *testing.T) {
	rb := NewRingBuffer(5)

	if rb.Len() != 0 {
		t.Errorf("expected len 0, got %d", rb.Len())
	}

	rb.Append("line1")
	rb.Append("line2")
	rb.Append("line3")

	if rb.Len() != 3 {
		t.Errorf("expected len 3, got %d", rb.Len())
	}

	lines := rb.Lines()
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
	if lines[0].Text != "line1" {
		t.Errorf("expected line1, got %s", lines[0].Text)
	}
	if lines[2].Text != "line3" {
		t.Errorf("expected line3, got %s", lines[2].Text)
	}
}

func TestRingBuffer_Wrap(t *testing.T) {
	rb := NewRingBuffer(3)

	rb.Append("line1")
	rb.Append("line2")
	rb.Append("line3")
	rb.Append("line4") // wraps, evicts line1
	rb.Append("line5") // evicts line2

	if rb.Len() != 3 {
		t.Errorf("expected len 3, got %d", rb.Len())
	}

	lines := rb.Lines()
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}

	// Should have line3, line4, line5 in order
	expected := []string{"line3", "line4", "line5"}
	for i, exp := range expected {
		if lines[i].Text != exp {
			t.Errorf("line %d: expected %s, got %s", i, exp, lines[i].Text)
		}
	}
}

func TestRingBuffer_Tail(t *testing.T) {
	rb := NewRingBuffer(5)

	rb.Append("line1")
	rb.Append("line2")
	rb.Append("line3")
	rb.Append("line4")
	rb.Append("line5")

	tail := rb.Tail(2)
	if len(tail) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(tail))
	}
	if tail[0].Text != "line4" {
		t.Errorf("expected line4, got %s", tail[0].Text)
	}
	if tail[1].Text != "line5" {
		t.Errorf("expected line5, got %s", tail[1].Text)
	}
}

func TestRingBuffer_TailWrapped(t *testing.T) {
	rb := NewRingBuffer(3)

	rb.Append("line1")
	rb.Append("line2")
	rb.Append("line3")
	rb.Append("line4") // wraps

	tail := rb.Tail(2)
	if len(tail) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(tail))
	}
	if tail[0].Text != "line3" {
		t.Errorf("expected line3, got %s", tail[0].Text)
	}
	if tail[1].Text != "line4" {
		t.Errorf("expected line4, got %s", tail[1].Text)
	}
}

func TestRingBuffer_TailMoreThanLen(t *testing.T) {
	rb := NewRingBuffer(5)
	rb.Append("line1")
	rb.Append("line2")

	tail := rb.Tail(10)
	if len(tail) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(tail))
	}
}

func TestRingBuffer_Clear(t *testing.T) {
	rb := NewRingBuffer(5)
	rb.Append("line1")
	rb.Append("line2")
	rb.Clear()

	if rb.Len() != 0 {
		t.Errorf("expected len 0 after clear, got %d", rb.Len())
	}
}
