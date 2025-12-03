package tui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"mcpc/internal/template"
)

// TemplateSaveDialog handles saving the current selection as a template
type TemplateSaveDialog struct {
	app    *App
	form   *tview.Form
	layout *tview.Flex
}

// NewTemplateSaveDialog creates a new template save dialog
func NewTemplateSaveDialog(app *App) *TemplateSaveDialog {
	d := &TemplateSaveDialog{
		app: app,
	}

	d.setupForm()
	return d
}

func (d *TemplateSaveDialog) setupForm() {
	d.form = tview.NewForm()
	d.form.SetBorder(true).SetTitle(" Save Template ")
	d.form.SetButtonsAlign(tview.AlignCenter)
	d.form.SetFieldBackgroundColor(tcell.ColorLightGray)
	d.form.SetFieldTextColor(tcell.ColorBlack)

	var templateName string
	var templateDescription string

	d.form.AddInputField("Name", "", 40, nil, func(text string) {
		templateName = text
	})

	d.form.AddInputField("Description", "", 40, nil, func(text string) {
		templateDescription = text
	})

	// Show selected servers - use name@version as the key
	selected := d.app.GetSelectedServers()
	serverKeys := make([]string, 0, len(selected))
	for _, server := range selected {
		serverKey := server.Name + "@" + server.Version
		serverKeys = append(serverKeys, serverKey)
	}

	serverText := "None"
	if len(serverKeys) > 0 {
		if len(serverKeys) <= 3 {
			serverText = ""
			for i, key := range serverKeys {
				if i > 0 {
					serverText += ", "
				}
				serverText += key
			}
		} else {
			serverText = serverKeys[0] + ", " + serverKeys[1] + "... +" + string(rune('0'+len(serverKeys)-2)) + " more"
		}
	}

	d.form.AddTextView("Servers", serverText, 40, 1, true, false)

	d.form.AddButton("Save", func() {
		d.save(templateName, templateDescription, serverKeys)
	})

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

func (d *TemplateSaveDialog) save(name, description string, servers []string) {
	if name == "" {
		d.app.ShowError("Template name is required.")
		return
	}

	if len(servers) == 0 {
		d.app.ShowError("No servers selected.\n\nSelect servers before saving a template.")
		return
	}

	templateMgr := d.app.GetTemplateManager()

	// Check if template exists
	if templateMgr.Exists(name) {
		// Show confirmation
		modal := tview.NewModal().
			SetText("Template \"" + name + "\" already exists.\n\nOverwrite?").
			AddButtons([]string{"Overwrite", "Cancel"}).
			SetDoneFunc(func(buttonIndex int, buttonLabel string) {
				d.app.GetPages().RemovePage("confirm")
				if buttonLabel == "Overwrite" {
					d.doSave(templateMgr, name, description, servers)
				}
			})
		d.app.GetPages().AddPage("confirm", modal, true, true)
		return
	}

	d.doSave(templateMgr, name, description, servers)
}

func (d *TemplateSaveDialog) doSave(templateMgr *template.Manager, name, description string, servers []string) {
	tmpl := template.NewTemplate(name, description, servers)

	if err := templateMgr.Save(tmpl); err != nil {
		d.app.ShowError("Failed to save template:\n\n" + err.Error())
		return
	}

	d.app.ShowSuccess("Template \""+name+"\" saved.", func() {
		d.app.GoBack()
	})
}

// Layout returns the dialog layout
func (d *TemplateSaveDialog) Layout() tview.Primitive {
	// Help text
	helpText := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText("[black:aqua] Tab [white:-] Next Field  [black:green] ⏎ [white:-] Confirm  [black:gray] Esc [white:-] Cancel")

	// Main layout
	d.layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(d.form, 60, 0, true).
			AddItem(nil, 0, 1, false), 0, 2, true).
		AddItem(helpText, 1, 0, false).
		AddItem(nil, 0, 1, false)

	return d.layout
}
