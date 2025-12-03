package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"

	"mcpc/internal/config"
)

// ValidateCommand returns the validate command
func ValidateCommand() *cli.Command {
	return &cli.Command{
		Name:      "validate",
		Usage:     "Validate an .mcp.json configuration file",
		ArgsUsage: "[file]",
		Description: `Validate the structure and content of an MCP configuration file.
If no file is specified, validates .mcp.json in the current directory.

Examples:
  mcpc validate
  mcpc validate ~/.config/claude/.mcp.json
  mcpc validate --json`,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "json",
				Usage: "Output result as JSON",
			},
		},
		Action: runValidate,
	}
}

func runValidate(ctx context.Context, cmd *cli.Command) error {
	filePath := ".mcp.json"
	if cmd.Args().Len() > 0 {
		filePath = cmd.Args().First()
	}

	jsonOutput := cmd.Bool("json")

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		if jsonOutput {
			return outputJSON(map[string]interface{}{
				"valid":  false,
				"file":   filePath,
				"errors": []string{"file not found"},
			})
		}
		return fmt.Errorf("file not found: %s", filePath)
	}

	// Read configuration
	writer := config.NewWriter(filePath)
	mcpConfig, err := writer.Read()
	if err != nil {
		if jsonOutput {
			return outputJSON(map[string]interface{}{
				"valid":  false,
				"file":   filePath,
				"errors": []string{fmt.Sprintf("failed to parse: %s", err.Error())},
			})
		}
		return fmt.Errorf("failed to parse %s: %w", filePath, err)
	}

	// Validate
	validator := config.NewValidator()
	result := validator.ValidateConfig(mcpConfig)

	if jsonOutput {
		output := map[string]interface{}{
			"valid":   result.IsValid(),
			"file":    filePath,
			"servers": len(mcpConfig.MCPServers),
		}
		if !result.IsValid() {
			errors := make([]string, len(result.Errors))
			for i, e := range result.Errors {
				errors[i] = e.Error()
			}
			output["errors"] = errors
		}
		return outputJSON(output)
	}

	if !result.IsValid() {
		fmt.Printf("❌ %s is invalid\n\n", filePath)
		fmt.Println("Errors:")
		for _, e := range result.Errors {
			fmt.Printf("  • %s\n", e.Error())
		}
		return fmt.Errorf("validation failed with %d error(s)", len(result.Errors))
	}

	fmt.Printf("✅ %s is valid\n", filePath)
	fmt.Printf("   %d server(s) configured\n", len(mcpConfig.MCPServers))

	return nil
}
