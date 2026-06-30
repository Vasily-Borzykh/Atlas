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
			expected: "1 byte",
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

func TestFormatExtension(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			input:    "",
			expected: "[no extension]",
		},
		{
			input:    ".go",
			expected: ".go",
		},
		{
			input:    ".md",
			expected: ".md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			actual := formatExtension(tt.input)
			if actual != tt.expected {
				t.Errorf("expected formatted extension for %q to be %q, got %q", tt.input, tt.expected, actual)
			}
		})
	}
}

func TestParseCLIConfigUsesDefaultDBPath(t *testing.T) {
	args := []string{"atlas", "stats"}
	config, commandArgs, err := parseCLIConfig(args)
	if err != nil {
		t.Fatalf("parse CLI config: %q", err)
	}

	if config.DBPath != defaultDBPath {
		t.Errorf("expected db %v, got %v", defaultDBPath, config.DBPath)
	}

	if len(commandArgs) != 2 {
		t.Fatalf("expected 2 command args, got: %d", len(commandArgs))
	}

	if commandArgs[0] != "atlas" {
		t.Errorf("expected first command arg %q, got %q", "atlas", commandArgs[0])
	}

	if commandArgs[1] != "stats" {
		t.Errorf("expected second command arg %q, got %q", "stats", commandArgs[1])
	}
}

func TestParseCLIConfigParsesDBPath(t *testing.T) {
	args := []string{"atlas", "--db", "test.db", "stats"}
	config, commandArgs, err := parseCLIConfig(args)
	if err != nil {
		t.Fatalf("parse CLI config: %v", err)
	}

	if config.DBPath != "test.db" {
		t.Errorf("expected db %v, got %v", "test.db", config.DBPath)
	}

	if len(commandArgs) != 2 {
		t.Fatalf("expected 2 command args, got: %d", len(commandArgs))
	}

	if commandArgs[0] != "atlas" {
		t.Errorf("expected first command arg %q, got %q", "atlas", commandArgs[0])
	}

	if commandArgs[1] != "stats" {
		t.Errorf("expected second command arg %q, got %q", "stats", commandArgs[1])
	}
}

func TestParseCLIConfigReturnsErrorWhenDBValueMissing(t *testing.T) {
	var args []string
	args = append(args, "atlas", "--db")
	_, _, err := parseCLIConfig(args)
	if err == nil {
		t.Fatalf("parse CLI config expected error, got nil")
	}
}

func TestParseCLIConfigReturnsErrorForUnknownOption(t *testing.T) {
	var args []string
	args = append(args, "atlas", "--unknown")
	_, _, err := parseCLIConfig(args)
	if err == nil {
		t.Fatalf("parse CLI config expected error, got nil")
	}
}
