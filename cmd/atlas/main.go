package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/Vasily-Borzykh/atlas/internal/scanner"
	"github.com/Vasily-Borzykh/atlas/internal/storage"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	command := os.Args[1]

	switch command {
	case "index":
		handleIndex(os.Args)
	case "search":
		handleSearch(os.Args)
	default:
		fmt.Println("Unknown command:", command)
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  atlas index <project-path>")
	fmt.Println("  atlas search <query>")
}

func openStorage() (*sql.DB, error) {
	fmt.Println("Opening db...")

	db, err := storage.Open("atlas.db")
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

func handleIndex(args []string) {
	if len(args) != 3 {
		fmt.Println("Error: index command requires project path")
		printUsage()
		return
	}

	projectPath := args[2]

	fmt.Println("Indexing project:", projectPath)

	db, err := openStorage()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer db.Close()

	fmt.Println("Scanning files...")

	files, err := scanner.Scan(projectPath)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	err = storage.ClearFiles(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Files found:", len(files))

	err = storage.SaveFiles(db, files)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Files saved:", len(files))

	totalFiles, err := storage.CountFiles(db)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Files in database:", totalFiles)
}

func handleSearch(args []string) {
	if len(args) != 3 {
		fmt.Println("Error: search command requires query")
		printUsage()
		return
	}

	db, err := openStorage()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer db.Close()

	query := args[2]
	fmt.Println("Searching files:", query)

	foundFiles, err := storage.SearchFiles(db, query)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Found files:", len(foundFiles))
	for _, file := range foundFiles {
		fmt.Println("-", file.Path)
	}
}
