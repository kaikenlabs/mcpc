package custom

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Manager handles custom server storage and retrieval
type Manager struct {
	configDir string
	filePath  string
}

// NewManager creates a new custom server manager
func NewManager() (*Manager, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	mcpcDir := filepath.Join(configDir, "mcpc")
	if err := os.MkdirAll(mcpcDir, 0o755); err != nil {
		return nil, err
	}

	return &Manager{
		configDir: mcpcDir,
		filePath:  filepath.Join(mcpcDir, "custom_servers.json"),
	}, nil
}

// List returns all custom servers
func (m *Manager) List() ([]*Server, error) {
	data, err := os.ReadFile(m.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Server{}, nil
		}
		return nil, err
	}

	var servers []*Server
	if err := json.Unmarshal(data, &servers); err != nil {
		return nil, err
	}

	return servers, nil
}

// Save saves a custom server (adds or updates)
func (m *Manager) Save(server *Server) error {
	servers, err := m.List()
	if err != nil {
		return err
	}

	// Check if server with same name exists
	found := false
	for i, s := range servers {
		if s.Name == server.Name {
			servers[i] = server
			found = true
			break
		}
	}

	if !found {
		servers = append(servers, server)
	}

	return m.saveAll(servers)
}

// Delete removes a custom server by name
func (m *Manager) Delete(name string) error {
	servers, err := m.List()
	if err != nil {
		return err
	}

	var newServers []*Server
	for _, s := range servers {
		if s.Name != name {
			newServers = append(newServers, s)
		}
	}

	return m.saveAll(newServers)
}

// Get returns a custom server by name
func (m *Manager) Get(name string) (*Server, error) {
	servers, err := m.List()
	if err != nil {
		return nil, err
	}

	for _, s := range servers {
		if s.Name == name {
			return s, nil
		}
	}

	return nil, nil
}

// Exists checks if a custom server with the given name exists
func (m *Manager) Exists(name string) bool {
	server, _ := m.Get(name)
	return server != nil
}

// GetOriginal returns the original custom.Server by name (for editing)
func (m *Manager) GetOriginal(name string) *Server {
	server, _ := m.Get(name)
	return server
}

func (m *Manager) saveAll(servers []*Server) error {
	data, err := json.MarshalIndent(servers, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(m.filePath, data, 0o644)
}
