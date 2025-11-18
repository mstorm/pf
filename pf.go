package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path"
	"sort"
	"strconv"
)

func main() {
	// Check command line arguments
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "usage: %s file line ...\n", path.Base(os.Args[0]))
		os.Exit(1)
	}

	// Open target file
	targetFilename := os.Args[1]
	targetFile, err := os.Open(targetFilename)
	if err != nil {
		log.Fatalf("failed to open file: %v", err)
	}
	defer targetFile.Close()

	// Parse and validate line numbers
	lineSet := make(map[int]bool)
	var lines []int
	for _, lineStr := range os.Args[2:] {
		line, err := strconv.Atoi(lineStr)
		if err != nil {
			log.Fatalf("invalid line number '%s': %v", lineStr, err)
		}

		// Validate line number
		if line < 1 {
			log.Fatalf("line number must be positive: %d", line)
		}

		// Skip duplicates
		if !lineSet[line] {
			lineSet[line] = true
			lines = append(lines, line)
		}
	}

	// Sort line numbers for efficient processing
	sort.Ints(lines)

	// Keep a copy of requested lines for warning messages
	requestedLines := append([]int(nil), lines...)

	// Track which lines we found
	foundLines := make(map[int]bool)
	currentLine := 0
	scanner := bufio.NewScanner(targetFile)

	// Read file and print requested lines
	for scanner.Scan() {
		if len(lines) < 1 {
			break
		}

		currentLine++

		if currentLine == lines[0] {
			fmt.Println(scanner.Text())
			foundLines[lines[0]] = true
			lines = lines[1:]
		}
	}

	// Check for scanner errors
	if err := scanner.Err(); err != nil {
		log.Fatalf("error reading file: %v", err)
	}

	// Report any lines that were not found
	for _, lineNum := range requestedLines {
		if !foundLines[lineNum] {
			fmt.Fprintf(os.Stderr, "warning: line %d not found in file\n", lineNum)
		}
	}
}
