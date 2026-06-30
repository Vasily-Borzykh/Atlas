package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIndexProject(t *testing.T) {
	root := t.TempDir()
	mainFile := filepath.Join(root, "main.go")
	err := os.WriteFile(mainFile, []byte("package main"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(t.TempDir(), "test.db")

	result, err := IndexProject(dbPath, root)
	if err != nil {
		t.Fatal(err)
	}

	if result.FilesFound != 1 {
		t.Errorf("expected 1 found file, got %d", result.FilesFound)
	}

	if result.FilesSaved != 1 {
		t.Errorf("expected 1 saved file, got %d", result.FilesSaved)
	}

	if result.FilesInDatabase != 1 {
		t.Errorf("expected 1 file in database, got %d", result.FilesInDatabase)
	}
}

func TestSearchFiles(t *testing.T) {
	root := t.TempDir()
	mainFile := filepath.Join(root, "main.go")
	err := os.WriteFile(mainFile, []byte("package main"), 0644)
	if err != nil {
		t.Fatalf("write main file: %v", err)
	}
	readMe := filepath.Join(root, "README.md")
	err = os.WriteFile(readMe, []byte("content"), 0644)
	if err != nil {
		t.Fatalf("write readme file: %v", err)
	}

	dbPath := filepath.Join(t.TempDir(), "test.db")

	_, err = IndexProject(dbPath, root)
	if err != nil {
		t.Fatalf("index project: %v", err)
	}

	foundFiles, err := SearchFiles(dbPath, ".go")
	if err != nil {
		t.Fatalf("search files: %v", err)
	}

	if len(foundFiles) != 1 {
		t.Fatalf("expected 1 file, got %d", len(foundFiles))
	}

	if foundFiles[0].Path != filepath.Base(mainFile) {
		t.Errorf("expected path %q, got %q", mainFile, foundFiles[0].Path)
	}

	if foundFiles[0].Extension != ".go" {
		t.Errorf("expected file extension .go, got %q", foundFiles[0].Extension)
	}

	if foundFiles[0].Size == 0 {
		t.Errorf("expected file size greater than 0")
	}

	if foundFiles[0].ModifiedAt.IsZero() {
		t.Errorf("expected modified_at to be set")
	}
}

func TestGetStats(t *testing.T) {
	root := t.TempDir()

	mainFile := filepath.Join(root, "main.go")
	err := os.WriteFile(mainFile, []byte("package main"), 0644)
	if err != nil {
		t.Fatalf("write main file: %v", err)
	}

	readMe := filepath.Join(root, "README.md")
	err = os.WriteFile(readMe, []byte("content"), 0644)
	if err != nil {
		t.Fatalf("write readme file: %v", err)
	}

	dbPath := filepath.Join(t.TempDir(), "test.db")

	_, err = IndexProject(dbPath, root)
	if err != nil {
		t.Fatalf("index project: %v", err)
	}

	stats, err := GetStats(dbPath)
	if err != nil {
		t.Fatalf("get stats: %v", err)
	}

	if stats.FilesInDatabase != 2 {
		t.Errorf("expected 2 files, got %d", stats.FilesInDatabase)
	}

	if stats.TotalSize <= 0 {
		t.Errorf("expected total file size > 0, got %d", stats.TotalSize)
	}

	if len(stats.Extensions) != 2 {
		t.Fatalf("expected 2 extension stats, got %d", len(stats.Extensions))
	}

	countsByExtension := make(map[string]int)
	for _, stat := range stats.Extensions {
		countsByExtension[stat.Extension] = stat.Count
	}

	if countsByExtension[".go"] != 1 {
		t.Errorf("expected 1 .go file, got %d", countsByExtension[".go"])
	}

	if countsByExtension[".md"] != 1 {
		t.Errorf("expected 1 .md file, got %d", countsByExtension[".md"])
	}
}
