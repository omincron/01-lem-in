package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

// CreateOutput copies data from an input file and appends sorted ant moves to an output file.
func CreateOutput(inputFileName string, sortedAntMoves [][]string) {
	// Open the input file.
	file := "examples/" + inputFileName
	inputFile, err := os.Open(file)
	if err != nil {
		log.Fatalf("Error opening input file %s: %v", inputFileName, err)
	}
	defer inputFile.Close()

	// Create the output file.
	outputFile, err := os.Create("output.txt")
	if err != nil {
		log.Fatal("Error creating output file:", err)
	}
	defer outputFile.Close()

	// Copy contents from the input file to the output file.
	_, err = io.Copy(outputFile, inputFile)
	if err != nil {
		log.Fatal("Error copying file contents:", err)
	}

	// Append a newline for separation.
	fmt.Fprintln(outputFile, "")

	// Append sorted ant moves to the output file.
	for _, step := range sortedAntMoves {
		line := strings.Join(step, " ")
		fmt.Fprintln(outputFile, line)
	}

	fmt.Printf("Output successfully created: output.txt (from %s)\n", inputFileName)
}
