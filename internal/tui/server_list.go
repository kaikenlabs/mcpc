package tui

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"mcpc/internal/registry"
)

// Tab constants
const (
	TabRegistry = 0
	TabCustom   = 1
)

// ServerListView displays the list of available servers
type ServerListView struct {
	app             *App
	table           *tview.Table
	searchField     *tview.InputField
	statusBar       *tview.TextView
	infoPanel       *tview.TextView
	selectedPanel   *tview.TextView
	tabBar          *tview.TextView
	servers         []registry.Server // Registry servers
	customServers   []registry.Server // Custom servers (converted)
	filtered        []registry.Server
	selected        map[string]bool
	searchTimer     *time.Timer
	searchMu        sync.Mutex
	lastQuery       string
	isSearching     bool
	showAllVersions bool
	currentTab      int
}

// NewServerListView creates a new server list view
func NewServerListView(app *App) *ServerListView {
	v := &ServerListView{
		app:        app,
		table:      tview.NewTable(),
		selected:   make(map[string]bool),
		currentTab: TabRegistry,
	}

	v.servers = app.GetServers()
	v.loadCustomServers()
	v.filtered = v.servers
	v.setupTable()
	v.updateTable()

	return v
}

// loadCustomServers loads custom servers and converts them to registry format
func (v *ServerListView) loadCustomServers() {
	manager := v.app.GetCustomManager()
	if manager == nil {
		v.customServers = []registry.Server{}
		return
	}

	customs, err := manager.List()
	if err != nil {
		v.customServers = []registry.Server{}
		return
	}

	v.customServers = make([]registry.Server, len(customs))
	for i, c := range customs {
		v.customServers[i] = c.ToRegistryServer()
	}
}

func (v *ServerListView) setupTable() {
	v.table.SetBorders(false)
	v.table.SetSelectable(true, false)
	v.table.SetFixed(1, 0)
	v.table.SetSelectedStyle(tcell.StyleDefault.Background(tcell.ColorDarkBlue).Foreground(tcell.ColorWhite))

	// Selection changed handler
	v.table.SetSelectionChangedFunc(func(row, column int) {
		v.updateInfoPanel(row)
	})

	// Keyboard handlers
	v.table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEnter:
			v.toggleSelection()
			return nil
		case tcell.KeyEscape:
			v.app.Stop()
			return nil
		case tcell.KeyTab:
			v.app.GetApp().SetFocus(v.searchField)
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case ' ':
				v.toggleSelection()
				return nil
			case '/':
				v.app.GetApp().SetFocus(v.searchField)
				return nil
			case 'c':
				v.configureSelected()
				return nil
			case 'r':
				v.showReview()
				return nil
			case 's':
				v.saveTemplate()
				return nil
			case 't':
				v.app.ShowTemplateLoad()
				return nil
			case 'a':
				v.switchTab()
				return nil
			case 'n':
				v.selectNone()
				return nil
			case 'v':
				v.toggleShowAllVersions()
				return nil
			case 'q':
				v.app.Stop()
				return nil
			case '?', 'h':
				v.showHelp()
				return nil
			case '+':
				if v.currentTab == TabCustom {
					v.addCustomServer()
				}
				return nil
			case 'e':
				if v.currentTab == TabCustom {
					v.editCustomServer()
				}
				return nil
			case 'd', '-':
				if v.currentTab == TabCustom {
					v.deleteCustomServer()
				}
				return nil
			case 'o':
				v.showServerJSON()
				return nil
			}
		}
		return event
	})
}

