package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// Service color palette - each service gets assigned one
var serviceColors = []lipgloss.Color{
	lipgloss.Color("#7D56F4"), // Purple
	lipgloss.Color("#00D4AA"), // Teal
	lipgloss.Color("#FF6B6B"), // Coral
	lipgloss.Color("#4ECDC4"), // Cyan
	lipgloss.Color("#FFE66D"), // Yellow
	lipgloss.Color("#95E1D3"), // Mint
	lipgloss.Color("#F38181"), // Salmon
	lipgloss.Color("#AA96DA"), // Lavender
	lipgloss.Color("#FCBAD3"), // Pink
	lipgloss.Color("#A8D8EA"), // Sky
}

// GetServiceColor returns a consistent color for a service index
func GetServiceColor(index int) lipgloss.Color {
	return serviceColors[index%len(serviceColors)]
}

var (
	// Colors
	colorBg        = lipgloss.Color("#1a1a1a")
	colorBgLight   = lipgloss.Color("#2a2a2a")
	colorFg        = lipgloss.Color("#ffffff")
	colorMuted     = lipgloss.Color("#666666")
	colorSuccess   = lipgloss.Color("#73D216")
	colorWarning   = lipgloss.Color("#F5A623")
	colorError     = lipgloss.Color("#FF5555")

	// Tab styles - heavier look
	tabBarStyle = lipgloss.NewStyle().
			Background(colorBgLight).
			Padding(0, 0)

	// Active tab - solid color background
	activeTabStyle = lipgloss.NewStyle().
			Foreground(colorBg).
			Bold(true).
			Padding(0, 2)

	// Inactive tab - muted
	inactiveTabStyle = lipgloss.NewStyle().
				Foreground(colorFg).
				Background(colorBgLight).
				Padding(0, 2)

	// Panel border - thicker double-line style
	panelBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.DoubleBorder()).
				BorderForeground(colorMuted)

	activePanelBorderStyle = lipgloss.NewStyle().
				Border(lipgloss.DoubleBorder())

	// Header bar style (full width colored bar) - no padding, we handle it manually
	headerBarStyle = lipgloss.NewStyle().
			Bold(true)

	// Collapsed header style
	collapsedHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Padding(0, 1)

	// Status bar styles
	statusBarStyle = lipgloss.NewStyle().
			Foreground(colorFg).
			Background(colorBgLight).
			Padding(0, 1)

	// Log line styles
	logLineStyle = lipgloss.NewStyle()

	// Help styles
	helpStyle = lipgloss.NewStyle().
			Foreground(colorMuted)
)

// StatusColor returns the appropriate color for a service status
func StatusColor(status string) lipgloss.Color {
	switch status {
	case "running":
		return colorSuccess
	case "starting":
		return colorWarning
	case "stopped", "error":
		return colorError
	default:
		return colorMuted
	}
}
