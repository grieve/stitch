package tui

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/grieve/stitch/internal/compose"
	"github.com/grieve/stitch/internal/logs"
)

// App is the main bubbletea model
type App struct {
	manager    *compose.Manager
	collectors []*logs.Collector
	panels     []*Panel
	panelOrder []int // Display order of panels
	statusBar  *StatusBar

	width  int
	height int

	mode         LayoutMode
	activeIdx    int  // Index into panelOrder
	showHelp     bool
	shuttingDown bool
	err          error
}

// NewApp creates a new TUI application
func NewApp(manager *compose.Manager, bufferSize int) *App {
	services := manager.Services()

	collectors := make([]*logs.Collector, len(services))
	panels := make([]*Panel, len(services))
	panelOrder := make([]int, len(services))

	for i, svc := range services {
		collectors[i] = logs.NewCollector(svc.Name, bufferSize)
		panels[i] = NewPanel(svc.Name, collectors[i].Buffer(), i)
		panelOrder[i] = i
	}

	if len(panels) > 0 {
		panels[0].SetActive(true)
	}

	return &App{
		manager:    manager,
		collectors: collectors,
		panels:     panels,
		panelOrder: panelOrder,
		statusBar:  NewStatusBar(),
		mode:       LayoutTiled, // Tiled by default
	}
}

// tickMsg triggers a screen refresh
type tickMsg time.Time

// errMsg carries an error
type errMsg struct{ err error }

// Init implements tea.Model
func (a *App) Init() tea.Cmd {
	return tea.Batch(
		a.startCollectors(),
		a.tick(),
	)
}

func (a *App) startCollectors() tea.Cmd {
	return func() tea.Msg {
		for _, c := range a.collectors {
			cmd := a.manager.LogsCmd(c.Service())
			if err := c.Start(cmd); err != nil {
				return errMsg{err}
			}
		}
		return nil
	}
}

func (a *App) tick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// activePanel returns the currently active panel
func (a *App) activePanel() *Panel {
	if len(a.panelOrder) == 0 {
		return nil
	}
	return a.panels[a.panelOrder[a.activeIdx]]
}

// KeyMap defines keyboard shortcuts
type KeyMap struct {
	Quit        key.Binding
	Help        key.Binding
	NextTab     key.Binding
	PrevTab     key.Binding
	MoveLeft    key.Binding
	MoveRight   key.Binding
	ToggleMode  key.Binding
	ScrollUp    key.Binding
	ScrollDown  key.Binding
	ScrollTop   key.Binding
	ScrollBot   key.Binding
	Restart     key.Binding
	RestartAll  key.Binding
	Stop        key.Binding
	StopAll     key.Binding
	Start       key.Binding
	StartAll    key.Binding
	Collapse    key.Binding
	ShowAll     key.Binding
}

var keys = KeyMap{
	Quit:        key.NewBinding(key.WithKeys("q", "ctrl+c")),
	Help:        key.NewBinding(key.WithKeys("?")),
	NextTab:     key.NewBinding(key.WithKeys("tab", "l", "right")),
	PrevTab:     key.NewBinding(key.WithKeys("shift+tab", "h", "left")),
	MoveLeft:    key.NewBinding(key.WithKeys("H", "shift+left")),
	MoveRight:   key.NewBinding(key.WithKeys("L", "shift+right")),
	ToggleMode:  key.NewBinding(key.WithKeys("t")),
	ScrollUp:    key.NewBinding(key.WithKeys("k", "up")),
	ScrollDown:  key.NewBinding(key.WithKeys("j", "down")),
	ScrollTop:   key.NewBinding(key.WithKeys("g")),
	ScrollBot:   key.NewBinding(key.WithKeys("G")),
	Restart:     key.NewBinding(key.WithKeys("r")),
	RestartAll:  key.NewBinding(key.WithKeys("R")),
	Stop:        key.NewBinding(key.WithKeys("s")),
	StopAll:     key.NewBinding(key.WithKeys("S")),
	Start:       key.NewBinding(key.WithKeys("u")),
	StartAll:    key.NewBinding(key.WithKeys("U")),
	Collapse:    key.NewBinding(key.WithKeys("c")),
	ShowAll:     key.NewBinding(key.WithKeys("a")),
}

// Update implements tea.Model
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.updateLayout()
		return a, nil

	case tickMsg:
		// Update unread status for all panels
		for _, p := range a.panels {
			p.UpdateUnread()
		}
		return a, a.tick()

	case errMsg:
		a.err = msg.err
		return a, nil

	case tea.KeyMsg:
		return a.handleKey(msg)
	}

	return a, nil
}

