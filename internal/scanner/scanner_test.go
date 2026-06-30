package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSkipDir(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     ".git directory",
			input:    ".git",
			expected: true,
		},
		{
			name:     "node_modules directory",
			input:    "node_modules",
			expected: true,
		},
		{
			name:     ".venv directory",
			input:    ".venv",
			expected: true,
		},
		{
			name:     "src directory",
			input:    "src",
			expected: false,
		},
		{
			name:     "internal directory",
			input:    "internal",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := skipDir(tt.input)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestScanSkipsIgnoredDirectories(t *testing.T) {
	root := t.TempDir()
	mainFile := filepath.Join(root, "main.go")
	err := os.WriteFile(mainFile, []byte("content"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	nodeModulesDir := filepath.Join(root, "node_modules")
	err = os.MkdirAll(nodeModulesDir, 0755)
	if err != nil {
		t.Fatal(err)
	}

	ignoreFile := filepath.Join(nodeModulesDir, "lib.js")
	err = os.WriteFile(ignoreFile, []byte("content"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	files, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file, got %d", len(files))
	}

	file := files[0]
	if file.Path != filepath.Base(mainFile) {
		t.Errorf("expected path %q, got %q", mainFile, file.Path)
	}
	if file.Extension != ".go" {
		t.Errorf("expected file extension .go, got %v", file.Extension)
	}
	if file.Size <= 0 {
		t.Errorf("expected file size > 0, got %d", file.Size)
	}
	if file.ModifiedAt.IsZero() {
		t.Errorf("expected ModifiedAt to be set")
	}
}

func TestScanReturnsErrorForMissingPath(t *testing.T) {
	root := t.TempDir()
	missingPath := filepath.Join(root, "missing")

	_, err := Scan(missingPath)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestScanReturnsErrorForFilePath(t *testing.T) {
	root := t.TempDir()
	filePath := filepath.Join(root, "go.mod")

	err := os.WriteFile(filePath, []byte("module test"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	_, err = Scan(filePath)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestScanSkipsIgnoredFiles(t *testing.T) {
	root := t.TempDir()
	mainFile := filepath.Join(root, "main.go")
	err := os.WriteFile(mainFile, []byte("content"), 0644)
	if err != nil {
		t.Fatal("write main file:", err)
	}

	ignoreFile := filepath.Join(root, "atlas.db")
	err = os.WriteFile(ignoreFile, []byte("content"), 0644)
	if err != nil {
		t.Fatal("write ignored file:", err)
	}

	files, err := Scan(root)
	if err != nil {
		t.Fatal("scan project:", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}

	file := files[0]

	if file.Path != filepath.Base(mainFile) {
		t.Errorf("expected path %q, got %q", mainFile, file.Path)
	}
}

func TestScanDetectExtension(t *testing.T) {
	root := t.TempDir()

	dotFile := filepath.Join(root, ".gitignore")
	err := os.WriteFile(dotFile, []byte("content"), 0644)
	if err != nil {
		t.Fatal("write dotFile file:", err)
	}

	files, err := Scan(root)
	if err != nil {
		t.Fatal("scan project:", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}

	file := files[0]

	if file.Extension != "" {
		t.Errorf("expected path %v, got %q", "", file.Extension)
	}
}

func TestDetectExtension(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{
			input:    ".git",
			expected: "",
		},
		{
			input:    "main.go",
			expected: ".go",
		},
		{
			input:    "README.md",
			expected: ".md",
		},
		{
			input:    ".gitattributes",
			expected: "",
		},
		{
			input:    "Dockerfile",
			expected: "",
		},
		{
			input:    "go.mod",
			expected: ".mod",
		},
		{
			input:    ".config.json",
			expected: ".json",
		},
		{
			input:    "archive.tar.gz",
			expected: ".gz",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			outputExt := detectExtension(tt.input)
			if outputExt != tt.expected {
				t.Errorf("expected for file %q extension %q, got %q", tt.input, tt.expected, outputExt)
			}
		})
	}
}

func TestScanReturnsRelativePaths(t *testing.T) {
	root := t.TempDir()
	expectedPath := filepath.Join("internal", "scanner", "scanner.go")

	scannerDir := filepath.Join(root, "internal", "scanner")
	err := os.MkdirAll(scannerDir, 0755)
	if err != nil {
		t.Fatal("create scanner dir:", err)
	}

	scannerFile := filepath.Join(scannerDir, "scanner.go")
	err = os.WriteFile(scannerFile, []byte("content"), 0644)
	if err != nil {
		t.Fatal("write scanner file:", err)
	}

	files, err := Scan(root)
	if err != nil {
		t.Fatalf("scan files: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}

	file := files[0]

	if file.Path != expectedPath {
		t.Errorf("expected file path %q, got %q", expectedPath, file.Path)
	}

	if filepath.IsAbs(file.Path) {
		t.Errorf("expected relative path %q, got absolute path %q", expectedPath, file.Path)
	}
}

func TestScanWithOptionsSkipsExtraIgnoredFiles(t *testing.T) {
	root := t.TempDir()

	mainFile := filepath.Join(root, "main.go")
	err := os.WriteFile(mainFile, []byte("content"), 0644)
	if err != nil {
		t.Fatal("write scanner file:", err)
	}

	dbFile := filepath.Join(root, "custom.db")
	err = os.WriteFile(dbFile, []byte("content"), 0644)
	if err != nil {
		t.Fatal("write db file:", err)
	}

	files, err := ScanWithOptions(root, ScanOptions{ExtraIgnoredFiles: []string{"custom.db"}})
	if err != nil {
		t.Fatal("scan files:", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}

	expectedPath := filepath.Base(mainFile)
	if files[0].Path != expectedPath {
		t.Fatalf("expected path %q, got %q", expectedPath, files[0].Path)
	}
}
