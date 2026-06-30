package storage

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/Vasily-Borzykh/atlas/internal/domain"
)

func TestSaveClearAndCountFiles(t *testing.T) {
	db := setupTestDB(t)

	files := []domain.FileInfo{
		{
			Path:       "main.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "README.md",
			Extension:  ".md",
			Size:       50,
			ModifiedAt: time.Now(),
		},
	}

	err := SaveFiles(db, files)
	if err != nil {
		t.Fatalf("save files: %v", err)
	}

	count, err := CountFiles(db)
	if err != nil {
		t.Fatalf("count files: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 files, got %d", count)
	}

	err = ClearFiles(db)
	if err != nil {
		t.Fatalf("clear files: %v", err)
	}

	count, err = CountFiles(db)
	if err != nil {
		t.Fatalf("count files: %v", err)
	}
	if count != 0 {
		t.Errorf("expected 0 files, got %d", count)
	}
}

func TestSearchFiles(t *testing.T) {
	db := setupTestDB(t)

	files := []domain.FileInfo{
		{
			Path:       "internal/scanner/scanner.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "cmd/atlas/main.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "internal/storage/storage.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
	}

	err := SaveFiles(db, files)
	if err != nil {
		t.Fatalf("save files: %v", err)
	}

	foundFiles, err := SearchFiles(db, "scanner")
	if err != nil {
		t.Fatalf("search files: %v", err)
	}

	if len(foundFiles) != 1 {
		t.Fatalf("expected 1 file, got %d", len(foundFiles))
	}

	if foundFiles[0].Path != "internal/scanner/scanner.go" {
		t.Errorf("expected path internal/scanner/scanner.go, got %v", foundFiles[0].Path)
	}
}

func TestSearchFilesReturnsEmptyForNoMatches(t *testing.T) {
	db := setupTestDB(t)

	files := []domain.FileInfo{
		{
			Path:       "internal/scanner/scanner.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "cmd/atlas/main.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "internal/storage/storage.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
	}

	err := SaveFiles(db, files)
	if err != nil {
		t.Fatalf("save files: %v", err)
	}

	foundFiles, err := SearchFiles(db, "qwerty")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(foundFiles) != 0 {
		t.Errorf("expected 0 files, got %d", len(foundFiles))
	}
}

func TestSearchFilesIsCaseInsensitive(t *testing.T) {
	db := setupTestDB(t)

	files := []domain.FileInfo{
		{
			Path:       "internal/scanner/scanner.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
	}

	err := SaveFiles(db, files)
	if err != nil {
		t.Fatalf("save files: %v", err)
	}

	foundFiles, err := SearchFiles(db, "SCANNER")
	if err != nil {
		t.Fatalf("search files: %v", err)
	}

	if len(foundFiles) != 1 {
		t.Fatalf("expected 1 file, got %d", len(foundFiles))
	}

	if foundFiles[0].Path != "internal/scanner/scanner.go" {
		t.Errorf("expected scanner file, got %q", foundFiles[0].Path)
	}
}

func TestSearchFilesByExtension(t *testing.T) {
	db := setupTestDB(t)

	files := []domain.FileInfo{
		{
			Path:       "internal/scanner/scanner.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "cmd/atlas/main.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "README.md",
			Extension:  ".md",
			Size:       100,
			ModifiedAt: time.Now(),
		},
	}

	err := SaveFiles(db, files)
	if err != nil {
		t.Fatalf("save files: %v", err)
	}

	foundFiles, err := SearchFiles(db, ".go")
	if err != nil {
		t.Fatalf("search files: %v", err)
	}

	if len(foundFiles) != 2 {
		t.Fatalf("expected 2 files, got %d", len(foundFiles))
	}

	for _, file := range foundFiles {
		if file.Extension != ".go" {
			t.Errorf("expected .go file, got extension %q for path %q", file.Extension, file.Path)
		}
	}
}

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	err = Init(db)
	if err != nil {
		db.Close()
		t.Fatalf("init db: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

func TestCountFilesByExtension(t *testing.T) {
	db := setupTestDB(t)

	files := []domain.FileInfo{
		{
			Path:       "internal/scanner/scanner.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "cmd/atlas/main.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "README.md",
			Extension:  ".md",
			Size:       100,
			ModifiedAt: time.Now(),
		},
	}

	err := SaveFiles(db, files)
	if err != nil {
		t.Fatalf("save files: %v", err)
	}

	stats, err := CountFilesByExtension(db)
	if err != nil {
		t.Fatalf("count files by extension: %v", err)
	}

	if len(stats) != 2 {
		t.Fatalf("expected 2 extensions, got %d", len(stats))
	}

	countsByExtension := make(map[string]int)

	for _, stat := range stats {
		countsByExtension[stat.Extension] = stat.Count
	}

	if countsByExtension[".go"] != 2 {
		t.Errorf("expected 2 .go files, got %d", countsByExtension[".go"])
	}

	if countsByExtension[".md"] != 1 {
		t.Errorf("expected 1 .md file, got %d", countsByExtension[".md"])
	}

	if stats[0].Extension != ".go" {
		t.Errorf("expected first extension .go, got %q", stats[0].Extension)
	}

	if stats[0].Count != 2 {
		t.Errorf("expected first extension count 2, got %d", stats[0].Count)
	}
}

func TestCountTotalFileSize(t *testing.T) {
	db := setupTestDB(t)

	files := []domain.FileInfo{
		{
			Path:       "internal/scanner/scanner.go",
			Extension:  ".go",
			Size:       100,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "cmd/atlas/main.go",
			Extension:  ".go",
			Size:       70,
			ModifiedAt: time.Now(),
		},
		{
			Path:       "README.md",
			Extension:  ".md",
			Size:       30,
			ModifiedAt: time.Now(),
		},
	}

	err := SaveFiles(db, files)
	if err != nil {
		t.Fatalf("save files: %v", err)
	}

	totalSize, err := CountTotalFileSize(db)
	if err != nil {
		t.Fatalf("count total file size: %v", err)
	}

	if totalSize != 200 {
		t.Errorf("expected total file size %d, got %d", 200, totalSize)
	}
}

func TestCountTotalFileSizeReturnsZeroForEmptyDatabase(t *testing.T) {
	db := setupTestDB(t)

	totalSize, err := CountTotalFileSize(db)
	if err != nil {
		t.Fatalf("count total file size: %v", err)
	}

	if totalSize != 0 {
		t.Errorf("expected total file size %d, got %d", 0, totalSize)
	}
}