func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if a.showHelp {
		a.showHelp = false
		return a, nil
	}

	switch {
	case key.Matches(msg, keys.Quit):
		a.shuttingDown = true
		return a, a.shutdown()

	case key.Matches(msg, keys.Help):
		a.showHelp = true
		return a, nil

	case key.Matches(msg, keys.NextTab):
		a.nextPanel()
		return a, nil

	case key.Matches(msg, keys.PrevTab):
		a.prevPanel()
		return a, nil

	case key.Matches(msg, keys.MoveLeft):
		a.movePanelLeft()
		return a, nil

	case key.Matches(msg, keys.MoveRight):
		a.movePanelRight()
		return a, nil

	case key.Matches(msg, keys.ToggleMode):
		a.toggleMode()
		return a, nil

	case key.Matches(msg, keys.ScrollUp):
		if p := a.activePanel(); p != nil {
			p.ScrollUp(1)
		}
		return a, nil

	case key.Matches(msg, keys.ScrollDown):
		if p := a.activePanel(); p != nil {
			p.ScrollDown(1)
		}
		return a, nil

	case key.Matches(msg, keys.ScrollTop):
		if p := a.activePanel(); p != nil {
			p.ScrollToTop()
		}
		return a, nil

	case key.Matches(msg, keys.ScrollBot):
		if p := a.activePanel(); p != nil {
			p.ScrollToBottom()
		}
		return a, nil

	case key.Matches(msg, keys.Restart):
		return a, a.restartFocused()

	case key.Matches(msg, keys.RestartAll):
		return a, a.restartAll()

	case key.Matches(msg, keys.Stop):
		return a, a.stopFocused()

	case key.Matches(msg, keys.StopAll):
		return a, a.stopAll()

	case key.Matches(msg, keys.Start):
		return a, a.startFocused()

	case key.Matches(msg, keys.StartAll):
		return a, a.startAll()

	case key.Matches(msg, keys.Collapse):
		// Collapse only works in tiled mode
		if a.mode == LayoutTiled {
			if p := a.activePanel(); p != nil {
				p.ToggleCollapsed()
				if p.IsCollapsed() {
					// Move to end of display order
					a.moveToEnd(a.activeIdx)
				}
				a.updateLayout()
			}
		}
		return a, nil

	case key.Matches(msg, keys.ShowAll):
		// Uncollapse all panels
		for _, p := range a.panels {
			p.SetCollapsed(false)
		}
		a.updateLayout()
		return a, nil
	}

	// Number keys for direct panel jump
	if len(msg.String()) == 1 && msg.String()[0] >= '1' && msg.String()[0] <= '9' {
		idx := int(msg.String()[0] - '1')
		if idx < len(a.panelOrder) {
			a.setActiveIdx(idx)
		}
	}

	return a, nil
}

func (a *App) shutdown() tea.Cmd {
	return func() tea.Msg {
		// Stop all collectors
		for _, c := range a.collectors {
			c.Stop()
		}
		// Run compose down
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		a.manager.Down(ctx)
		return tea.Quit()
	}
}

func (a *App) restartFocused() tea.Cmd {
	p := a.activePanel()
	if p == nil {
		return nil
	}
	service := p.Service()
	a.statusBar.SetMessage("Restarting " + service + "...")
	return func() tea.Msg {
		ctx := context.Background()
		a.manager.RestartService(ctx, service)
		a.statusBar.SetMessage("")
		return nil
	}
}

func (a *App) restartAll() tea.Cmd {
	a.statusBar.SetMessage("Restarting all services...")
	return func() tea.Msg {
		ctx := context.Background()
		a.manager.RestartAll(ctx)
		a.statusBar.SetMessage("")
		return nil
	}
}

func (a *App) stopFocused() tea.Cmd {
	p := a.activePanel()
	if p == nil {
		return nil
	}
	service := p.Service()
	a.statusBar.SetMessage("Stopping " + service + "...")
	return func() tea.Msg {
		ctx := context.Background()
		a.manager.StopService(ctx, service)
		a.statusBar.SetMessage("")
		return nil
	}
}

func (a *App) stopAll() tea.Cmd {
	a.statusBar.SetMessage("Stopping all services...")
	return func() tea.Msg {
		ctx := context.Background()
		a.manager.StopAll(ctx)
		a.statusBar.SetMessage("")
		return nil
	}
}

func (a *App) startFocused() tea.Cmd {
	p := a.activePanel()
	if p == nil {
		return nil
	}
	service := p.Service()
	a.statusBar.SetMessage("Starting " + service + "...")
	return func() tea.Msg {
		ctx := context.Background()
		a.manager.StartService(ctx, service)
		a.statusBar.SetMessage("")
		return nil
	}
}

