package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"mcpc/internal/cache"
	"mcpc/internal/config"
	"mcpc/internal/registry"
)

// AddCommand returns the add command
func AddCommand() *cli.Command {
	return &cli.Command{
		Name:      "add",
		Usage:     "Add a server to .mcp.json non-interactively",
		ArgsUsage: "<server-name>",
		Description: `Add a server from the MCP registry to your configuration file.
Environment variables can be passed via --env flags.

Examples:
  mcpc add github
  mcpc add openai --env OPENAI_API_KEY=sk-xxx
  mcpc add postgres --env DATABASE_URL=postgres://... --output config.json`,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output path for .mcp.json",
				Value:   ".mcp.json",
			},
			&cli.StringSliceFlag{
				Name:    "env",
				Aliases: []string{"e"},
				Usage:   "Environment variable in KEY=VALUE format (can be used multiple times)",
			},
			&cli.BoolFlag{
				Name:  "json",
				Usage: "Output result as JSON",
			},
		},
		Action: runAdd,
	}
}

func runAdd(ctx context.Context, cmd *cli.Command) error {
	args := cmd.Args()
	if args.Len() == 0 {
		return fmt.Errorf("server name is required")
	}

	serverName := args.First()
	outputPath := cmd.String("output")
	envFlags := cmd.StringSlice("env")
	jsonOutput := cmd.Bool("json")

	// Parse environment variables
	envVars := make(map[string]string)
	for _, env := range envFlags {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid env format: %s (expected KEY=VALUE)", env)
		}
		envVars[parts[0]] = parts[1]
	}

	// Load servers from cache or API
	c, err := cache.NewCache(1 * time.Hour)
	if err != nil {
		return fmt.Errorf("failed to initialize cache: %w", err)
	}

	servers, hit, err := c.Get()
	if err != nil || !hit {
		client := registry.NewClient()
		fetchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		servers, err = client.FetchAll(fetchCtx)
		if err != nil {
			return fmt.Errorf("failed to fetch servers: %w", err)
		}
		_ = c.Set(servers)
	}

	// Find the server
	var targetServer *registry.Server
	for _, s := range servers {
		if strings.EqualFold(s.Name, serverName) || strings.EqualFold(s.ID, serverName) {
			serverCopy := s
			targetServer = &serverCopy
			break
		}
	}

	if targetServer == nil {
		return fmt.Errorf("server not found: %s", serverName)
	}

	// Transform to config
	serverConfig, err := registry.TransformToConfig(targetServer, envVars)
	if err != nil {
		return fmt.Errorf("failed to transform server: %w", err)
	}

	// Load existing config or create new
	writer := config.NewWriter(outputPath)
	var mcpConfig *config.MCPConfig

	if writer.Exists() {
		mcpConfig, err = writer.Read()
		if err != nil {
			return fmt.Errorf("failed to read existing config: %w", err)
		}
	} else {
		mcpConfig = &config.MCPConfig{
			MCPServers: make(map[string]*config.ServerConfig),
		}
	}

	// Add the server
	mcpConfig.MCPServers[targetServer.Name] = serverConfig

	// Validate
	validator := config.NewValidator()
	validationResult := validator.ValidateConfig(mcpConfig)
	if !validationResult.IsValid() {
		if jsonOutput {
			errors := make([]string, len(validationResult.Errors))
			for i, e := range validationResult.Errors {
				errors[i] = e.Error()
			}
			result := map[string]interface{}{
				"success": false,
				"errors":  errors,
			}
			return outputJSON(result)
		}
		fmt.Fprintf(os.Stderr, "Warning: Configuration has validation errors:\n")
		for _, e := range validationResult.Errors {
			fmt.Fprintf(os.Stderr, "  - %s\n", e.Error())
		}
	}

	// Write config
	if err := writer.Write(mcpConfig); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	if jsonOutput {
		result := map[string]interface{}{
			"success": true,
			"server":  targetServer.Name,
			"output":  outputPath,
		}
		return outputJSON(result)
	}

	fmt.Printf("Added %s to %s\n", targetServer.Name, outputPath)
	return nil
}

func outputJSON(data interface{}) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}
