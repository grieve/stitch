package tui

// LayoutMode determines how panels are arranged
type LayoutMode int

const (
	LayoutTiled LayoutMode = iota // Tiled is now default
	LayoutTabbed
)

// MinPanelWidth is the minimum width for a panel in tiled mode
const MinPanelWidth = 79

// CollapsedHeaderHeight is the height of a collapsed panel header
const CollapsedHeaderHeight = 1

// Layout calculates panel positions for tiled mode
type Layout struct {
	mode           LayoutMode
	width          int
	height         int
	panelCount     int
	collapsedCount int
}

// NewLayout creates a new layout calculator
func NewLayout(mode LayoutMode, width, height, panelCount, collapsedCount int) *Layout {
	return &Layout{
		mode:           mode,
		width:          width,
		height:         height,
		panelCount:     panelCount,
		collapsedCount: collapsedCount,
	}
}

// PanelRect represents a panel's position and size
type PanelRect struct {
	X, Y          int
	Width, Height int
}

// Calculate returns the rectangles for expanded panels
// Collapsed panels should be rendered separately in the collapsed row
func (l *Layout) Calculate() []PanelRect {
	expandedCount := l.panelCount - l.collapsedCount
	
	if l.mode == LayoutTabbed || expandedCount <= 1 {
		// Single panel takes full space 
		// Height already adjusted by caller for status bar / collapsed row
		return []PanelRect{{
			X:      0,
			Y:      0,
			Width:  l.width,
			Height: l.height,
		}}
	}

	return l.calculateTiled(expandedCount)
}

func (l *Layout) calculateTiled(expandedCount int) []PanelRect {
	// Height already adjusted by caller
	availHeight := l.height

	// Calculate how many panels fit per row
	panelsPerRow := l.width / MinPanelWidth
	if panelsPerRow < 1 {
		panelsPerRow = 1
	}
	if panelsPerRow > expandedCount {
		panelsPerRow = expandedCount
	}

	// Calculate number of rows
	rows := (expandedCount + panelsPerRow - 1) / panelsPerRow
	rowHeight := availHeight / rows

	var rects []PanelRect
	panelIdx := 0

	for row := 0; row < rows; row++ {
		// How many panels in this row?
		remaining := expandedCount - panelIdx
		inThisRow := panelsPerRow
		if remaining < panelsPerRow {
			inThisRow = remaining
		}

		// Calculate width for panels in this row
		panelWidth := l.width / inThisRow
		extraWidth := l.width % inThisRow // Distribute extra pixels

		// Calculate height (last row may be taller)
		y := row * rowHeight
		h := rowHeight
		if row == rows-1 {
			h = availHeight - y // Take remaining height
		}

		x := 0
		for col := 0; col < inThisRow; col++ {
			w := panelWidth
			if col < extraWidth {
				w++ // Distribute extra pixels to first panels
			}

			rects = append(rects, PanelRect{
				X:      x,
				Y:      y,
				Width:  w,
				Height: h,
			})

			x += w
			panelIdx++
		}
	}

	return rects
}

// CollapsedRowY returns the Y position for the collapsed row
func (l *Layout) CollapsedRowY() int {
	if l.collapsedCount == 0 {
		return -1
	}
	return l.height - 1 - CollapsedHeaderHeight // Above status bar
}

// String returns the layout mode as a string
func (m LayoutMode) String() string {
	switch m {
	case LayoutTabbed:
		return "tabs"
	case LayoutTiled:
		return "tiled"
	default:
		return "unknown"
	}
}