func (v *ServerListView) updateTable() {
	v.table.Clear()

	// Filter to show only latest versions unless showAllVersions is true
	displayServers := v.filterByVersion(v.filtered)

	// Header
	headers := []string{"", "Title", "Name", "Version", "Description", "Type"}
	for i, header := range headers {
		cell := tview.NewTableCell(header).
			SetTextColor(tcell.ColorYellow).
			SetAlign(tview.AlignLeft).
			SetSelectable(false).
			SetExpansion(0)
		if i == 4 { // Description column
			cell.SetExpansion(1)
		}
		v.table.SetCell(0, i, cell)
	}

	// Server rows
	for i, server := range displayServers {
		row := i + 1

		// Checkbox - use unique key (name + version)
		serverKey := v.serverKey(server)
		checkbox := "[ ]"
		if v.selected[serverKey] {
			checkbox = "[*]"
		}
		cell := tview.NewTableCell(checkbox).SetTextColor(tcell.ColorGreen)
		cell.SetReference(serverKey) // Store reference for lookup
		v.table.SetCell(row, 0, cell)

		// Title (or "-" if not available)
		title := server.Title
		if title == "" {
			title = "-"
		} else if len(title) > 25 {
			title = title[:22] + "..."
		}
		v.table.SetCell(row, 1, tview.NewTableCell(title).SetTextColor(tcell.ColorWhite))

		// Name
		v.table.SetCell(row, 2, tview.NewTableCell(server.Name).SetTextColor(tcell.ColorGray))

		// Version
		versionColor := tcell.ColorGray
		if server.IsLatest {
			versionColor = tcell.ColorGreen
		}
		v.table.SetCell(row, 3, tview.NewTableCell(server.Version).SetTextColor(versionColor))

		// Description (truncated)
		desc := server.Description
		if len(desc) > 50 {
			desc = desc[:47] + "..."
		}
		v.table.SetCell(row, 4, tview.NewTableCell(desc).SetTextColor(tcell.ColorGray).SetExpansion(1))

		// Type
		serverType := registry.GetServerType(&server)
		v.table.SetCell(row, 5, tview.NewTableCell(serverType).SetTextColor(tcell.ColorAqua))
	}

	v.updateStatusBar()
}

// serverKey returns a unique key for a server (name + version)
func (v *ServerListView) serverKey(server registry.Server) string {
	return server.Name + "@" + server.Version
}

// filterByVersion filters servers to show only latest versions unless showAllVersions is true
func (v *ServerListView) filterByVersion(servers []registry.Server) []registry.Server {
	if v.showAllVersions {
		return servers
	}

	// Filter to only latest versions
	result := make([]registry.Server, 0)
	for _, server := range servers {
		if server.IsLatest {
			result = append(result, server)
		}
	}

	// If no servers have IsLatest set (e.g., old cache), show all
	if len(result) == 0 {
		return servers
	}

	return result
}

// toggleShowAllVersions toggles between showing all versions and only latest
func (v *ServerListView) toggleShowAllVersions() {
	v.showAllVersions = !v.showAllVersions
	v.updateTable()
	if v.table.GetRowCount() > 1 {
		v.table.Select(1, 0)
	}
}

func (v *ServerListView) getDisplayServers() []registry.Server {
	return v.filterByVersion(v.filtered)
}

func (v *ServerListView) updateInfoPanel(row int) {
	if v.infoPanel == nil {
		return
	}

	displayServers := v.getDisplayServers()
	if row == 0 || row > len(displayServers) {
		v.infoPanel.SetText("")
		return
	}

	server := displayServers[row-1]
	var info strings.Builder

	// Title and name
	if server.Title != "" {
		info.WriteString(fmt.Sprintf("[yellow]%s[white]\n", server.Title))
		info.WriteString(fmt.Sprintf("[gray]%s[white]\n\n", server.Name))
	} else {
		info.WriteString(fmt.Sprintf("[yellow]%s[white]\n\n", server.Name))
	}
	info.WriteString(fmt.Sprintf("%s\n\n", server.Description))

	if len(server.Packages) > 0 {
		pkg := server.Packages[0]
		info.WriteString(fmt.Sprintf("[aqua]Type:[white] %s\n", pkg.RegistryType))
		info.WriteString(fmt.Sprintf("[aqua]Package:[white] %s\n", pkg.Identifier))

		if len(pkg.EnvironmentVariables) > 0 {
			info.WriteString("\n[aqua]Environment Variables:[white]\n")
			for _, env := range pkg.EnvironmentVariables {
				required := ""
				if env.IsRequired {
					required = " [red](required)[white]"
				}
				info.WriteString(fmt.Sprintf("  • %s%s\n", env.Name, required))
				if env.Description != "" {
					info.WriteString(fmt.Sprintf("    %s\n", env.Description))
				}
			}
		}
	}

	if len(server.Remotes) > 0 {
		remote := server.Remotes[0]
		info.WriteString(fmt.Sprintf("[aqua]Remote:[white] %s (%s)\n", remote.URL, remote.Type))
	}

	if server.Repository.URL != "" {
		info.WriteString(fmt.Sprintf("\n[aqua]Repository:[white] %s\n", server.Repository.URL))
	}

	v.infoPanel.SetText(info.String())
}