func (a *App) startAll() tea.Cmd {
	a.statusBar.SetMessage("Starting all services...")
	return func() tea.Msg {
		ctx := context.Background()
		a.manager.StartAll(ctx)
		a.statusBar.SetMessage("")
		return nil
	}
}

func (a *App) nextPanel() {
	if len(a.panelOrder) == 0 {
		return
	}
	a.setActiveIdx((a.activeIdx + 1) % len(a.panelOrder))
}

func (a *App) prevPanel() {
	if len(a.panelOrder) == 0 {
		return
	}
	a.setActiveIdx((a.activeIdx - 1 + len(a.panelOrder)) % len(a.panelOrder))
}

func (a *App) setActiveIdx(idx int) {
	if idx < 0 || idx >= len(a.panelOrder) {
		return
	}
	// Deactivate old
	if a.activePanel() != nil {
		a.activePanel().SetActive(false)
	}
	a.activeIdx = idx
	// Activate new
	if a.activePanel() != nil {
		a.activePanel().SetActive(true)
	}
}

func (a *App) movePanelLeft() {
	if len(a.panelOrder) < 2 || a.activeIdx == 0 {
		return
	}
	// Swap with previous
	a.panelOrder[a.activeIdx], a.panelOrder[a.activeIdx-1] = a.panelOrder[a.activeIdx-1], a.panelOrder[a.activeIdx]
	a.activeIdx--
}

func (a *App) movePanelRight() {
	if len(a.panelOrder) < 2 || a.activeIdx >= len(a.panelOrder)-1 {
		return
	}
	// Swap with next
	a.panelOrder[a.activeIdx], a.panelOrder[a.activeIdx+1] = a.panelOrder[a.activeIdx+1], a.panelOrder[a.activeIdx]
	a.activeIdx++
}

func (a *App) moveToEnd(idx int) {
	if idx >= len(a.panelOrder)-1 {
		return
	}
	// Remove from current position and append to end
	panelIdx := a.panelOrder[idx]
	a.panelOrder = append(a.panelOrder[:idx], a.panelOrder[idx+1:]...)
	a.panelOrder = append(a.panelOrder, panelIdx)
	// Adjust active index if needed
	if a.activeIdx == idx {
		a.activeIdx = len(a.panelOrder) - 1
	} else if a.activeIdx > idx {
		a.activeIdx--
	}
}

func (a *App) toggleMode() {
	if a.mode == LayoutTabbed {
		a.mode = LayoutTiled
	} else {
		a.mode = LayoutTabbed
	}
	a.updateLayout()
}

func (a *App) countCollapsed() int {
	count := 0
	for _, idx := range a.panelOrder {
		if a.panels[idx].IsCollapsed() {
			count++
		}
	}
	return count
}

func (a *App) updateLayout() {
	collapsedCount := a.countCollapsed()
	layout := NewLayout(a.mode, a.width, a.height, len(a.panels), collapsedCount)
	rects := layout.Calculate()

	rectIdx := 0
	for _, panelIdx := range a.panelOrder {
		p := a.panels[panelIdx]
		if !p.IsCollapsed() && rectIdx < len(rects) {
			p.SetSize(rects[rectIdx].Width, rects[rectIdx].Height)
			rectIdx++
		}
	}

	a.statusBar.SetWidth(a.width)
	a.statusBar.SetMode(a.mode)
}

// View implements tea.Model
func (a *App) View() string {
	if a.shuttingDown {
		return "\n  Shutting down...\n"
	}

	if a.err != nil {
		return "\n  Error: " + a.err.Error() + "\n"
	}

	if len(a.panels) == 0 {
		return "\n  No services found\n"
	}

	// Wait for window size
	if a.width == 0 || a.height == 0 {
		return "\n  Initializing...\n"
	}

	// Update status bar
	a.statusBar.SetCurrent(a.activeIdx, len(a.panelOrder))
	if p := a.activePanel(); p != nil {
		a.statusBar.SetFollowing(p.IsFollowing())
	}

	var view strings.Builder

	if a.showHelp {
		view.WriteString(a.helpView())
		view.WriteString("\n")
		view.WriteString(a.statusBar.View())
	} else if a.mode == LayoutTabbed {
		// tabbedView returns tabBar + \n + panel, which is (height-1) lines
		// statusBar is 1 line, joined with \n that's already there from panel ending
		view.WriteString(a.tabbedView())
		view.WriteString("\n")
		view.WriteString(a.statusBar.View())
	} else {
		// Tiled mode - build all components then join
		var components []string
		components = append(components, a.tiledView())
		
		// Collapsed row only in tiled mode
		collapsedRow := a.collapsedRowView()
		if collapsedRow != "" {
			components = append(components, collapsedRow)
		}
		
		components = append(components, a.statusBar.View())
		view.WriteString(lipgloss.JoinVertical(lipgloss.Left, components...))
	}

	return view.String()
}

