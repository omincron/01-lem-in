package main

import (
	"lem-in/colony"
	"log"
	"os"
)

func main() {
	args := os.Args
	if len(args) != 2 {
		log.Fatal("invalid arguments")
	}

	fileData := &colony.FileData{}
	colonyData := &colony.Colony{}

	fileData.FileName = args[1]
	err := fileData.CreateColony(colonyData)
	if err != nil {
		log.Fatal(err)
	}

	
}