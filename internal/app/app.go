package app

import (
	"github.com/Vasily-Borzykh/atlas/internal/scanner"
	"github.com/Vasily-Borzykh/atlas/internal/storage"
)

type IndexResult struct {
	FilesFound      int
	FilesSaved      int
	FilesInDatabase int
}

func IndexProject(dbPath string, projectPath string) (IndexResult, error) {
	db, err := storage.Open(dbPath)
	if err != nil {
		return IndexResult{}, err
	}
	defer db.Close()

	err = storage.Init(db)
	if err != nil {
		return IndexResult{}, err
	}

	files, err := scanner.Scan(projectPath)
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

func SearchFiles(dbPath string, query string) ([]scanner.FileInfo, error) {
	db, err := storage.Open(dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	err = storage.Init(db)
	if err != nil {
		return nil, err
	}

	return storage.SearchFiles(db, query)
}
