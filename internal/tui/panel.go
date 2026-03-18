package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/grieve/stitch/internal/logs"
)

// Panel renders a log view for a single service
type Panel struct {
	service    string
	buffer     *logs.RingBuffer
	colorIndex int
	width      int
	height     int
	scrollPos  int  // 0 = bottom (following), >0 = lines from bottom
	active     bool
	collapsed  bool
	
	// Unread tracking
	lastViewedCount int
	hasUnread       bool
}

// NewPanel creates a new panel for a service
func NewPanel(service string, buffer *logs.RingBuffer, colorIndex int) *Panel {
	return &Panel{
		service:    service,
		buffer:     buffer,
		colorIndex: colorIndex,
	}
}

// Service returns the service name
func (p *Panel) Service() string {
	return p.service
}

// Color returns the panel's assigned color
func (p *Panel) Color() lipgloss.Color {
	return GetServiceColor(p.colorIndex)
}

// SetSize updates the panel dimensions
func (p *Panel) SetSize(width, height int) {
	p.width = width
	p.height = height
}

// SetActive sets whether this panel is focused
func (p *Panel) SetActive(active bool) {
	p.active = active
	if active {
		// Mark as read when focused
		p.lastViewedCount = p.buffer.Len()
		p.hasUnread = false
	}
}

// IsCollapsed returns whether the panel is collapsed
func (p *Panel) IsCollapsed() bool {
	return p.collapsed
}

// SetCollapsed sets the collapsed state
func (p *Panel) SetCollapsed(collapsed bool) {
	p.collapsed = collapsed
}

// ToggleCollapsed toggles the collapsed state
func (p *Panel) ToggleCollapsed() {
	p.collapsed = !p.collapsed
}

// UpdateUnread checks if new lines have arrived since last view
func (p *Panel) UpdateUnread() {
	currentCount := p.buffer.Len()
	if !p.active && currentCount > p.lastViewedCount {
		p.hasUnread = true
	}
}

// HasUnread returns true if there are unread lines
func (p *Panel) HasUnread() bool {
	return p.hasUnread
}

// ScrollUp moves the view up (toward older logs)
func (p *Panel) ScrollUp(lines int) {
	maxScroll := p.buffer.Len() - p.contentHeight()
	if maxScroll < 0 {
		maxScroll = 0
	}
	p.scrollPos += lines
	if p.scrollPos > maxScroll {
		p.scrollPos = maxScroll
	}
}

// ScrollDown moves the view down (toward newer logs)
func (p *Panel) ScrollDown(lines int) {
	p.scrollPos -= lines
	if p.scrollPos < 0 {
		p.scrollPos = 0
	}
}

// ScrollToTop jumps to oldest logs
func (p *Panel) ScrollToTop() {
	maxScroll := p.buffer.Len() - p.contentHeight()
	if maxScroll < 0 {
		maxScroll = 0
	}
	p.scrollPos = maxScroll
}

// ScrollToBottom jumps to newest logs (following mode)
func (p *Panel) ScrollToBottom() {
	p.scrollPos = 0
}

// IsFollowing returns true if we're at the bottom
func (p *Panel) IsFollowing() bool {
	return p.scrollPos == 0
}

// contentHeight returns the height available for log lines
func (p *Panel) contentHeight() int {
	// Account for border (2) and header (1)
	h := p.height - 3
	if h < 1 {
		h = 1
	}
	return h
}

// contentWidth returns the width available for log text
func (p *Panel) contentWidth() int {
	// Account for border (2) and padding (2)
	w := p.width - 4
	if w < 10 {
		w = 10
	}
	return w
}

// HeaderView renders just the header bar (for collapsed state)
func (p *Panel) HeaderView() string {
	color := p.Color()
	
	lineCountStr := formatLineCount(p.buffer.Len())
	lineCountW := lipgloss.Width(lineCountStr)
	
	// Calculate available width for name (width - lineCount - padding - margins)
	availWidth := p.width - lineCountW - 3
	if availWidth < 3 {
		availWidth = 3
		lineCountStr = ""
		lineCountW = 0
	}
	
	// Build name with unread marker
	name := p.service
	if p.hasUnread {
		name += "*"
	}
	if lipgloss.Width(name) > availWidth {
		runes := []rune(name)
		for lipgloss.Width(string(runes)) > availWidth-1 && len(runes) > 1 {
			runes = runes[:len(runes)-1]
		}
		name = string(runes) + "…"
	}
	
	// Pad to fill width
	nameW := lipgloss.Width(name)
	padding := p.width - nameW - lineCountW - 2
	if padding < 0 {
		padding = 0
	}
	
	content := " " + name + strings.Repeat(" ", padding) + lineCountStr + " "
	
	style := collapsedHeaderStyle.
		Background(color).
		Foreground(colorBg).
		Inline(true)
	
	if p.active {
		style = style.Bold(true)
	}
	
	return style.Render(content)
}

