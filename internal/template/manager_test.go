package template

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSanitizeName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple name unchanged",
			input: "my-template",
			want:  "my-template",
		},
		{
			name:  "converts to lowercase",
			input: "MyTemplate",
			want:  "mytemplate",
		},
		{
			name:  "replaces forward slash with underscore",
			input: "path/to/template",
			want:  "path_to_template",
		},
		{
			name:  "replaces backslash with underscore",
			input: "path\\to\\template",
			want:  "path_to_template",
		},
		{
			name:  "replaces colon with underscore",
			input: "config:production",
			want:  "config_production",
		},
		{
			name:  "replaces asterisk with underscore",
			input: "template*name",
			want:  "template_name",
		},
		{
			name:  "replaces question mark with underscore",
			input: "template?name",
			want:  "template_name",
		},
		{
			name:  "replaces double quote with underscore",
			input: `template"name`,
			want:  "template_name",
		},
		{
			name:  "replaces less than with underscore",
			input: "template<name",
			want:  "template_name",
		},
		{
			name:  "replaces greater than with underscore",
			input: "template>name",
			want:  "template_name",
		},
		{
			name:  "replaces pipe with underscore",
			input: "template|name",
			want:  "template_name",
		},
		{
			name:  "replaces space with hyphen",
			input: "my template name",
			want:  "my-template-name",
		},
		{
			name:  "handles multiple special characters",
			input: "My Template: Config/Test",
			want:  "my-template_-config_test",
		},
		{
			name:  "handles Windows path style",
			input: "C:\\Users\\test",
			want:  "c__users_test",
		},
		{
			name:  "handles URL-like input",
			input: "https://example.com",
			want:  "https___example.com",
		},
		{
			name:  "empty string remains empty",
			input: "",
			want:  "",
		},
		{
			name:  "preserves dots",
			input: "template.v1",
			want:  "template.v1",
		},
		{
			name:  "preserves underscores",
			input: "my_template_name",
			want:  "my_template_name",
		},
		{
			name:  "preserves hyphens",
			input: "my-template-name",
			want:  "my-template-name",
		},
		{
			name:  "handles consecutive special chars",
			input: "a//b\\\\c",
			want:  "a__b__c",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeName(tt.input)
			if got != tt.want {
				t.Errorf("sanitizeName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// setupTestManager creates a manager with a temp directory
func setupTestManager(t *testing.T) (*Manager, func()) {
	t.Helper()
	tmpDir := t.TempDir()

	oldEnv := os.Getenv("XDG_CONFIG_HOME")
	_ = os.Setenv("XDG_CONFIG_HOME", tmpDir)

	mgr, err := NewManager()
	if err != nil {
		t.Fatalf("NewManager() error = %v", err)
	}

	cleanup := func() {
		_ = os.Setenv("XDG_CONFIG_HOME", oldEnv)
	}

	return mgr, cleanup
}

func TestNewManager(t *testing.T) {
	t.Run("creates manager and templates directory", func(t *testing.T) {
		tmpDir := t.TempDir()
		_ = os.Setenv("XDG_CONFIG_HOME", tmpDir)
		defer func() { _ = os.Setenv("XDG_CONFIG_HOME", "") }()

		mgr, err := NewManager()
		if err != nil {
			t.Fatalf("NewManager() error = %v", err)
		}

		templatesDir := filepath.Join(tmpDir, "mcpc", "templates")
		if _, err := os.Stat(templatesDir); os.IsNotExist(err) {
			t.Error("Expected templates directory to be created")
		}

		if mgr.Path() != templatesDir {
			t.Errorf("Path() = %q, want %q", mgr.Path(), templatesDir)
		}
	})
}

func TestManager_Save(t *testing.T) {
	t.Run("saves template to file", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		tmpl := NewTemplate("my-template", "A test template", []string{"server1", "server2"})
		err := mgr.Save(tmpl)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		// Verify file exists
		filePath := filepath.Join(mgr.Path(), "my-template.json")
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Error("Template file should exist after Save()")
		}
	})

	t.Run("returns error for empty name", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		tmpl := &Template{Name: "", Servers: []string{"server1"}}
		err := mgr.Save(tmpl)
		if err == nil {
			t.Error("Save() expected error for empty name")
		}
	})

	t.Run("sanitizes name for filename", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		tmpl := NewTemplate("My Template/Test", "Description", []string{"server1"})
		err := mgr.Save(tmpl)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		// Should be saved with sanitized name
		filePath := filepath.Join(mgr.Path(), "my-template_test.json")
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Error("Template should be saved with sanitized filename")
		}
	})

	t.Run("overwrites existing template", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		tmpl1 := NewTemplate("test", "First version", []string{"server1"})
		_ = mgr.Save(tmpl1)

		tmpl2 := NewTemplate("test", "Second version", []string{"server1", "server2"})
		err := mgr.Save(tmpl2)
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		loaded, _ := mgr.Load("test")
		if loaded.Description != "Second version" {
			t.Error("Template should be overwritten")
		}
		if len(loaded.Servers) != 2 {
			t.Error("Template servers should be updated")
		}
	})
}

