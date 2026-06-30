package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Vasily-Borzykh/atlas/internal/app"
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
	case "stats":
		handleStats(os.Args)
	default:
		fmt.Println("Unknown command:", command)
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  atlas index <project-path>")
	fmt.Println("  atlas search <query>")
	fmt.Println("  atlas stats")
}

func handleIndex(args []string) {
	if len(args) != 3 {
		fmt.Println("Error: index command requires project path")
		printUsage()
		return
	}

	projectPath := args[2]
	fmt.Println("Indexing project:", projectPath)

	result, err := app.IndexProject("atlas.db", projectPath)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Files found:", result.FilesFound)
	fmt.Println("Files saved:", result.FilesSaved)
	fmt.Println("Files in database:", result.FilesInDatabase)

}

func handleSearch(args []string) {
	if len(args) != 3 {
		fmt.Println("Error: search command requires query")
		printUsage()
		return
	}

	query := strings.TrimSpace(args[2])
	if query == "" {
		fmt.Println("Error: search query cannot be empty")
		return
	}
	fmt.Println("Searching files:", query)

	foundFiles, err := app.SearchFiles("atlas.db", query)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Found files:", len(foundFiles))
	if len(foundFiles) == 0 {
		fmt.Println("No files found")
		return
	}
	for _, file := range foundFiles {
		fmt.Printf("- %s | ext: %s | size: %v | modified: %s\n",
			file.Path,
			formatExtension(file.Extension),
			formatFileSize(file.Size),
			file.ModifiedAt.Format("2006-01-02 15:04:05"),
		)
	}
}

func handleStats(args []string) {
	if len(args) != 2 {
		fmt.Println("Error: stats command does not accept arguments")
		printUsage()
		return
	}

	stats, err := app.GetStats("atlas.db")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Files in database:", stats.FilesInDatabase)

	fmt.Println("Total size:", formatFileSize(stats.TotalSize))

	if len(stats.Extensions) == 0 {
		return
	}

	fmt.Println("Extensions:")
	for _, stat := range stats.Extensions {
		formatExt := formatExtension(stat.Extension)
		fmt.Printf("- %s: %d\n", formatExt, stat.Count)
	}
}

func formatFileSize(size int64) string {
	floatSize := float64(size)
	if size < 1024 {
		if size == 1 {
			return fmt.Sprintf("%d byte", size)
		}
		return fmt.Sprintf("%d bytes", size)
	} else if size < 1024*1024 {
		return fmt.Sprintf("%.1f KB", floatSize/1024)
	}
	return fmt.Sprintf("%.1f MB", floatSize/1024/1024)
}

func formatExtension(extension string) string {
	if extension == "" {
		return "[no extension]"
	}
	return extension
}
