package storage

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"github.com/Vasily-Borzykh/atlas/internal/scanner"
)

func SaveFiles(db *sql.DB, files []scanner.FileInfo) error {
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
	return err
}

func CountFiles(db *sql.DB) (int, error) {
	query := `SELECT COUNT(*) FROM files;`
	row := db.QueryRow(query)
	var count int
	err := row.Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func ClearFiles(db *sql.DB) error {
	query := `DELETE FROM files;`
	_, err := db.Exec(query)
	return err
}
