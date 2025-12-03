package main

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"

	"mcpc/cmd"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	app := &cli.Command{
		Name:    "mcpc",
		Usage:   "MCP Server Configuration Tool",
		Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date),
		Description: `mcpc helps you initialize and manage .mcp.json configuration files
by searching and selecting MCP servers from the official registry.

Use 'mcpc init' to launch the interactive TUI, or use the other
commands for non-interactive operations.`,
		Commands: []*cli.Command{
			cmd.InitCommand(),
			cmd.AddCommand(),
			cmd.SearchCommand(),
			cmd.ValidateCommand(),
			cmd.CacheCommand(),
			cmd.TemplateCommand(),
		},
		DefaultCommand: "init",
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
