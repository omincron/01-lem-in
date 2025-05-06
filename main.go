package main

import (
	"fmt"
	"lem-in/colony"
	"lem-in/moves"
	"lem-in/paths"
	"log"
	"os"
	"strings"
	"time"
)

// main orchestrates the colony simulation by processing input, finding paths, grouping them,
// generating ant moves, sorting the moves, and printing the results.
func main() {
	args := os.Args
	if len(args) != 2 {
		log.Fatal("invalid arguments")
	}

	start := time.Now()

	// Initialize file data and colony structures.
	fileData := &colony.FileData{}
	colony := &colony.Colony{}

	// Parse the input file and create the colony.
	fileData.FileName = args[1]
	err := fileData.CreateColony(colony)
	if err != nil {
		log.Fatal(err)
	}

	// Find all paths from start to end.
	var colonyPaths [][]string
	err = paths.FindAllPaths(&colonyPaths, colony)
	if err != nil {
		log.Fatal(err)
	}

	// Group paths and find the optimal group.
	allPathGroups := paths.GroupPaths(colonyPaths)
	bestGroup := paths.FindTrulyOptimalGroup(allPathGroups, fileData.Ants)

	// Generate and sort ant moves.
	movesPerAnt := moves.GenerateAntMoves(fileData.Ants, bestGroup)
	sortedAntMoves := moves.SortAntMoves(movesPerAnt)

	// Print and save the results.
	PrintAntMovesResult(fileData.InputStr, sortedAntMoves)
	CreateOutput(fileData.FileName, sortedAntMoves)

	// Display the elapsed time for the simulation.
	elapsed := time.Since(start)
	fmt.Printf("Simulation completed in %s\n", elapsed)
}

// PrintAntMovesResult prints the formatted result of ant moves along with the total number of turns.
func PrintAntMovesResult(header string, antMoves [][]string) {
	fmt.Println(header + "\n")

	for moveIndex, moves := range antMoves {
		fmt.Println(strings.Join(moves, " "))
		if moveIndex == len(antMoves)-1 {
			fmt.Printf("\nTotal turns: %d\n", len(antMoves))
		}
	}
}
