package tui

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"mcpc/internal/custom"
)

// CustomServerDialog handles adding/editing custom servers
type CustomServerDialog struct {
	app       *App
	form      *tview.Form
	layout    *tview.Flex
	isEditing bool
	existing  *custom.Server

	// Form values
	name        string
	description string
	serverType  string
	command     string
	args        string
	url         string
	transport   string
	envVars     string
}

// NewCustomServerDialog creates a new custom server dialog
func NewCustomServerDialog(app *App, existing *custom.Server) *CustomServerDialog {
	d := &CustomServerDialog{
		app:        app,
		isEditing:  existing != nil,
		existing:   existing,
		serverType: "stdio",
		transport:  "sse",
	}

	// Pre-fill if editing
	if existing != nil {
		d.name = existing.Name
		d.description = existing.Description
		d.serverType = existing.Type
		d.command = existing.Command
		d.args = strings.Join(existing.Args, " ")
		d.url = existing.URL
		d.transport = existing.Transport
		if len(existing.Env) > 0 {
			envPairs := make([]string, 0, len(existing.Env))
			for k, v := range existing.Env {
				envPairs = append(envPairs, k+"="+v)
			}
			d.envVars = strings.Join(envPairs, "\n")
		}
	}

	d.setupForm()
	return d
}

func (d *CustomServerDialog) setupForm() {
	d.form = tview.NewForm()
	if d.isEditing {
		d.form.SetBorder(true).SetTitle(" Edit Custom Server ")
	} else {
		d.form.SetBorder(true).SetTitle(" Add Custom Server ")
	}
	d.form.SetButtonsAlign(tview.AlignCenter)
	d.form.SetFieldBackgroundColor(tcell.ColorLightGray)
	d.form.SetFieldTextColor(tcell.ColorBlack)

	d.buildForm()
}

func (d *CustomServerDialog) buildForm() {
	d.form.Clear(true)

	// Name field
	d.form.AddInputField("Name *", d.name, 40, nil, func(text string) {
		d.name = text
	})

	// Description field
	d.form.AddInputField("Description", d.description, 40, nil, func(text string) {
		d.description = text
	})

	// Type dropdown
	typeOptions := []string{"stdio", "remote"}
	initialType := 0
	if d.serverType == "remote" {
		initialType = 1
	}
	d.form.AddDropDown("Type", typeOptions, initialType, func(option string, index int) {
		if d.serverType != option {
			d.serverType = option
			d.rebuildTypeFields()
		}
	})

	d.addTypeSpecificFields()

	// Environment variables
	d.form.AddTextArea("Env Vars", d.envVars, 40, 3, 0, func(text string) {
		d.envVars = text
	})
	d.form.AddTextView("", "Format: KEY=value (one per line)", 40, 1, true, false)

	// Buttons
	d.form.AddButton("Save", d.save)
	d.form.AddButton("Cancel", func() {
		d.app.GoBack()
	})

	d.form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			d.app.GoBack()
			return nil
		}
		return event
	})
}

func (d *CustomServerDialog) addTypeSpecificFields() {
	if d.serverType == "stdio" {
		// Command field
		d.form.AddInputField("Command *", d.command, 40, nil, func(text string) {
			d.command = text
		})

		// Args field
		d.form.AddInputField("Arguments", d.args, 40, nil, func(text string) {
			d.args = text
		})
		d.form.AddTextView("", "[gray]e.g.: -i -v path or \"-i\", \"-v\", \"path\"", 40, 1, true, false)
	} else {
		// URL field
		d.form.AddInputField("URL *", d.url, 40, nil, func(text string) {
			d.url = text
		})

		// Transport dropdown
		transportOptions := []string{"sse", "http", "streamable-http"}
		initialTransport := 0
		for i, t := range transportOptions {
			if t == d.transport {
				initialTransport = i
				break
			}
		}
		d.form.AddDropDown("Transport", transportOptions, initialTransport, func(option string, index int) {
			d.transport = option
		})
	}
}

func (d *CustomServerDialog) rebuildTypeFields() {
	// Store current focus
	d.buildForm()
	d.app.GetApp().SetFocus(d.form)
}

func (d *CustomServerDialog) save() {
	// Validate
	if d.name == "" {
		d.app.ShowError("Server name is required.")
		return
	}

	if d.serverType == "stdio" && d.command == "" {
		d.app.ShowError("Command is required for stdio servers.")
		return
	}

	if d.serverType == "remote" && d.url == "" {
		d.app.ShowError("URL is required for remote servers.")
		return
	}

	// Parse environment variables
	env := make(map[string]string)
	if d.envVars != "" {
		lines := strings.Split(d.envVars, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				env[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
			}
		}
	}

	// Create server
	var server *custom.Server
	if d.serverType == "stdio" {
		args := parseArgs(d.args)
		server = custom.NewStdioServer(d.name, d.description, d.command, args, env)
	} else {
		server = custom.NewRemoteServer(d.name, d.description, d.url, d.transport, env)
	}

	// Get or create manager
	manager, err := custom.NewManager()
	if err != nil {
		d.app.ShowError("Failed to initialize custom server manager:\n\n" + err.Error())
		return
	}

	// Check for duplicate name (if not editing or name changed)
	if !d.isEditing || (d.existing != nil && d.existing.Name != d.name) {
		if manager.Exists(d.name) {
			d.app.ShowError("A custom server with this name already exists.")
			return
		}
	}

	// If editing and name changed, delete old one
	if d.isEditing && d.existing != nil && d.existing.Name != d.name {
		_ = manager.Delete(d.existing.Name)
	}

	// Save
	if err := manager.Save(server); err != nil {
		d.app.ShowError("Failed to save custom server:\n\n" + err.Error())
		return
	}

	action := "added"
	if d.isEditing {
		action = "updated"
	}

	d.app.ShowSuccess("Custom server \""+d.name+"\" "+action+".", func() {
		d.app.RefreshServerList()
		d.app.GoBack()
	})
}

// Layout returns the dialog layout
func (d *CustomServerDialog) Layout() tview.Primitive {
	// Help text
	helpText := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText("[black:aqua] Tab [white:-] Next Field  [black:green] Enter [white:-] Confirm  [black:gray] Esc [white:-] Cancel")

	// Main layout
	d.layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(d.form, 60, 0, true).
			AddItem(nil, 0, 1, false), 0, 3, true).
		AddItem(helpText, 1, 0, false).
		AddItem(nil, 0, 1, false)

	return d.layout
}

// parseArgs parses argument string, handling multiple formats:
// - Space-separated: run -i -v path --rm image
// - Comma-separated with quotes: "run", "-i", "-v", "path", "--rm", "image"
// - JSON array: ["run", "-i", "-v", "path", "--rm", "image"]
func parseArgs(input string) []string {
	if input == "" {
		return nil
	}

	// Trim whitespace and brackets
	input = strings.TrimSpace(input)
	input = strings.TrimPrefix(input, "[")
	input = strings.TrimSuffix(input, "]")

	var args []string

	// Check if it looks like comma-separated format (contains ", or ",)
	if strings.Contains(input, "\",") || strings.Contains(input, ", \"") {
		// Split by comma
		parts := strings.Split(input, ",")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			// Remove surrounding quotes
			part = strings.Trim(part, "\"'")
			if part != "" {
				args = append(args, part)
			}
		}
	} else {
		// Space-separated format
		args = strings.Fields(input)
		// Still clean up any quotes
		for i, arg := range args {
			args[i] = strings.Trim(arg, "\"'")
		}
	}

	return args
}
