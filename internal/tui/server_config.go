package tui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"mcpc/internal/config"
	"mcpc/internal/registry"
)

// ServerConfigView handles configuration of selected servers
type ServerConfigView struct {
	app          *App
	servers      []*registry.Server
	currentIndex int
	form         *tview.Form
	envValues    map[string]map[string]string // server name -> env name -> value
	layout       *tview.Flex
}

// NewServerConfigView creates a new server configuration view
func NewServerConfigView(app *App, servers []*registry.Server) *ServerConfigView {
	v := &ServerConfigView{
		app:       app,
		servers:   servers,
		envValues: make(map[string]map[string]string),
	}

	// Initialize env values for all servers
	for _, server := range servers {
		v.envValues[server.Name] = make(map[string]string)
	}

	v.setupForm()
	return v
}

func (v *ServerConfigView) setupForm() {
	v.form = tview.NewForm()
	v.form.SetBorder(true)
	v.form.SetButtonsAlign(tview.AlignCenter)
	v.form.SetFieldBackgroundColor(tcell.ColorLightGray)
	v.form.SetFieldTextColor(tcell.ColorBlack)

	v.buildFormForCurrentServer()
}

func (v *ServerConfigView) buildFormForCurrentServer() {
	v.form.Clear(true)

	// Re-apply field colors after clear
	v.form.SetFieldBackgroundColor(tcell.ColorLightGray)
	v.form.SetFieldTextColor(tcell.ColorBlack)

	if v.currentIndex >= len(v.servers) {
		return
	}

	server := v.servers[v.currentIndex]

	// Simple title with pagination
	v.form.SetTitle(fmt.Sprintf(" Configure Server (%d/%d) ", v.currentIndex+1, len(v.servers)))

	// Show server name prominently inside the form
	serverName := server.Name
	if server.Title != "" && server.Title != server.Name {
		serverName = server.Title + " (" + server.Name + ")"
	}
	v.form.AddTextView("Server", "[white]"+serverName, 60, 1, true, false)

	// Add description if available
	if server.Description != "" {
		desc := server.Description
		if len(desc) > 120 {
			desc = desc[:117] + "..."
		}
		v.form.AddTextView("Description", "[white]"+desc, 60, 2, true, true)
	}

	// Add environment variable fields
	if len(server.Packages) > 0 {
		pkg := server.Packages[0]

		if len(pkg.EnvironmentVariables) > 0 {
			for _, envVar := range pkg.EnvironmentVariables {
				label := envVar.Name
				if envVar.IsRequired {
					label += " *"
				}

				// Get existing value
				existingValue := v.envValues[server.Name][envVar.Name]

				if envVar.IsSecret {
					v.form.AddPasswordField(label, existingValue, 40, '*', func(text string) {
						v.envValues[server.Name][envVar.Name] = text
					})
				} else {
					v.form.AddInputField(label, existingValue, 40, nil, func(text string) {
						v.envValues[server.Name][envVar.Name] = text
					})
				}

				// Add description as help text if available
				if envVar.Description != "" {
					idx := v.form.GetFormItemCount() - 1
					if field, ok := v.form.GetFormItem(idx).(*tview.InputField); ok {
						field.SetPlaceholder(envVar.Description)
					}
				}
			}
		} else {
			v.form.AddTextView("Info", "This server has no configurable environment variables.", 60, 1, true, false)
		}
	} else if len(server.Remotes) > 0 {
		v.form.AddTextView("Info", fmt.Sprintf("Remote server: %s", server.Remotes[0].URL), 60, 1, true, false)
	}

	// Add buttons
	if v.currentIndex > 0 {
		v.form.AddButton("Previous", v.previousServer)
	}

	if v.currentIndex < len(v.servers)-1 {
		v.form.AddButton("Next", v.nextServer)
	}

	v.form.AddButton("Save All", v.saveAll)
	v.form.AddButton("Skip", v.skip)
	v.form.AddButton("Cancel", v.cancel)

	// Set input capture for keyboard shortcuts
	v.form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			v.cancel()
			return nil
		}
		return event
	})
}

func (v *ServerConfigView) previousServer() {
	v.saveCurrentConfig()
	if v.currentIndex > 0 {
		v.currentIndex--
		v.buildFormForCurrentServer()
		v.app.GetApp().SetFocus(v.form)
	}
}

func (v *ServerConfigView) nextServer() {
	v.saveCurrentConfig()
	if v.currentIndex < len(v.servers)-1 {
		v.currentIndex++
		v.buildFormForCurrentServer()
		v.app.GetApp().SetFocus(v.form)
	}
}

func (v *ServerConfigView) saveCurrentConfig() {
	if v.currentIndex >= len(v.servers) {
		return
	}

	server := v.servers[v.currentIndex]
	envValues := v.envValues[server.Name]

	cfg, err := registry.TransformToConfig(server, envValues)
	if err != nil {
		// Store a basic config anyway
		cfg = &config.ServerConfig{
			Env: envValues,
		}
	}

	v.app.SetServerConfig(server.Name, cfg)
}

func (v *ServerConfigView) saveAll() {
	// Save all servers
	for i, server := range v.servers {
		envValues := v.envValues[server.Name]
		cfg, err := registry.TransformToConfig(server, envValues)
		if err != nil {
			cfg = &config.ServerConfig{
				Env: envValues,
			}
		}
		v.app.SetServerConfig(server.Name, cfg)

		// Move to next for UI state
		v.currentIndex = i
	}

	v.app.ShowReview()
}

func (v *ServerConfigView) skip() {
	// Skip configuration and go to review
	for _, server := range v.servers {
		envValues := v.envValues[server.Name]
		cfg, _ := registry.TransformToConfig(server, envValues)
		if cfg != nil {
			v.app.SetServerConfig(server.Name, cfg)
		}
	}
	v.app.ShowReview()
}

func (v *ServerConfigView) cancel() {
	v.app.GoBack()
}

// Layout returns the view layout
func (v *ServerConfigView) Layout() tview.Primitive {
	// Help text
	helpText := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText("[black:aqua] Tab [white:-] Next Field  [black:green] ⏎ [white:-] Confirm  [black:gray] Esc [white:-] Cancel")

	// Main layout
	v.layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(v.form, 80, 0, true).
			AddItem(nil, 0, 1, false), 0, 3, true).
		AddItem(helpText, 1, 0, false).
		AddItem(nil, 0, 1, false)

	return v.layout
}
