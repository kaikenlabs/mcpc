package cmd

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"mcpc/internal/tui"
)

// InitCommand returns the init command
func InitCommand() *cli.Command {
	return &cli.Command{
		Name:  "init",
		Usage: "Initialize MCP configuration interactively",
		Description: `Launch an interactive TUI to search, select, and configure MCP servers.
The configuration will be saved to .mcp.json in the current directory.

Examples:
  mcpc init
  mcpc init --output ~/.config/claude/.mcp.json`,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output path for .mcp.json",
				Value:   ".mcp.json",
			},
		},
		Action: runInit,
	}
}

func runInit(ctx context.Context, cmd *cli.Command) error {
	outputPath := cmd.String("output")

	app, err := tui.NewApp(outputPath)
	if err != nil {
		return fmt.Errorf("failed to initialize TUI: %w", err)
	}

	return app.Run()
}
