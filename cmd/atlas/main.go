package main

import (
	"fmt"
	"os"

	"github.com/Vasily-Borzykh/atlas/internal/scanner"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	command := os.Args[1]

	switch command {
	case "index":
		if len(os.Args) != 3 {
			fmt.Println("Error: index command requires project path")
			printUsage()
			return
		}

		projectPath := os.Args[2]

		files, err := scanner.Scan(projectPath)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Indexing project:", projectPath)
		fmt.Println("Files found:", len(files))

	default:
		fmt.Println("Unknown command:", command)
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  atlas index <project-path>")
}
