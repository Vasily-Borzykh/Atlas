package storage

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Vasily-Borzykh/atlas/internal/scanner"
)

func TestSaveClearAndCountFiles(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	err = Init(db)
	if err != nil {
		t.Fatal(err)
	}

	files := []scanner.FileInfo{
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

	err = SaveFiles(db, files)
	if err != nil {
		t.Fatal(err)
	}

	count, err := CountFiles(db)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("expected 2 files, got %d", count)
	}

	err = ClearFiles(db)
	if err != nil {
		t.Fatal(err)
	}

	count, err = CountFiles(db)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("expected 0 files, got %d", count)
	}
}

func TestSearchFiles(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	err = Init(db)
	if err != nil {
		t.Fatal(err)
	}

	files := []scanner.FileInfo{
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

	err = SaveFiles(db, files)
	if err != nil {
		t.Fatal(err)
	}

	foundFiles, err := SearchFiles(db, "scanner")
	if err != nil {
		t.Fatal(err)
	}

	if len(foundFiles) != 1 {
		t.Fatalf("expected 1 file, got %d", len(foundFiles))
	}

	if foundFiles[0].Path != "internal/scanner/scanner.go" {
		t.Errorf("expected path internal/scanner/scanner.go, got %v", foundFiles[0].Path)
	}
}
