package common

import (
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestToolJSONResult(t *testing.T) {
	tests := []struct {
		name           string
		data           any
		wantText       string
		wantStructured bool
	}{
		{"object", map[string]string{"a": "b"}, `{"a":"b"}`, true},
		{"struct", struct {
			ID string `json:"id"`
		}{"x"}, `{"id":"x"}`, true},
		{"array", []string{"a", "b"}, `["a","b"]`, false},
		{"empty array", []string{}, `[]`, false},
		{"nil slice", []string(nil), `null`, false},
		{"string", "hello", `"hello"`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ToolJSONResult(tt.data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.IsError {
				t.Fatalf("unexpected tool error: %+v", result)
			}
			if len(result.Content) != 1 {
				t.Fatalf("expected 1 content, got %d", len(result.Content))
			}
			text, ok := result.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatalf("expected text content, got %T", result.Content[0])
			}
			if text.Text != tt.wantText {
				t.Errorf("text = %s, want %s", text.Text, tt.wantText)
			}
			if tt.wantStructured {
				raw, ok := result.StructuredContent.(json.RawMessage)
				if !ok || string(raw) != tt.wantText {
					t.Errorf("structured content = %v, want %s", result.StructuredContent, tt.wantText)
				}
			} else if result.StructuredContent != nil {
				t.Errorf("structured content = %v, want none", result.StructuredContent)
			}
		})
	}
}

func TestToolJSONResultMarshalError(t *testing.T) {
	result, err := ToolJSONResult(make(chan int))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Errorf("expected a tool error result")
	}
}