func (v *ServerListView) updateStatusBar() {
	if v.statusBar == nil {
		return
	}

	displayServers := v.getDisplayServers()
	selectedCount := len(v.selected)
	totalCount := len(displayServers)

	status := fmt.Sprintf(" [yellow]%d[white] servers | [yellow]%d[white] selected",
		totalCount, selectedCount)

	if !v.showAllVersions {
		status += " | [gray](latest only)[white]"
	} else {
		status += " | [gray](all versions)[white]"
	}

	if selectedCount > 0 {
		status += " | [green]c[white]:Configure"
	}

	v.statusBar.SetText(status)
}

func (v *ServerListView) updateSelectedPanel() {
	if v.selectedPanel == nil {
		return
	}

	if len(v.selected) == 0 {
		v.selectedPanel.SetText("[gray]No servers selected\n\nPress Space or Enter to select servers[-]")
		return
	}

	var info strings.Builder
	info.WriteString(fmt.Sprintf("[yellow]%d server(s) selected:[-]\n\n", len(v.selected)))

	for serverKey := range v.selected {
		info.WriteString(fmt.Sprintf("  [green]*[-] %s\n", serverKey))
	}

	info.WriteString("\n[gray]Press 'c' to configure[-]")
	v.selectedPanel.SetText(info.String())
}

func (v *ServerListView) toggleSelection() {
	row, _ := v.table.GetSelection()
	displayServers := v.getDisplayServers()
	if row == 0 || row > len(displayServers) {
		return
	}

	server := displayServers[row-1]
	serverKey := v.serverKey(server)
	v.selected[serverKey] = !v.selected[serverKey]

	if !v.selected[serverKey] {
		delete(v.selected, serverKey)
	}

	v.updateTable()
	v.updateSelectedPanel()
	v.table.Select(row, 0)
}

func (v *ServerListView) selectAll() {
	for _, server := range v.getDisplayServers() {
		v.selected[v.serverKey(server)] = true
	}
	v.updateTable()
	v.updateSelectedPanel()
}

func (v *ServerListView) selectNone() {
	v.selected = make(map[string]bool)
	v.updateTable()
	v.updateSelectedPanel()
}

func (v *ServerListView) search(query string) {
	query = strings.TrimSpace(query)

	v.searchMu.Lock()
	// Cancel previous timer
	if v.searchTimer != nil {
		v.searchTimer.Stop()
	}

	// If empty query, show current tab's servers immediately
	if query == "" {
		v.searchMu.Unlock()
		v.lastQuery = ""
		v.applyCurrentTab() // Restore correct list based on current tab
		v.updateTable()
		if len(v.filtered) > 0 {
			v.table.Select(1, 0)
		}
		return
	}

	// Same query, no need to search again
	if query == v.lastQuery {
		v.searchMu.Unlock()
		return
	}

	// Debounce: wait 300ms before searching
	v.searchTimer = time.AfterFunc(300*time.Millisecond, func() {
		v.performSearch(query)
	})
	v.searchMu.Unlock()
}

func (v *ServerListView) performSearch(query string) {
	v.searchMu.Lock()
	if v.isSearching {
		v.searchMu.Unlock()
		return
	}
	v.isSearching = true
	v.lastQuery = query
	currentTab := v.currentTab
	v.searchMu.Unlock()

	// Update status to show searching
	v.app.GetApp().QueueUpdateDraw(func() {
		if v.statusBar != nil {
			v.statusBar.SetText(" [yellow]Searching...[white]")
		}
	})

	// For Custom tab, do local filtering only
	if currentTab == TabCustom {
		v.searchMu.Lock()
		v.isSearching = false
		v.searchMu.Unlock()

		v.app.GetApp().QueueUpdateDraw(func() {
			v.filtered = v.filterServersByQuery(v.customServers, query)
			v.updateTable()
			if len(v.filtered) > 0 {
				v.table.Select(1, 0)
			}
		})
		return
	}

	// For Registry tab, search via API
	results, err := v.app.SearchServers(query)

	v.searchMu.Lock()
	v.isSearching = false
	v.searchMu.Unlock()

	v.app.GetApp().QueueUpdateDraw(func() {
		if err != nil {
			// Fall back to local filtering on error
			v.filtered = v.filterServersByQuery(v.servers, query)
		} else {
			v.filtered = results
		}

		v.updateTable()
		if len(v.filtered) > 0 {
			v.table.Select(1, 0)
		}
	})
}

