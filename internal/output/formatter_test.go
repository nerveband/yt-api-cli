package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestFormatJSON(t *testing.T) {
	data := map[string]interface{}{
		"name": "test",
		"age":  30,
		"tags": []string{"go", "cli"},
	}

	buf := &bytes.Buffer{}
	err := FormatJSON(data, buf)
	if err != nil {
		t.Fatalf("FormatJSON failed: %v", err)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	if decoded["name"] != "test" {
		t.Errorf("expected name=test, got %v", decoded["name"])
	}
}

func TestFormatYAML(t *testing.T) {
	data := map[string]interface{}{
		"name": "test",
		"age":  30,
	}

	buf := &bytes.Buffer{}
	err := FormatYAML(data, buf)
	if err != nil {
		t.Fatalf("FormatYAML failed: %v", err)
	}

	var decoded map[string]interface{}
	if err := yaml.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not valid YAML: %v", err)
	}

	if decoded["name"] != "test" {
		t.Errorf("expected name=test, got %v", decoded["name"])
	}
}

func TestFormatCSV(t *testing.T) {
	tests := []struct {
		name     string
		data     interface{}
		wantErr  bool
		contains []string
	}{
		{
			name: "map slice",
			data: []map[string]interface{}{
				{"id": "1", "name": "Alice", "age": 30},
				{"id": "2", "name": "Bob", "age": 25},
			},
			contains: []string{"id", "name", "age", "Alice", "Bob"},
		},
		{
			name: "single map",
			data: map[string]interface{}{
				"id":   "1",
				"name": "Alice",
			},
			contains: []string{"id", "name", "Alice"},
		},
		{
			name: "nested structure flattens to JSON string",
			data: []map[string]interface{}{
				{"id": "1", "tags": []string{"go", "cli"}},
			},
			contains: []string{"id", "tags"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			err := FormatCSV(tt.data, buf)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("FormatCSV failed: %v", err)
			}

			output := buf.String()
			for _, s := range tt.contains {
				if !strings.Contains(output, s) {
					t.Errorf("expected output to contain %q, got:\n%s", s, output)
				}
			}
		})
	}
}

func TestFormatTable(t *testing.T) {
	tests := []struct {
		name     string
		data     interface{}
		contains []string
	}{
		{
			name: "map slice",
			data: []map[string]interface{}{
				{"id": "1", "name": "Alice"},
				{"id": "2", "name": "Bob"},
			},
			contains: []string{"ID", "NAME", "Alice", "Bob", "1", "2"},
		},
		{
			name: "single map",
			data: map[string]interface{}{
				"id":   "1",
				"name": "Alice",
			},
			contains: []string{"KEY", "VALUE", "id", "name", "Alice"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			err := FormatTable(tt.data, buf)
			if err != nil {
				t.Fatalf("FormatTable failed: %v", err)
			}

			output := buf.String()
			for _, s := range tt.contains {
				if !strings.Contains(output, s) {
					t.Errorf("expected output to contain %q, got:\n%s", s, output)
				}
			}
		})
	}
}

func TestFormat(t *testing.T) {
	data := map[string]interface{}{"test": "value"}

	tests := []struct {
		format  string
		wantErr bool
	}{
		{"json", false},
		{"yaml", false},
		{"csv", false},
		{"table", false},
		{"invalid", true},
	}

	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			buf := &bytes.Buffer{}
			err := Format(data, tt.format, buf)

			if tt.wantErr && err == nil {
				t.Error("expected error for invalid format")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
