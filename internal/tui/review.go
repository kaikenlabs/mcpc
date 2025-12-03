package tui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"mcpc/internal/config"
)

// ReviewView displays the configuration review before writing
type ReviewView struct {
	app      *App
	textView *tview.TextView
	layout   *tview.Flex
}

// NewReviewView creates a new review view
func NewReviewView(app *App) *ReviewView {
	v := &ReviewView{
		app: app,
	}

	v.setupView()
	return v
}

func (v *ReviewView) setupView() {
	v.textView = tview.NewTextView().
		SetDynamicColors(true).
		SetWordWrap(true).
		SetScrollable(true)

	v.textView.SetBorder(true).SetTitle(" Review Configuration ")

	v.buildPreview()

	v.textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			v.app.GoBack()
			return nil
		case tcell.KeyEnter:
			v.writeConfig()
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'w':
				v.writeConfig()
				return nil
			case 'b':
				v.app.GoBack()
				return nil
			case 'q':
				v.app.GoBack()
				return nil
			}
		}
		return event
	})
}

func (v *ReviewView) buildPreview() {
	var preview strings.Builder

	configs := v.app.GetServerConfigs()
	selectedServers := v.app.GetSelectedServers()

	preview.WriteString("[yellow]Configuration Preview[white]\n")
	preview.WriteString(fmt.Sprintf("[aqua]Output:[white] %s\n", v.app.GetOutputPath()))
	preview.WriteString(fmt.Sprintf("[aqua]Servers:[white] %d configured\n\n", len(configs)))

	for name, cfg := range configs {
		preview.WriteString(fmt.Sprintf("[green]━━━ %s ━━━[white]\n", name))

		// Show server info if available
		if server, ok := selectedServers[name]; ok && server.Description != "" {
			desc := server.Description
			if len(desc) > 60 {
				desc = desc[:57] + "..."
			}
			preview.WriteString(fmt.Sprintf("[gray]%s[white]\n", desc))
		}

		// Show command/URL
		if cfg.Command != "" {
			preview.WriteString(fmt.Sprintf("[aqua]Command:[white] %s\n", cfg.Command))
			if len(cfg.Args) > 0 {
				preview.WriteString(fmt.Sprintf("[aqua]Args:[white] %v\n", cfg.Args))
			}
		} else if cfg.URL != "" {
			preview.WriteString(fmt.Sprintf("[aqua]URL:[white] %s\n", cfg.URL))
		}

		// Show transport
		if cfg.Transport != "" {
			preview.WriteString(fmt.Sprintf("[aqua]Transport:[white] %s\n", cfg.Transport))
		}

		// Show environment variables
		if len(cfg.Env) > 0 {
			preview.WriteString("[aqua]Environment:[white]\n")
			for key, value := range cfg.Env {
				displayValue := value
				// Mask potential secrets
				if strings.Contains(strings.ToLower(key), "key") ||
					strings.Contains(strings.ToLower(key), "secret") ||
					strings.Contains(strings.ToLower(key), "token") ||
					strings.Contains(strings.ToLower(key), "password") {
					if len(value) > 4 {
						displayValue = value[:2] + "***" + value[len(value)-2:]
					} else if len(value) > 0 {
						displayValue = "***"
					}
				}
				preview.WriteString(fmt.Sprintf("  [yellow]%s[white]: %s\n", key, displayValue))
			}
		}

		preview.WriteString("\n")
	}

	// Validation
	preview.WriteString("[yellow]━━━ Validation ━━━[white]\n")

	mcpConfig := &config.MCPConfig{
		MCPServers: configs,
	}

	validator := config.NewValidator()
	result := validator.ValidateConfig(mcpConfig)

	if result.IsValid() {
		preview.WriteString("[green]✓ Configuration is valid[white]\n")
	} else {
		for _, err := range result.Errors {
			preview.WriteString(fmt.Sprintf("[red]✗ %s[white]\n", err.Error()))
		}
	}

	v.textView.SetText(preview.String())
}

func (v *ReviewView) writeConfig() {
	configs := v.app.GetServerConfigs()

	if len(configs) == 0 {
		v.app.ShowError("No servers configured.")
		return
	}

	// Validate before writing
	mcpConfig := &config.MCPConfig{
		MCPServers: configs,
	}

	validator := config.NewValidator()
	result := validator.ValidateConfig(mcpConfig)

	if !result.IsValid() {
		var errMsg strings.Builder
		errMsg.WriteString("Configuration has errors:\n\n")
		for _, err := range result.Errors {
			errMsg.WriteString(fmt.Sprintf("• %s\n", err.Error()))
		}
		errMsg.WriteString("\nFix these issues before saving.")
		v.app.ShowError(errMsg.String())
		return
	}

	// Write configuration
	writer := config.NewWriter(v.app.GetOutputPath())

	// Check if file exists and merge
	if writer.Exists() {
		existingConfig, err := writer.Read()
		if err == nil {
			// Merge existing with new configs
			for name, cfg := range configs {
				existingConfig.MCPServers[name] = cfg
			}
			mcpConfig = existingConfig
		}
	}

	err := writer.Write(mcpConfig)
	if err != nil {
		v.app.ShowError(fmt.Sprintf("Failed to write configuration:\n\n%s", err.Error()))
		return
	}

	v.app.ShowSuccess(
		fmt.Sprintf("Configuration saved to:\n%s\n\n%d server(s) configured.", v.app.GetOutputPath(), len(configs)),
		func() {
			v.app.Stop()
		},
	)
}

// Layout returns the view layout
func (v *ReviewView) Layout() tview.Primitive {
	// Help text
	helpText := tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter).
		SetText("[black:green] w [white:-] Write  [black:aqua] b [white:-] Back  [black:aqua] ↑↓ [white:-] Scroll  [black:gray] Esc [white:-] Cancel")

	// Main layout
	v.layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(v.textView, 80, 0, true).
			AddItem(nil, 0, 1, false), 0, 3, true).
		AddItem(helpText, 1, 0, false).
		AddItem(nil, 0, 1, false)

	return v.layout
}
