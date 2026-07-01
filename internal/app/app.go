package app

import (
	"database/sql"
	"path/filepath"

	"github.com/Vasily-Borzykh/atlas/internal/domain"
	"github.com/Vasily-Borzykh/atlas/internal/scanner"
	"github.com/Vasily-Borzykh/atlas/internal/storage"
)

type IndexResult struct {
	FilesFound      int
	FilesSaved      int
	FilesInDatabase int
}

type StatsResult struct {
	FilesInDatabase int
	Extensions      []domain.ExtensionStat
	TotalSize       int64
}

func openStorage(dbPath string) (*sql.DB, error) {
	db, err := storage.Open(dbPath)
	if err != nil {
		return nil, err
	}

	err = storage.Init(db)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func IndexProject(dbPath string, projectPath string) (IndexResult, error) {
	db, err := openStorage(dbPath)
	if err != nil {
		return IndexResult{}, err
	}
	defer db.Close()

	dbFileName := filepath.Base(dbPath)

	files, err := scanner.ScanWithOptions(projectPath, scanner.ScanOptions{
		ExtraIgnoredFiles: []string{dbFileName}})
	if err != nil {
		return IndexResult{}, err
	}

	err = storage.ClearFiles(db)
	if err != nil {
		return IndexResult{}, err
	}

	err = storage.SaveFiles(db, files)
	if err != nil {
		return IndexResult{}, err
	}

	totalFiles, err := storage.CountFiles(db)
	if err != nil {
		return IndexResult{}, err
	}

	result := IndexResult{
		FilesFound:      len(files),
		FilesSaved:      len(files),
		FilesInDatabase: totalFiles,
	}

	return result, nil
}

func SearchFiles(dbPath string, query string) ([]domain.FileInfo, error) {
	db, err := openStorage(dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	return storage.SearchFiles(db, query)
}

func GetStats(dbPath string) (StatsResult, error) {
	db, err := openStorage(dbPath)
	if err != nil {
		return StatsResult{}, err
	}
	defer db.Close()

	totalFiles, err := storage.CountFiles(db)
	if err != nil {
		return StatsResult{}, err
	}

	extensions, err := storage.CountFilesByExtension(db)
	if err != nil {
		return StatsResult{}, err
	}

	totalSize, err := storage.CountTotalFileSize(db)
	if err != nil {
		return StatsResult{}, err
	}

	return StatsResult{
		FilesInDatabase: totalFiles,
		Extensions:      extensions,
		TotalSize:       totalSize,
	}, nil
}

func ListFiles(dbPath string) ([]domain.FileInfo, error) {
	db, err := openStorage(dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	return storage.ListFiles(db)
}