// filterServersByQuery filters servers by a search query locally
func (v *ServerListView) filterServersByQuery(servers []registry.Server, query string) []registry.Server {
	filtered := make([]registry.Server, 0)
	queryLower := strings.ToLower(query)
	for _, server := range servers {
		if strings.Contains(strings.ToLower(server.Name), queryLower) ||
			strings.Contains(strings.ToLower(server.Description), queryLower) ||
			strings.Contains(strings.ToLower(server.ID), queryLower) {
			filtered = append(filtered, server)
		}
	}
	return filtered
}

func (v *ServerListView) configureSelected() {
	if len(v.selected) == 0 {
		v.app.ShowError("No servers selected.\n\nPress Space or Enter to select servers.")
		return
	}

	// Clear previous configurations to start fresh
	v.app.ClearServerConfigs()

	// Build selected servers map - search both registry and custom servers
	selectedServers := make(map[string]*registry.Server)
	var serverList []*registry.Server

	// Search registry servers
	for _, server := range v.servers {
		serverKey := v.serverKey(server)
		if v.selected[serverKey] {
			serverCopy := server
			selectedServers[server.Name] = &serverCopy
			serverList = append(serverList, &serverCopy)
		}
	}

	// Search custom servers
	for _, server := range v.customServers {
		serverKey := v.serverKey(server)
		if v.selected[serverKey] {
			serverCopy := server
			selectedServers[server.Name] = &serverCopy
			serverList = append(serverList, &serverCopy)
		}
	}

	v.app.SetSelectedServers(selectedServers)
	v.app.ShowServerConfig(serverList)
}

func (v *ServerListView) showReview() {
	if len(v.app.GetServerConfigs()) == 0 {
		v.app.ShowError("No servers configured yet.\n\nSelect servers and press 'c' to configure them first.")
		return
	}
	v.app.ShowReview()
}

func (v *ServerListView) saveTemplate() {
	if len(v.selected) == 0 {
		v.app.ShowError("No servers selected.\n\nPress Space or Enter to select servers first.")
		return
	}

	// Sync local selections to app state - search both registry and custom servers
	selectedServers := make(map[string]*registry.Server)

	// Search registry servers
	for _, server := range v.servers {
		serverKey := v.serverKey(server)
		if v.selected[serverKey] {
			serverCopy := server
			selectedServers[server.Name] = &serverCopy
		}
	}

	// Search custom servers
	for _, server := range v.customServers {
		serverKey := v.serverKey(server)
		if v.selected[serverKey] {
			serverCopy := server
			selectedServers[server.Name] = &serverCopy
		}
	}

	v.app.SetSelectedServers(selectedServers)
	v.app.ShowTemplateSave()
}

// Refresh reloads the server list
func (v *ServerListView) Refresh() {
	v.servers = v.app.GetServers()
	v.loadCustomServers()
	v.applyCurrentTab()
	v.updateTable()
	v.updateStatusBar()
	v.updateTabBar()
	if v.table.GetRowCount() > 1 {
		v.table.Select(1, 0)
	}
}

// switchTab switches between Registry and Custom tabs
func (v *ServerListView) switchTab() {
	if v.currentTab == TabRegistry {
		v.currentTab = TabCustom
	} else {
		v.currentTab = TabRegistry
	}
	v.applyCurrentTab()
	v.updateTable()
	v.updateStatusBar()
	v.updateTabBar()
	// Scroll to top and select first row
	v.table.ScrollToBeginning()
	if v.table.GetRowCount() > 1 {
		v.table.Select(1, 0)
	}
}

