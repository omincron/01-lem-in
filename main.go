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

// main orchestrates the colony simulation by reading input, finding paths, grouping them, generating ant moves, sorting, and printing the result.
func main() {
	args := os.Args
	if len(args) != 2 {
		log.Fatal("invalid arguments")
	}

	start := time.Now()

	fileData := &colony.FileData{}
	colony := &colony.Colony{}

	fileData.FileName = args[1]
	err := fileData.CreateColony(colony)
	if err != nil {
		log.Fatal(err)
	}

	var colonyPaths [][]string
	err = paths.FindAllPaths(&colonyPaths, colony)
	if err != nil {
		log.Fatal(err)
	}

	allPathGroups := paths.GroupPaths(colonyPaths)
	bestGroup := paths.FindTrulyOptimalGroup(allPathGroups, fileData.Ants)

	movesPerAnt := moves.GenerateAntMoves(fileData.Ants, bestGroup)
	sortedAntMoves := moves.SortAntMoves(movesPerAnt)

	PrintAntMovesResult(fileData.InputStr, sortedAntMoves)
	CreateOutput(fileData.FileName, sortedAntMoves)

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
