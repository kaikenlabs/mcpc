package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"mcpc/internal/cache"
	"mcpc/internal/registry"
)

// SearchCommand returns the search command
func SearchCommand() *cli.Command {
	return &cli.Command{
		Name:      "search",
		Usage:     "Search for MCP servers",
		ArgsUsage: "<query>",
		Description: `Search the MCP registry for servers matching the query.
Searches server names, descriptions, and IDs.

Examples:
  mcpc search github
  mcpc search database
  mcpc search "file system"`,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "json",
				Usage: "Output result as JSON",
			},
			&cli.IntFlag{
				Name:    "limit",
				Aliases: []string{"n"},
				Usage:   "Maximum number of results",
				Value:   10,
			},
		},
		Action: runSearch,
	}
}

func runSearch(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("search query is required")
	}

	query := strings.Join(cmd.Args().Slice(), " ")
	jsonOutput := cmd.Bool("json")
	limit := cmd.Int("limit")

	// Load servers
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

	// Search
	queryLower := strings.ToLower(query)
	var results []registry.Server

	for _, s := range servers {
		if strings.Contains(strings.ToLower(s.Name), queryLower) ||
			strings.Contains(strings.ToLower(s.Title), queryLower) ||
			strings.Contains(strings.ToLower(s.Description), queryLower) ||
			strings.Contains(strings.ToLower(s.ID), queryLower) {
			results = append(results, s)
			if int64(len(results)) >= limit {
				break
			}
		}
	}

	if jsonOutput {
		return outputJSON(results)
	}

	if len(results) == 0 {
		fmt.Printf("No servers found matching %q\n", query)
		return nil
	}

	fmt.Printf("Found %d server(s) matching %q:\n\n", len(results), query)
	for _, s := range results {
		serverType := registry.GetServerType(&s)
		desc := s.Description
		if len(desc) > 60 {
			desc = desc[:57] + "..."
		}
		// Show title and name, or just name if no title
		if s.Title != "" {
			fmt.Printf("  [%s] %s\n", serverType, s.Title)
			fmt.Printf("      %s\n", s.Name)
		} else {
			fmt.Printf("  [%s] %s\n", serverType, s.Name)
		}
		if desc != "" {
			fmt.Printf("      %s\n", desc)
		}
	}

	return nil
}