// applyCurrentTab sets filtered to the appropriate server list based on tab
func (v *ServerListView) applyCurrentTab() {
	if v.currentTab == TabCustom {
		v.filtered = v.customServers
	} else {
		v.filtered = v.servers
	}
	v.lastQuery = ""
}

// updateTabBar updates the tab bar display
func (v *ServerListView) updateTabBar() {
	if v.tabBar == nil {
		return
	}

	var tabText string
	if v.currentTab == TabRegistry {
		tabText = " [white:darkblue:b] Registry [-:-:-] [gray:-:-] Custom [-:-:-]"
	} else {
		tabText = " [gray:-:-] Registry [-:-:-] [white:darkblue:b] Custom [-:-:-]"
	}
	tabText += "  [darkgray](a: switch)[-]"
	v.tabBar.SetText(tabText)
}

// addCustomServer opens the dialog to add a new custom server
func (v *ServerListView) addCustomServer() {
	v.app.ShowCustomServerAdd(nil)
}

// editCustomServer opens the dialog to edit the selected custom server
func (v *ServerListView) editCustomServer() {
	row, _ := v.table.GetSelection()
	displayServers := v.getDisplayServers()
	if row == 0 || row > len(displayServers) {
		return
	}

	server := displayServers[row-1]
	// Get the original custom.Server for editing
	manager := v.app.GetCustomManager()
	if manager == nil {
		return
	}

	original := manager.GetOriginal(server.Name)
	if original != nil {
		v.app.ShowCustomServerAdd(original)
	}
}

// deleteCustomServer deletes the selected custom server
func (v *ServerListView) deleteCustomServer() {
	row, _ := v.table.GetSelection()
	displayServers := v.getDisplayServers()
	if row == 0 || row > len(displayServers) {
		return
	}

	server := displayServers[row-1]
	manager := v.app.GetCustomManager()
	if manager == nil {
		return
	}

	modal := tview.NewModal().
		SetText(fmt.Sprintf("Delete custom server \"%s\"?", server.Name)).
		AddButtons([]string{"Delete", "Cancel"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			v.app.GetPages().RemovePage("confirm")
			if buttonLabel == "Delete" {
				if err := manager.Delete(server.Name); err != nil {
					v.app.ShowError("Failed to delete server:\n\n" + err.Error())
					return
				}
				// Remove from selected if it was selected
				serverKey := v.serverKey(server)
				delete(v.selected, serverKey)
				// Reload custom servers
				v.loadCustomServers()
				v.applyCurrentTab()
				v.updateTable()
				v.updateStatusBar()
				v.updateSelectedPanel()
			}
		})

	v.app.GetPages().AddPage("confirm", modal, true, true)
}

func (v *ServerListView) showHelp() {
	helpText := `[yellow::b]Workflow[-::-]
  [gray]1. Select servers (Space/Enter)[-]
  [gray]2. Press 'c' to configure[-]
  [gray]3. Fill env vars, press Save All[-]
  [gray]4. Press 'w' to write .mcp.json[-]

[yellow::b]Navigation[-::-]
  [green]↑/↓[-]           Move up/down
  [green]PgUp/PgDn[-]     Page up/down
  [green]Home/End[-]      First/last row
  [green]a[-]             Switch tab

[yellow::b]Selection[-::-]
  [green]Space/Enter[-]   Toggle selection
  [green]n[-]             Clear selection

[yellow::b]Search[-::-]
  [green]/ or Tab[-]      Focus search field

[yellow::b]Actions[-::-]
  [green]c[-]             Configure servers
  [green]r[-]             Review config
  [green]v[-]             Toggle versions
  [green]s[-]             Save template
  [green]t[-]             Load template

[yellow::b]Custom Tab[-::-]
  [green]+[-]             Add custom server
  [green]e[-]             Edit server
  [green]d/-[-]           Delete server

[yellow::b]Help[-::-]
  [green]?/h[-]           Show this help
  [green]q/Esc[-]         Quit

[gray]Press any key to close[-]`

	textView := tview.NewTextView().
		SetDynamicColors(true).
		SetText(helpText).
		SetTextAlign(tview.AlignLeft)
	textView.SetBorder(true).SetTitle(" Keyboard Shortcuts ")

	// Create a centered frame
	flex := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(textView, 30, 0, true).
			AddItem(nil, 0, 1, false), 50, 0, true).
		AddItem(nil, 0, 1, false)

	textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		v.app.GetPages().RemovePage("help")
		return nil
	})

	v.app.GetPages().AddPage("help", flex, true, true)
}

