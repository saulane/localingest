package main

import (
	"bytes"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.design/x/clipboard"
)

func main() {
	// Define flags
	var excludePatterns stringSliceFlag
	flag.Var(&excludePatterns, "exclude", "Files or folders to exclude (can be specified multiple times)")

	// Parse flags
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("Usage: localingest [--exclude pattern1,pattern2,...] <path>")
		fmt.Println("       Patterns can match both file and folder names")
		os.Exit(0)
	}

	root := args[0]

	err := clipboard.Init()
	if err != nil {
		panic(err)
	}

	var buf bytes.Buffer

	var validExtensions = map[string]bool{
		".txt":   true,
		".md":    true,
		".json":  true,
		".yaml":  true,
		".yml":   true,
		".xml":   true,
		".csv":   true,
		".html":  true,
		".css":   true,
		".js":    true,
		".go":    true,
		".py":    true,
		".java":  true,
		".c":     true,
		".cpp":   true,
		".h":     true,
		".hpp":   true,
		".php":   true,
		".rb":    true,
		".swift": true,
		".ts":    true,
		".tsx":   true,
		".sql":   true,
		".sh":    true,
	}

	// Convert exclude patterns to a map for faster lookups
	excludeMap := make(map[string]bool)
	for _, pattern := range excludePatterns {
		excludeMap[pattern] = true
	}
	// Always exclude node_modules by default
	excludeMap["node_modules"] = true

	// Walk through the directory
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Get the base name of the current file/directory
		baseName := filepath.Base(path)

		// Skip hidden files/directories
		if baseName[0] == '.' && path != root {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Check if the current file/directory name matches any exclude pattern
		if excludeMap[baseName] {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// If this is a directory, continue to its contents
		if d.IsDir() {
			return nil
		}

		// Filter by extension
		if !validExtensions[filepath.Ext(path)] {
			return nil
		}

		// Read file content
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		// Write file header and content
		buf.WriteString(fmt.Sprintf("=== %s ===\n", path))
		buf.Write(data)
		buf.WriteString("\n\n")
		return nil
	})

	if err != nil {
		fmt.Printf("Error traversing folder: %v\n", err)
		os.Exit(1)
	}

	finalContent := buf.String()

	// Copy the content to clipboard (using FmtText)
	clipboard.Write(clipboard.FmtText, []byte(finalContent))
	fmt.Println("Folder content copied to clipboard!")
}

// stringSliceFlag implements flag.Value interface for string slice flags
type stringSliceFlag []string

func (s *stringSliceFlag) String() string {
	return strings.Join(*s, ",")
}

func (s *stringSliceFlag) Set(value string) error {
	for _, item := range strings.Split(value, ",") {
		*s = append(*s, strings.TrimSpace(item))
	}
	return nil
}