// View renders the panel
func (p *Panel) View() string {
	// Guard against zero dimensions
	if p.width < 10 || p.height < 5 {
		return ""
	}

	color := p.Color()
	contentH := p.contentHeight()
	contentW := p.contentWidth()

	// Get the lines we need to display
	totalLines := p.buffer.Len()
	
	var visibleLines []logs.Line
	if totalLines == 0 {
		visibleLines = nil
	} else {
		// Calculate which lines to show
		endIdx := totalLines - p.scrollPos
		startIdx := endIdx - contentH
		if startIdx < 0 {
			startIdx = 0
		}
		
		allLines := p.buffer.Lines()
		if endIdx > len(allLines) {
			endIdx = len(allLines)
		}
		if startIdx < endIdx {
			visibleLines = allLines[startIdx:endIdx]
		}
	}

	// Build content
	var content strings.Builder
	for i, line := range visibleLines {
		text := truncate(line.Text, contentW)
		content.WriteString(text)
		if i < len(visibleLines)-1 {
			content.WriteString("\n")
		}
	}

	// Pad with empty lines if needed
	for i := len(visibleLines); i < contentH; i++ {
		if i > 0 || len(visibleLines) > 0 {
			content.WriteString("\n")
		}
		content.WriteString(strings.Repeat(" ", contentW))
	}

	// Build header bar - must be exactly 1 line, exactly contentW chars
	lineCountStr := formatLineCount(p.buffer.Len())
	lineCountW := lipgloss.Width(lineCountStr)
	
	// Available space for name: contentW - lineCount - min 1 space between
	maxNameW := contentW - lineCountW - 1
	if maxNameW < 3 {
		maxNameW = 3
		lineCountStr = ""
		lineCountW = 0
	}
	
	headerName := p.service
	if p.hasUnread {
		headerName += "*"
	}
	
	// Truncate if needed
	if lipgloss.Width(headerName) > maxNameW {
		runes := []rune(headerName)
		for lipgloss.Width(string(runes)) > maxNameW-1 && len(runes) > 1 {
			runes = runes[:len(runes)-1]
		}
		headerName = string(runes) + "…"
	}
	
	// Build header with exact width
	headerNameW := lipgloss.Width(headerName)
	padding := contentW - headerNameW - lineCountW
	if padding < 0 {
		padding = 0
	}
	
	headerContent := headerName + strings.Repeat(" ", padding) + lineCountStr
	
	// Force single line - no Width() which can cause wrapping
	var header string
	if p.active {
		header = headerBarStyle.
			Background(color).
			Foreground(colorBg).
			Inline(true).
			Render(headerContent)
	} else {
		header = headerBarStyle.
			Background(colorBgLight).
			Foreground(color).
			Inline(true).
			Render(headerContent)
	}

	// Choose border style based on active state
	borderStyle := panelBorderStyle
	if p.active {
		borderStyle = activePanelBorderStyle.BorderForeground(color)
	}

	// Render the panel
	// Inner content: header (1 line) + log content (contentH lines)
	// Border adds 2 chars width (left/right) and 2 lines height (top/bottom)
	inner := header + "\n" + content.String()
	
	return borderStyle.
		Width(p.width - 2).
		Height(p.height - 2).
		Render(inner)
}

func truncate(s string, maxWidth int) string {
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	// Simple truncation - could be smarter with unicode
	runes := []rune(s)
	if len(runes) > maxWidth-1 {
		return string(runes[:maxWidth-1]) + "…"
	}
	return s
}

func formatLineCount(n int) string {
	if n < 1000 {
		return fmt.Sprintf("%d lines", n)
	}
	// Format as "1.2k lines" etc
	k := float64(n) / 1000
	return fmt.Sprintf("%.1fk lines", k)
}
