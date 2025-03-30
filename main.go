package main

import (
	"lem-in/colony"
	"lem-in/moves"
	"lem-in/paths"
	"log"
	"os"
)

func main() {
	args := os.Args
	if len(args) != 2 {
		log.Fatal("invalid arguments")
	}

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
	bestGroup := paths.FindOptimalGroup(allPathGroups)

	movesPerAnt := moves.GenerateAntMoves(fileData.Ants, bestGroup)
	sortedAntMoves := moves.SortAntMoves(movesPerAnt)
	
}