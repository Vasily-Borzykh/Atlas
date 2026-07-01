package storage

import (
	"database/sql"
	"fmt"
	"time"

	"strings"

	_ "modernc.org/sqlite"

	"github.com/Vasily-Borzykh/atlas/internal/domain"
)

func SaveFiles(db *sql.DB, files []domain.FileInfo) error {
	query := `INSERT INTO files (path, extension, size, modified_at)
	VALUES (?, ?, ?, ?);`
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	for _, file := range files {
		_, err := tx.Exec(
			query,
			file.Path,
			file.Extension,
			file.Size,
			file.ModifiedAt.Format(time.RFC3339),
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("insert file %q: %w", file.Path, err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func Open(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return db, nil
}

func Init(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		path TEXT NOT NULL,
		extension TEXT NOT NULL,
		size INTEGER NOT NULL,
		modified_at TEXT NOT NULL
	);
	`
	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("init database: %w", err)
	}

	return nil
}

func CountFiles(db *sql.DB) (int, error) {
	query := `SELECT COUNT(*) FROM files;`
	row := db.QueryRow(query)
	var count int
	err := row.Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count files: %w", err)
	}
	return count, nil
}

func ClearFiles(db *sql.DB) error {
	query := `DELETE FROM files;`
	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("clear files: %w", err)
	}

	return nil
}

func SearchFiles(db *sql.DB, query string) ([]domain.FileInfo, error) {
	sqlQuery := `
	SELECT path, extension, size, modified_at
	FROM files
	WHERE LOWER(path) LIKE ? OR LOWER(extension) LIKE ?
	ORDER BY path;
	`
	pattern := "%" + strings.ToLower(query) + "%"
	rows, err := db.Query(sqlQuery, pattern, pattern)
	if err != nil {
		return nil, fmt.Errorf("query files: %w", err)
	}
	defer rows.Close()

	files, err := scanFileRows(rows)
	if err != nil {
		return nil, err
	}

	return files, nil
}

func CountFilesByExtension(db *sql.DB) ([]domain.ExtensionStat, error) {
	query := `
	SELECT extension, COUNT(*) FROM files
	GROUP BY extension
	ORDER BY COUNT(*) DESC, extension ASC;
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("count files by extension: %w", err)
	}
	defer rows.Close()

	stats := make([]domain.ExtensionStat, 0)

	for rows.Next() {
		var stat domain.ExtensionStat

		err := rows.Scan(&stat.Extension, &stat.Count)
		if err != nil {
			return nil, fmt.Errorf("scan extension stat row: %w", err)
		}

		stats = append(stats, stat)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate extension stat rows: %w", err)
	}

	return stats, nil
}

func CountTotalFileSize(db *sql.DB) (int64, error) {
	query := `
	SELECT COALESCE(SUM(size), 0) FROM files;
	`

	row := db.QueryRow(query)

	var totalSize int64
	err := row.Scan(&totalSize)
	if err != nil {
		return 0, fmt.Errorf("count total file size: %w", err)
	}

	return totalSize, nil
}

func ListFiles(db *sql.DB) ([]domain.FileInfo, error) {
	sqlQuery := `
	SELECT path, extension, size, modified_at
	FROM files
	ORDER BY path;
	`
	rows, err := db.Query(sqlQuery)
	if err != nil {
		return nil, fmt.Errorf("list files: %w", err)
	}
	defer rows.Close()

	files, err := scanFileRows(rows)
	if err != nil {
		return nil, err
	}

	return files, nil
}

func scanFileRows(rows *sql.Rows) ([]domain.FileInfo, error) {
	files := make([]domain.FileInfo, 0)

	for rows.Next() {
		var file domain.FileInfo
		var modifiedAtRaw string

		err := rows.Scan(
			&file.Path,
			&file.Extension,
			&file.Size,
			&modifiedAtRaw,
		)
		if err != nil {
			return nil, fmt.Errorf("scan file row: %w", err)
		}

		file.ModifiedAt, err = time.Parse(time.RFC3339, modifiedAtRaw)
		if err != nil {
			return nil, fmt.Errorf("parse modified_at for file %q: %w", file.Path, err)
		}

		files = append(files, file)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate file rows: %w", err)
	}

	return files, nil
}
