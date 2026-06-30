package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Vasily-Borzykh/atlas/internal/domain"
)

var ignoreDirs = []string{
	".git",
	"node_modules",
	".venv",
	"venv",
	"build",
	"dist",
}

var ignoreFiles = []string{
	"atlas.db",
}

func Scan(rootPath string) ([]domain.FileInfo, error) {
	info, err := os.Stat(rootPath)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("not a directory: %s", rootPath)
	}
	files := make([]domain.FileInfo, 0)
	err = filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if skipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		if skipFile(d.Name()) {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return fmt.Errorf("make relative path for %q: %w", path, err)
		}

		relativePath, err := filepath.Rel(rootPath, path)
		if err != nil {
			return err
		}

		file := domain.FileInfo{
			Path:       relativePath,
			Extension:  detectExtension(d.Name()),
			Size:       info.Size(),
			ModifiedAt: info.ModTime(),
		}
		files = append(files, file)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

func skipDir(name string) bool {
	for _, item := range ignoreDirs {
		if name == item {
			return true
		}
	}
	return false
}

func skipFile(name string) bool {
	for _, item := range ignoreFiles {
		if name == item {
			return true
		}
	}
	return false
}

func detectExtension(fileName string) string {
	if strings.HasPrefix(fileName, ".") && strings.Count(fileName, ".") == 1 {
		return ""
	}
	return filepath.Ext(fileName)
}
