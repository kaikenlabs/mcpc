package tui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"mcpc/internal/template"
)

// TemplateLoadDialog handles loading a saved template
type TemplateLoadDialog struct {
	app          *App
	textView     *tview.TextView
	layout       *tview.Flex
	templates    []*template.Template
	currentIndex int
	hasError     bool
}

// NewTemplateLoadDialog creates a new template load dialog
func NewTemplateLoadDialog(app *App) *TemplateLoadDialog {
	d := &TemplateLoadDialog{
		app: app,
	}

	d.loadTemplates()
	d.setupView()
	return d
}

func (d *TemplateLoadDialog) loadTemplates() {
	templateMgr := d.app.GetTemplateManager()
	templates, err := templateMgr.List()
	if err != nil {
		d.hasError = true
		d.templates = nil
		return
	}

	d.templates = templates
}

func (d *TemplateLoadDialog) setupView() {
	d.textView = tview.NewTextView()
	d.textView.SetBorder(true).SetTitle(" Load Template ")
	d.textView.SetDynamicColors(true)
	d.textView.SetScrollable(true)

	d.updateDisplay()

	d.textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			d.app.GoBack()
			return nil
		case tcell.KeyEnter:
			d.loadSelected()
			return nil
		case tcell.KeyDelete, tcell.KeyBackspace2:
			d.deleteSelected()
			return nil
		case tcell.KeyUp, tcell.KeyLeft:
			d.moveSelection(-1)
			return nil
		case tcell.KeyDown, tcell.KeyRight:
			d.moveSelection(1)
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'd':
				d.deleteSelected()
				return nil
			case 'j':
				d.moveSelection(1)
				return nil
			case 'k':
				d.moveSelection(-1)
				return nil
			}
		}
		return event
	})
}

func (d *TemplateLoadDialog) updateDisplay() {
	d.textView.Clear()

	if d.hasError {
		_, _ = fmt.Fprintf(d.textView, "[red]Error loading templates[white]\n")
		return
	}

	if len(d.templates) == 0 {
		_, _ = fmt.Fprintf(d.textView, "[yellow]No templates found[white]\n\n")
		_, _ = fmt.Fprintf(d.textView, "Press 's' in the server list to save a template.\n")
		return
	}

	for i, tmpl := range d.templates {
		// Highlight selected template
		if i == d.currentIndex {
			_, _ = fmt.Fprintf(d.textView, "[black:white:b] %s [-:-:-]\n", tmpl.Name)
		} else {
			_, _ = fmt.Fprintf(d.textView, "[white::b]%s[white::-]\n", tmpl.Name)
		}

		// Description (indented)
		if tmpl.Description != "" {
			_, _ = fmt.Fprintf(d.textView, "  [gray]%s[-]\n", tmpl.Description)
		}

		// Server count and list
		_, _ = fmt.Fprintf(d.textView, "  [blue][%d servers][-]\n", len(tmpl.Servers))
		for _, server := range tmpl.Servers {
			_, _ = fmt.Fprintf(d.textView, "    [green]•[-] %s\n", server)
		}

		// Add spacing between templates
		if i < len(d.templates)-1 {
			_, _ = fmt.Fprintf(d.textView, "\n")
		}
	}
}

func (d *TemplateLoadDialog) moveSelection(delta int) {
	if len(d.templates) == 0 {
		return
	}

	d.currentIndex += delta
	if d.currentIndex < 0 {
		d.currentIndex = 0
	} else if d.currentIndex >= len(d.templates) {
		d.currentIndex = len(d.templates) - 1
	}

	d.updateDisplay()
}

func (d *TemplateLoadDialog) loadSelected() {
	if len(d.templates) == 0 || d.currentIndex >= len(d.templates) {
		return
	}

	name := d.templates[d.currentIndex].Name
	d.loadTemplate(name)
}

func (d *TemplateLoadDialog) loadTemplate(name string) {
	templateMgr := d.app.GetTemplateManager()
	tmpl, err := templateMgr.Load(name)
	if err != nil {
		d.app.ShowError("Failed to load template:\n\n" + err.Error())
		return
	}

	// Build a set of template server keys (name@version) for quick lookup
	templateServers := make(map[string]bool)
	for _, serverKey := range tmpl.Servers {
		templateServers[serverKey] = true
	}

	// Close the dialog first
	d.app.GoBack()

	// Create a new server list view
	serverList := NewServerListView(d.app)

	// Match template servers to actual servers by exact name@version key
	matchCount := 0
	for _, server := range serverList.filtered {
		serverKey := server.Name + "@" + server.Version
		if templateServers[serverKey] {
			serverList.selected[serverKey] = true
			matchCount++
		}
	}

	if matchCount == 0 {
		d.app.ShowError(fmt.Sprintf("Template \"%s\" contains %d server(s),\nbut none were found in the current list.\n\nThe servers may have been renamed or removed.",
			name, len(tmpl.Servers)))
		return
	}

	// Update the table to show selections
	serverList.updateTable()
	serverList.updateSelectedPanel()

	// Replace the server list page
	d.app.GetPages().RemovePage("server-list")
	d.app.GetPages().AddPage("server-list", serverList.Layout(), true, true)

	msg := fmt.Sprintf("Template \"%s\" loaded.\n\n%d of %d servers found and selected.",
		name, matchCount, len(tmpl.Servers))

	if matchCount < len(tmpl.Servers) {
		msg += "\n\nSome servers were not found in the registry."
	}

	d.app.ShowSuccess(msg, nil)
}

func (d *TemplateLoadDialog) deleteSelected() {
	if len(d.templates) == 0 || d.currentIndex >= len(d.templates) {
		return
	}

	name := d.templates[d.currentIndex].Name

	// Confirmation modal
	modal := tview.NewModal().
		SetText(fmt.Sprintf("Delete template \"%s\"?", name)).
		AddButtons([]string{"Delete", "Cancel"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			d.app.GetPages().RemovePage("confirm")
			if buttonLabel == "Delete" {
				d.doDelete(name)
			}
		})

	d.app.GetPages().AddPage("confirm", modal, true, true)
}

func (d *TemplateLoadDialog) doDelete(name string) {
	templateMgr := d.app.GetTemplateManager()

	if err := templateMgr.Delete(name); err != nil {
		d.app.ShowError("Failed to delete template:\n\n" + err.Error())
		return
	}

	// Refresh the list
	d.app.GoBack()
	loadDialog := NewTemplateLoadDialog(d.app)
	d.app.GetPages().AddPage("template-load", loadDialog.Layout(), true, true)

	d.app.ShowSuccess(fmt.Sprintf("Template \"%s\" deleted.", name), nil)
}

// Layout returns the dialog layout
func (d *TemplateLoadDialog) Layout() tview.Primitive {
	// Help text
	helpText := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText("[black:green] ⏎ [white:-] Load  [black:red] d [white:-] Delete  [black:aqua] ↑↓ [white:-] Navigate  [black:gray] Esc [white:-] Cancel")

	// Main layout
	d.layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(d.textView, 60, 0, true).
			AddItem(nil, 0, 1, false), 0, 2, true).
		AddItem(helpText, 1, 0, false).
		AddItem(nil, 0, 1, false)

	return d.layout
}
