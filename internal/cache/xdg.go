package cache

import (
	"os"
	"path/filepath"
)

// GetCacheDir returns the XDG cache directory for mcpc
func GetCacheDir() (string, error) {
	cacheDir := os.Getenv("XDG_CACHE_HOME")
	if cacheDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		cacheDir = filepath.Join(home, ".cache")
	}

	mcpCache := filepath.Join(cacheDir, "mcpc")
	if err := os.MkdirAll(mcpCache, 0o755); err != nil {
		return "", err
	}

	return mcpCache, nil
}

// GetConfigDir returns the XDG config directory for mcpc
func GetConfigDir() (string, error) {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(home, ".config")
	}

	mcpConfig := filepath.Join(configDir, "mcpc")
	if err := os.MkdirAll(mcpConfig, 0o755); err != nil {
		return "", err
	}

	return mcpConfig, nil
}

// GetDataDir returns the XDG data directory for mcpc
func GetDataDir() (string, error) {
	dataDir := os.Getenv("XDG_DATA_HOME")
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dataDir = filepath.Join(home, ".local", "share")
	}

	mcpData := filepath.Join(dataDir, "mcpc")
	if err := os.MkdirAll(mcpData, 0o755); err != nil {
		return "", err
	}

	return mcpData, nil
}
