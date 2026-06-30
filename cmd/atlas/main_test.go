package main

import "testing"

func TestFormatFileSize(t *testing.T) {
	tests := []struct {
		input    int64
		expected string
	}{
		{
			input:    512,
			expected: "512 bytes",
		},
		{
			input:    1024,
			expected: "1.0 KB",
		},
		{
			input:    25628,
			expected: "25.0 KB",
		},
		{
			input:    1536000,
			expected: "1.5 MB",
		},
		{
			input:    1,
			expected: "1 bytes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			actual := formatFileSize(tt.input)
			if actual != tt.expected {
				t.Errorf("expected formatted size for %d to be %q, got %q", tt.input, tt.expected, actual)
			}
		})
	}
}
