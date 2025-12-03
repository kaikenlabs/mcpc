package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/urfave/cli/v3"

	"mcpc/internal/cache"
	"mcpc/internal/registry"
)

// CacheCommand returns the cache command with subcommands
func CacheCommand() *cli.Command {
	return &cli.Command{
		Name:  "cache",
		Usage: "Manage the server registry cache",
		Description: `Commands for managing the local cache of MCP servers.
The cache stores server data from the registry to improve performance.`,
		Commands: []*cli.Command{
			{
				Name:   "clear",
				Usage:  "Clear the cache",
				Action: runCacheClear,
			},
			{
				Name:  "refresh",
				Usage: "Refresh the cache from the registry",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "json",
						Usage: "Output result as JSON",
					},
				},
				Action: runCacheRefresh,
			},
			{
				Name:  "info",
				Usage: "Show cache information",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:  "json",
						Usage: "Output result as JSON",
					},
				},
				Action: runCacheInfo,
			},
		},
	}
}

func runCacheClear(ctx context.Context, cmd *cli.Command) error {
	c, err := cache.NewCache(1 * time.Hour)
	if err != nil {
		return fmt.Errorf("failed to initialize cache: %w", err)
	}

	if err := c.Clear(); err != nil {
		return fmt.Errorf("failed to clear cache: %w", err)
	}

	fmt.Println("Cache cleared")
	return nil
}

func runCacheRefresh(ctx context.Context, cmd *cli.Command) error {
	jsonOutput := cmd.Bool("json")

	// Clear existing cache
	c, err := cache.NewCache(1 * time.Hour)
	if err != nil {
		return fmt.Errorf("failed to initialize cache: %w", err)
	}

	_ = c.Clear()

	// Fetch from registry
	client := registry.NewClient()
	fetchCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	servers, err := client.FetchAll(fetchCtx)
	if err != nil {
		return fmt.Errorf("failed to fetch servers: %w", err)
	}

	// Save to cache
	if err := c.Set(servers); err != nil {
		return fmt.Errorf("failed to save cache: %w", err)
	}

	if jsonOutput {
		return outputJSON(map[string]interface{}{
			"success":      true,
			"server_count": len(servers),
			"refreshed_at": time.Now().Format(time.RFC3339),
		})
	}

	fmt.Printf("Cache refreshed: %d servers\n", len(servers))
	return nil
}

func runCacheInfo(ctx context.Context, cmd *cli.Command) error {
	jsonOutput := cmd.Bool("json")

	c, err := cache.NewCache(1 * time.Hour)
	if err != nil {
		return fmt.Errorf("failed to initialize cache: %w", err)
	}

	info, err := c.Info()
	if err != nil {
		if jsonOutput {
			return outputJSON(map[string]interface{}{
				"exists": false,
				"error":  err.Error(),
			})
		}
		return fmt.Errorf("failed to get cache info: %w", err)
	}

	if jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(info)
	}

	if !info.Exists {
		fmt.Println("Cache: not found")
		return nil
	}

	fmt.Println("Cache Information:")
	fmt.Printf("  Path: %s\n", info.Path)
	fmt.Printf("  Size: %s\n", formatBytes(info.Size))
	fmt.Printf("  Servers: %d\n", info.ServerCount)
	fmt.Printf("  Modified: %s\n", info.Modified.Format(time.RFC1123))

	age := time.Since(info.Modified)
	if age > time.Hour {
		fmt.Printf("  Age: %s (stale)\n", formatDuration(age))
	} else {
		fmt.Printf("  Age: %s\n", formatDuration(age))
	}

	return nil
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d seconds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%d minutes", int(d.Minutes()))
	}
	return fmt.Sprintf("%.1f hours", d.Hours())
}
