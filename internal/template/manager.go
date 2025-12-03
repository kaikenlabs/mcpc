package template

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mcpc/internal/cache"
)

// Manager handles template CRUD operations
type Manager struct {
	templatesDir string
}

// NewManager creates a new template manager
func NewManager() (*Manager, error) {
	configDir, err := cache.GetConfigDir()
	if err != nil {
		return nil, err
	}

	templatesDir := filepath.Join(configDir, "templates")
	if err := os.MkdirAll(templatesDir, 0o755); err != nil {
		return nil, err
	}

	return &Manager{
		templatesDir: templatesDir,
	}, nil
}

// Save saves a template
func (m *Manager) Save(template *Template) error {
	if template.Name == "" {
		return fmt.Errorf("template name cannot be empty")
	}

	// Sanitize name for filename
	safeName := sanitizeName(template.Name)
	filePath := filepath.Join(m.templatesDir, safeName+".json")

	data, err := json.MarshalIndent(template, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0o644)
}

// Load loads a template by name
func (m *Manager) Load(name string) (*Template, error) {
	safeName := sanitizeName(name)
	filePath := filepath.Join(m.templatesDir, safeName+".json")

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("template %q not found", name)
		}
		return nil, err
	}

	var template Template
	if err := json.Unmarshal(data, &template); err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	return &template, nil
}

// List lists all templates
func (m *Manager) List() ([]*Template, error) {
	entries, err := os.ReadDir(m.templatesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Template{}, nil
		}
		return nil, err
	}

	var templates []*Template
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), ".json")
		template, err := m.Load(name)
		if err != nil {
			continue // Skip invalid templates
		}

		templates = append(templates, template)
	}

	return templates, nil
}

// Delete deletes a template
func (m *Manager) Delete(name string) error {
	safeName := sanitizeName(name)
	filePath := filepath.Join(m.templatesDir, safeName+".json")

	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("template %q not found", name)
		}
		return err
	}
	return nil
}

// Exists checks if a template exists
func (m *Manager) Exists(name string) bool {
	safeName := sanitizeName(name)
	filePath := filepath.Join(m.templatesDir, safeName+".json")
	_, err := os.Stat(filePath)
	return err == nil
}

// Path returns the templates directory path
func (m *Manager) Path() string {
	return m.templatesDir
}

// sanitizeName converts a template name to a safe filename
func sanitizeName(name string) string {
	// Replace unsafe characters with underscores
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
		" ", "-",
	)
	return strings.ToLower(replacer.Replace(name))
}
