package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"mcpc/internal/registry"
)

// CacheData represents the cached registry data
type CacheData struct {
	Timestamp time.Time         `json:"timestamp"`
	ETag      string            `json:"etag,omitempty"`
	Servers   []registry.Server `json:"servers"`
}

// Cache manages the registry cache
type Cache struct {
	filePath string
	ttl      time.Duration
}

// NewCache creates a new cache manager
func NewCache(ttl time.Duration) (*Cache, error) {
	cacheDir, err := GetCacheDir()
	if err != nil {
		return nil, err
	}

	return &Cache{
		filePath: filepath.Join(cacheDir, "registry.json"),
		ttl:      ttl,
	}, nil
}

// Get retrieves servers from cache if valid
func (c *Cache) Get() ([]registry.Server, bool, error) {
	data, err := os.ReadFile(c.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil // Cache doesn't exist
		}
		return nil, false, err
	}

	var cached CacheData
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, false, err
	}

	// Check if cache is still valid
	if time.Since(cached.Timestamp) > c.ttl {
		return nil, false, nil // Cache expired
	}

	return cached.Servers, true, nil
}

// Set saves servers to cache
func (c *Cache) Set(servers []registry.Server) error {
	cached := CacheData{
		Timestamp: time.Now(),
		Servers:   servers,
	}

	data, err := json.MarshalIndent(cached, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(c.filePath, data, 0o644)
}

// Clear removes the cache file
func (c *Cache) Clear() error {
	if err := os.Remove(c.filePath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Info returns cache information
type CacheInfo struct {
	Exists      bool      `json:"exists"`
	Path        string    `json:"path"`
	Size        int64     `json:"size,omitempty"`
	Modified    time.Time `json:"modified,omitempty"`
	Timestamp   time.Time `json:"timestamp,omitempty"`
	ServerCount int       `json:"server_count,omitempty"`
	Expired     bool      `json:"expired,omitempty"`
	TTL         string    `json:"ttl"`
}

// Info returns cache information
func (c *Cache) Info() (*CacheInfo, error) {
	info := &CacheInfo{
		Path: c.filePath,
		TTL:  c.ttl.String(),
	}

	stat, err := os.Stat(c.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			info.Exists = false
			return info, nil
		}
		return nil, err
	}

	info.Exists = true
	info.Size = stat.Size()
	info.Modified = stat.ModTime()

	// Read cache data for additional info
	data, err := os.ReadFile(c.filePath)
	if err != nil {
		return info, nil
	}

	var cached CacheData
	if err := json.Unmarshal(data, &cached); err != nil {
		return info, nil
	}

	info.Timestamp = cached.Timestamp
	info.ServerCount = len(cached.Servers)
	info.Expired = time.Since(cached.Timestamp) > c.ttl

	return info, nil
}

// Path returns the cache file path
func (c *Cache) Path() string {
	return c.filePath
}

// TTL returns the cache TTL
func (c *Cache) TTL() time.Duration {
	return c.ttl
}