func TestManager_Load(t *testing.T) {
	t.Run("loads existing template", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		// Create template
		original := NewTemplate("test-template", "Test description", []string{"server1", "server2"})
		_ = mgr.Save(original)

		// Load it back
		loaded, err := mgr.Load("test-template")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if loaded.Name != original.Name {
			t.Errorf("Name = %q, want %q", loaded.Name, original.Name)
		}
		if loaded.Description != original.Description {
			t.Errorf("Description = %q, want %q", loaded.Description, original.Description)
		}
		if len(loaded.Servers) != len(original.Servers) {
			t.Errorf("Servers length = %d, want %d", len(loaded.Servers), len(original.Servers))
		}
	})

	t.Run("returns error for non-existent template", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		_, err := mgr.Load("non-existent")
		if err == nil {
			t.Error("Load() expected error for non-existent template")
		}
	})

	t.Run("handles sanitized names", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		// Save with special characters
		original := NewTemplate("My Template", "Description", []string{"server1"})
		_ = mgr.Save(original)

		// Load with original name
		loaded, err := mgr.Load("My Template")
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if loaded.Name != "My Template" {
			t.Errorf("Name = %q, want %q", loaded.Name, "My Template")
		}
	})

	t.Run("returns error for corrupted template", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		// Write invalid JSON
		filePath := filepath.Join(mgr.Path(), "corrupted.json")
		_ = os.WriteFile(filePath, []byte(`{invalid`), 0o644)

		_, err := mgr.Load("corrupted")
		if err == nil {
			t.Error("Load() expected error for corrupted template")
		}
	})
}

func TestManager_List(t *testing.T) {
	t.Run("returns empty list when no templates", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		templates, err := mgr.List()
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}

		if len(templates) != 0 {
			t.Errorf("Expected 0 templates, got %d", len(templates))
		}
	})

	t.Run("returns all templates", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		_ = mgr.Save(NewTemplate("template1", "Desc 1", []string{"s1"}))
		_ = mgr.Save(NewTemplate("template2", "Desc 2", []string{"s2"}))
		_ = mgr.Save(NewTemplate("template3", "Desc 3", []string{"s3"}))

		templates, err := mgr.List()
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}

		if len(templates) != 3 {
			t.Errorf("Expected 3 templates, got %d", len(templates))
		}
	})

	t.Run("skips invalid template files", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		// Save valid template
		_ = mgr.Save(NewTemplate("valid", "Valid", []string{"s1"}))

		// Write invalid JSON
		invalidPath := filepath.Join(mgr.Path(), "invalid.json")
		_ = os.WriteFile(invalidPath, []byte(`{invalid`), 0o644)

		templates, err := mgr.List()
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}

		if len(templates) != 1 {
			t.Errorf("Expected 1 valid template, got %d", len(templates))
		}
	})

	t.Run("skips non-json files", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		_ = mgr.Save(NewTemplate("valid", "Valid", []string{"s1"}))

		// Create non-json file
		otherPath := filepath.Join(mgr.Path(), "readme.txt")
		_ = os.WriteFile(otherPath, []byte(`some text`), 0o644)

		templates, err := mgr.List()
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}

		if len(templates) != 1 {
			t.Errorf("Expected 1 template (ignoring .txt), got %d", len(templates))
		}
	})

	t.Run("skips directories", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		_ = mgr.Save(NewTemplate("valid", "Valid", []string{"s1"}))

		// Create subdirectory
		subdir := filepath.Join(mgr.Path(), "subdir")
		_ = os.MkdirAll(subdir, 0o755)

		templates, err := mgr.List()
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}

		if len(templates) != 1 {
			t.Errorf("Expected 1 template (ignoring directory), got %d", len(templates))
		}
	})
}

func TestManager_Delete(t *testing.T) {
	t.Run("deletes existing template", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		_ = mgr.Save(NewTemplate("to-delete", "Delete me", []string{"s1"}))

		err := mgr.Delete("to-delete")
		if err != nil {
			t.Fatalf("Delete() error = %v", err)
		}

		if mgr.Exists("to-delete") {
			t.Error("Template should not exist after Delete()")
		}
	})

	t.Run("returns error for non-existent template", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		err := mgr.Delete("non-existent")
		if err == nil {
			t.Error("Delete() expected error for non-existent template")
		}
	})

	t.Run("handles sanitized names", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		_ = mgr.Save(NewTemplate("My Template", "Desc", []string{"s1"}))

		err := mgr.Delete("My Template")
		if err != nil {
			t.Fatalf("Delete() error = %v", err)
		}

		if mgr.Exists("My Template") {
			t.Error("Template should be deleted")
		}
	})
}

func TestManager_Exists(t *testing.T) {
	t.Run("returns false for non-existent template", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		if mgr.Exists("non-existent") {
			t.Error("Exists() = true, want false")
		}
	})

	t.Run("returns true for existing template", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		_ = mgr.Save(NewTemplate("exists", "Desc", []string{"s1"}))

		if !mgr.Exists("exists") {
			t.Error("Exists() = false, want true")
		}
	})

	t.Run("handles sanitized names", func(t *testing.T) {
		mgr, cleanup := setupTestManager(t)
		defer cleanup()

		_ = mgr.Save(NewTemplate("My Template", "Desc", []string{"s1"}))

		if !mgr.Exists("My Template") {
			t.Error("Exists() should find template with special characters in name")
		}
	})
}

func TestManager_Path(t *testing.T) {
	mgr, cleanup := setupTestManager(t)
	defer cleanup()

	path := mgr.Path()
	if path == "" {
		t.Error("Path() returned empty string")
	}

	if filepath.Base(path) != "templates" {
		t.Errorf("Path() basename = %q, want templates", filepath.Base(path))
	}
}
