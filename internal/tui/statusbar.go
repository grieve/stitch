package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// StatusBar renders the bottom status bar
type StatusBar struct {
	width     int
	mode      LayoutMode
	current   int
	total     int
	following bool
	message   string // Temporary message (e.g., "Restarting...")
}

// NewStatusBar creates a new status bar
func NewStatusBar() *StatusBar {
	return &StatusBar{}
}

// SetWidth updates the status bar width
func (s *StatusBar) SetWidth(width int) {
	s.width = width
}

// SetMode updates the layout mode display
func (s *StatusBar) SetMode(mode LayoutMode) {
	s.mode = mode
}

// SetCurrent updates the current service index
func (s *StatusBar) SetCurrent(current, total int) {
	s.current = current
	s.total = total
}

// SetFollowing updates the following indicator
func (s *StatusBar) SetFollowing(following bool) {
	s.following = following
}

// SetMessage sets a temporary status message
func (s *StatusBar) SetMessage(msg string) {
	s.message = msg
}

// View renders the status bar
func (s *StatusBar) View() string {
	// Left side: position and mode
	left := fmt.Sprintf(" %d/%d │ %s ", s.current+1, s.total, s.mode.String())

	// Following indicator
	if s.following {
		left += "│ ▼ "
	} else {
		left += "│ ≡ "
	}

	// Center: message or empty
	center := s.message

	// Right side: key hints
	right := " c collapse │ t layout │ ? help │ q quit "

	// Calculate spacing
	leftWidth := lipgloss.Width(left)
	rightWidth := lipgloss.Width(right)
	centerWidth := lipgloss.Width(center)

	padding := s.width - leftWidth - rightWidth - centerWidth
	if padding < 0 {
		padding = 0
		// Truncate right hints if needed
		right = " ? help │ q quit "
		rightWidth = lipgloss.Width(right)
		padding = s.width - leftWidth - rightWidth - centerWidth
		if padding < 0 {
			padding = 0
		}
	}

	leftPad := padding / 2
	rightPad := padding - leftPad

	bar := left +
		strings.Repeat(" ", leftPad) +
		center +
		strings.Repeat(" ", rightPad) +
		right

	// Ensure exact width
	extraPad := s.width - lipgloss.Width(bar)
	if extraPad > 0 {
		bar += strings.Repeat(" ", extraPad)
	}

	return statusBarStyle.Width(s.width).MaxWidth(s.width).MaxHeight(1).Render(bar)
}
