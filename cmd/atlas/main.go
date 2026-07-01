package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Vasily-Borzykh/atlas/internal/app"
	"github.com/Vasily-Borzykh/atlas/internal/domain"
)

type CLIConfig struct {
	DBPath string
}

const defaultDBPath = "atlas.db"

func main() {
	config, commandArgs, err := parseCLIConfig(os.Args)
	if err != nil {
		fmt.Println("Error:", err)
		printUsage()
		return
	}
	if len(commandArgs) < 2 {
		printUsage()
		return
	}
	command := commandArgs[1]

	switch command {
	case "index":
		handleIndex(commandArgs, config.DBPath)
	case "search":
		handleSearch(commandArgs, config.DBPath)
	case "stats":
		handleStats(commandArgs, config.DBPath)
	case "list":
		handleList(commandArgs, config.DBPath)
	default:
		fmt.Println("Unknown command:", command)
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  atlas [--db <path>] index <project-path>")
	fmt.Println("  atlas [--db <path>] search <query>")
	fmt.Println("  atlas [--db <path>] stats")
	fmt.Println("  atlas [--db <path>] list")
}

func handleIndex(args []string, dbPath string) {
	if len(args) != 3 {
		fmt.Println("Error: index command requires project path")
		printUsage()
		return
	}

	projectPath := args[2]
	fmt.Println("Indexing project:", projectPath)

	result, err := app.IndexProject(dbPath, projectPath)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Files found:", result.FilesFound)
	fmt.Println("Files saved:", result.FilesSaved)
	fmt.Println("Files in database:", result.FilesInDatabase)
}

func handleSearch(args []string, dbPath string) {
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

	foundFiles, err := app.SearchFiles(dbPath, query)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Found files:", len(foundFiles))
	if len(foundFiles) == 0 {
		fmt.Println("No files found")
		return
	}

	printFiles(foundFiles)
}

func handleStats(args []string, dbPath string) {
	if len(args) != 2 {
		fmt.Println("Error: stats command does not accept arguments")
		printUsage()
		return
	}

	stats, err := app.GetStats(dbPath)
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

func parseCLIConfig(args []string) (CLIConfig, []string, error) {
	var commandArgs []string
	config := CLIConfig{DBPath: defaultDBPath}
	for i := 0; i < len(args); i++ {
		if args[i] == "--db" {
			if i+1 >= len(args) {
				return config, nil, fmt.Errorf("--db requires value")
			}
			config.DBPath = args[i+1]
			i++
		} else if strings.HasPrefix(args[i], "--") {
			return config, nil, fmt.Errorf("unknown option %q", args[i])
		} else {
			commandArgs = append(commandArgs, args[i])
		}
	}
	return config, commandArgs, nil
}

func handleList(args []string, dbPath string) {
	if len(args) != 2 {
		fmt.Println("Error: list command does not accept arguments")
		printUsage()
		return
	}
	foundFiles, err := app.ListFiles(dbPath)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Found files:", len(foundFiles))
	if len(foundFiles) == 0 {
		fmt.Println("No files found")
		return
	}

	printFiles(foundFiles)
}

func printFiles(files []domain.FileInfo) {
	for _, file := range files {
		fmt.Printf("- %s | ext: %s | size: %s | modified: %s\n",
			file.Path,
			formatExtension(file.Extension),
			formatFileSize(file.Size),
			file.ModifiedAt.Format("2006-01-02 15:04:05"),
		)
	}
}
