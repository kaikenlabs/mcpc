package template

import (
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
