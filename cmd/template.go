package cmd

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"mcpc/internal/template"
)

// TemplateCommand returns the template command with subcommands
func TemplateCommand() *cli.Command {
	return &cli.Command{
		Name:  "template",
		Usage: "Manage server templates",
		Description: `Commands for managing saved server templates.
Templates store a list of server names for quick reuse.`,
		Commands: []*cli.Command{
			{
				Name:    "list",
				Aliases: []string{"ls"},
				Usage:   "List all templates",
				Action:  runTemplateList,
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "json",
						Usage: "Output result as JSON",
					},
				},
			},
			{
				Name:      "show",
				Usage:     "Show template details",
				ArgsUsage: "<name>",
				Action:    runTemplateShow,
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "json",
						Usage: "Output result as JSON",
					},
				},
			},
			{
				Name:      "create",
				Usage:     "Create a new template",
				ArgsUsage: "<name> <server1> [server2] ...",
				Action:    runTemplateCreate,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "description",
						Aliases: []string{"d"},
						Usage:   "Template description",
					},
				},
			},
			{
				Name:      "delete",
				Aliases:   []string{"rm"},
				Usage:     "Delete a template",
				ArgsUsage: "<name>",
				Action:    runTemplateDelete,
			},
			{
				Name:   "path",
				Usage:  "Show templates directory path",
				Action: runTemplatePath,
			},
		},
	}
}

func runTemplateList(ctx context.Context, cmd *cli.Command) error {
	jsonOutput := cmd.Bool("json")

	mgr, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	templates, err := mgr.List()
	if err != nil {
		return fmt.Errorf("failed to list templates: %w", err)
	}

	if jsonOutput {
		return outputJSON(templates)
	}

	if len(templates) == 0 {
		fmt.Println("No templates found")
		fmt.Println("\nCreate one with: mcpc template create <name> <server1> [server2] ...")
		return nil
	}

	fmt.Println("Templates:")
	for _, t := range templates {
		desc := ""
		if t.Description != "" {
			desc = " - " + t.Description
		}
		fmt.Printf("  %s (%d servers)%s\n", t.Name, len(t.Servers), desc)
	}

	return nil
}

func runTemplateShow(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("template name is required")
	}

	name := cmd.Args().First()
	jsonOutput := cmd.Bool("json")

	mgr, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	tmpl, err := mgr.Load(name)
	if err != nil {
		return fmt.Errorf("failed to load template: %w", err)
	}

	if jsonOutput {
		return outputJSON(tmpl)
	}

	fmt.Printf("Name: %s\n", tmpl.Name)
	if tmpl.Description != "" {
		fmt.Printf("Description: %s\n", tmpl.Description)
	}
	fmt.Printf("Servers (%d):\n", len(tmpl.Servers))
	for _, s := range tmpl.Servers {
		fmt.Printf("  - %s\n", s)
	}

	return nil
}

func runTemplateCreate(ctx context.Context, cmd *cli.Command) error {
	args := cmd.Args().Slice()
	if len(args) < 2 {
		return fmt.Errorf("usage: mcpc template create <name> <server1> [server2] ...")
	}

	name := args[0]
	servers := args[1:]
	description := cmd.String("description")

	mgr, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	// Check if template already exists
	if mgr.Exists(name) {
		return fmt.Errorf("template %q already exists (use delete first to replace)", name)
	}

	tmpl := template.NewTemplate(name, description, servers)

	if err := mgr.Save(tmpl); err != nil {
		return fmt.Errorf("failed to save template: %w", err)
	}

	fmt.Printf("Template %q created with %d server(s)\n", name, len(servers))
	return nil
}

func runTemplateDelete(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("template name is required")
	}

	name := cmd.Args().First()

	mgr, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	if err := mgr.Delete(name); err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	fmt.Printf("Template %q deleted\n", name)
	return nil
}

func runTemplatePath(ctx context.Context, cmd *cli.Command) error {
	mgr, err := template.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	fmt.Println(mgr.Path())
	return nil
}
