package template

// Template represents a saved server template
type Template struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Servers     []string `json:"servers"` // List of server IDs
}

// NewTemplate creates a new template
func NewTemplate(name, description string, servers []string) *Template {
	return &Template{
		Name:        name,
		Description: description,
		Servers:     servers,
	}
}