func (a *App) tabbedView() string {
	if len(a.panelOrder) == 0 {
		return ""
	}

	// Render tabs - show ALL panels as tabs (ignore collapsed in tab mode)
	var tabs []string
	for i, panelIdx := range a.panelOrder {
		p := a.panels[panelIdx]

		name := p.Service()
		if p.HasUnread() {
			name += " *"
		}

		color := p.Color()
		var style lipgloss.Style
		if i == a.activeIdx {
			style = activeTabStyle.Background(color)
		} else {
			style = inactiveTabStyle.Foreground(color)
		}
		tabs = append(tabs, style.Render(name))
	}

	// Join tabs and truncate if too wide
	tabContent := strings.Join(tabs, " ")
	tabBar := tabBarStyle.Width(a.width).MaxWidth(a.width).MaxHeight(1).Render(tabContent)

	// Render active panel
	p := a.activePanel()
	if p == nil {
		return tabBar
	}

	// Panel height: total height - tab bar (1) - status bar (1)
	panelHeight := a.height - 2
	if panelHeight < 5 {
		panelHeight = 5
	}
	p.SetSize(a.width, panelHeight)

	return tabBar + "\n" + p.View()
}

func (a *App) tiledView() string {
	collapsedCount := a.countCollapsed()
	
	// Available height for tiled panels: total - status bar - collapsed row (if any)
	availHeight := a.height - 1 // status bar
	if collapsedCount > 0 {
		availHeight -= 1 // collapsed row
	}
	
	layout := NewLayout(a.mode, a.width, availHeight, len(a.panels)-collapsedCount, 0)
	rects := layout.Calculate()

	// Collect expanded panels in order
	var expandedPanels []*Panel
	for _, panelIdx := range a.panelOrder {
		p := a.panels[panelIdx]
		if !p.IsCollapsed() {
			expandedPanels = append(expandedPanels, p)
		}
	}

	if len(expandedPanels) == 0 {
		return ""
	}

	// Group panels by row based on rects
	type rowData struct {
		y       int
		height  int
		panels  []string
	}
	var rows []rowData

	for i, p := range expandedPanels {
		if i >= len(rects) {
			break
		}
		rect := rects[i]
		p.SetSize(rect.Width, rect.Height)

		// Find or create row
		found := false
		for j := range rows {
			if rows[j].y == rect.Y {
				rows[j].panels = append(rows[j].panels, p.View())
				found = true
				break
			}
		}
		if !found {
			rows = append(rows, rowData{y: rect.Y, height: rect.Height, panels: []string{p.View()}})
		}
	}

	// Render rows - join horizontally, then vertically
	var renderedRows []string
	for _, row := range rows {
		joined := lipgloss.JoinHorizontal(lipgloss.Top, row.panels...)
		// Ensure consistent height
		styled := lipgloss.NewStyle().Height(row.height).Render(joined)
		renderedRows = append(renderedRows, styled)
	}

	return lipgloss.JoinVertical(lipgloss.Left, renderedRows...)
}

func (a *App) collapsedRowView() string {
	var collapsed []string

	for i, panelIdx := range a.panelOrder {
		p := a.panels[panelIdx]
		if !p.IsCollapsed() {
			continue
		}

		// Calculate width for each collapsed header
		collapsedCount := a.countCollapsed()
		headerWidth := a.width / collapsedCount
		if headerWidth < 20 {
			headerWidth = 20
		}

		// Adjust for active
		p.SetSize(headerWidth, 1)
		isActive := i == a.activeIdx
		p.SetActive(isActive)
		collapsed = append(collapsed, p.HeaderView())
	}

	if len(collapsed) == 0 {
		return ""
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, collapsed...)
}

func (a *App) helpView() string {
	help := `
  Keyboard Shortcuts
  ──────────────────

  Navigation
    Tab / l / →         Next service
    Shift+Tab / h / ←   Previous service
    1-9                 Jump to service N
    H / Shift+←         Move panel left in order
    L / Shift+→         Move panel right in order
    t                   Toggle tabbed/tiled layout

  Scrolling
    j / ↓               Scroll down
    k / ↑               Scroll up  
    g                   Jump to top (oldest)
    G                   Jump to bottom (newest, following)

  Panels
    c                   Collapse/expand focused panel
    a                   Show all (expand all collapsed)

  Service Control
    r                   Restart focused service
    R                   Restart all services
    s                   Stop focused service
    S                   Stop all services
    u                   Start focused service
    U                   Start all services

  General
    ?                   Toggle this help
    q / Ctrl+C          Quit (runs compose down)

  Press any key to close help
`
	return help
}