func (v *ServerListView) showServerJSON() {
	row, _ := v.table.GetSelection()
	displayServers := v.getDisplayServers()
	if row == 0 || row > len(displayServers) {
		return
	}

	server := displayServers[row-1]

	// Format as pretty JSON
	jsonBytes, err := json.MarshalIndent(server, "", "  ")
	if err != nil {
		v.app.ShowError("Failed to format JSON: " + err.Error())
		return
	}

	textView := tview.NewTextView().
		SetDynamicColors(true).
		SetText(string(jsonBytes)).
		SetTextAlign(tview.AlignLeft)
	textView.SetBorder(true).SetTitle(" " + server.Name + " (JSON) ")

	// Create a centered frame - larger for JSON content
	flex := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(textView, 0, 3, true).
			AddItem(nil, 0, 1, false), 0, 3, true).
		AddItem(nil, 0, 1, false)

	textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		// Allow scrolling with arrow keys
		switch event.Key() {
		case tcell.KeyEscape, tcell.KeyEnter:
			v.app.GetPages().RemovePage("server-json")
			return nil
		}
		return event
	})

	v.app.GetPages().AddPage("server-json", flex, true, true)
}

// Layout returns the view layout
func (v *ServerListView) Layout() tview.Primitive {
	// Tab bar - aligned left
	v.tabBar = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)
	v.updateTabBar()

	// Search field
	v.searchField = tview.NewInputField().
		SetLabel(" Search: ").
		SetFieldWidth(40).
		SetFieldBackgroundColor(tcell.ColorLightGray).
		SetFieldTextColor(tcell.ColorBlack).
		SetChangedFunc(v.search)

	v.searchField.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape, tcell.KeyTab, tcell.KeyEnter:
			v.app.GetApp().SetFocus(v.table)
			return nil
		}
		return event
	})

	// Status bar
	v.statusBar = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)

	// Help bar - stylish pill-style keys
	helpBar := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText("[black:aqua] ␣ [white:-] Toggle  [black:aqua] c [white:-] Configure  [black:aqua] v [white:-] Versions  [black:yellow] s [white:-] Save  [black:yellow] t [white:-] Load  [black:green] a [white:-] Switch Tab  [black:green] ? [white:-] Help  [black:red] q [white:-] Quit")

	// Info panel
	v.infoPanel = tview.NewTextView().
		SetDynamicColors(true).
		SetWordWrap(true)
	v.infoPanel.SetBorder(true).SetTitle(" Server Details ")

	// Selected servers panel
	v.selectedPanel = tview.NewTextView().
		SetDynamicColors(true).
		SetWordWrap(true)
	v.selectedPanel.SetBorder(true).SetTitle(" Selected Servers ")

	// Right side panel (info + selected)
	rightPanel := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(v.infoPanel, 0, 1, false).
		AddItem(v.selectedPanel, 0, 1, false)

	// Inner content: search field and table
	listContent := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(v.searchField, 1, 0, false).
		AddItem(v.table, 0, 1, true).
		AddItem(v.statusBar, 1, 0, false)

	// Bordered container for search and server list
	listBox := tview.NewFrame(listContent).
		SetBorders(0, 0, 0, 0, 1, 1)
	listBox.SetBorder(true).SetTitle(" Servers ")

	// Table container with tab bar outside border
	tableContainer := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(v.tabBar, 1, 0, false).
		AddItem(listBox, 0, 1, true)

	// Main layout with info panel
	mainFlex := tview.NewFlex().
		AddItem(tableContainer, 0, 2, true).
		AddItem(rightPanel, 40, 0, false)

	// Outer layout
	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(mainFlex, 0, 1, true).
		AddItem(helpBar, 1, 0, false)

	v.updateStatusBar()
	v.updateInfoPanel(1)
	v.updateSelectedPanel()

	return layout
}
