package colony

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// CreateColony initializes the Colony structure by parsing the input file.
func (fd *FileData) CreateColony(c *Colony) error {
	// Read the input file
	fileName := "examples/" + fd.FileName
	file, fileErr := os.ReadFile(fileName)
	if fileErr != nil {
		return fileErr
	}

	fd.InputStr = string(file)
	lines := strings.Split(fd.InputStr, "\n")

	// Parse the number of ants
	var antsErr error
	fd.Ants, antsErr = strconv.Atoi(lines[0])
	if antsErr != nil || fd.Ants < 1 {
		log.Fatal("ERROR: invalid data format, invalid ants input")
	}

	// Process each line of the input
	for i := 1; i < len(lines); i++ {
		switch {
		case lines[i] == "":
			// Skip empty lines
			continue
		case (lines[i][0] == '#' && len(lines[i]) == 1), (lines[i][0] == '#' && lines[i][1] != '#'):
			// Skip comments
			continue
		case lines[i] == "##start" && i < len(lines)-1:
			// Define the start room
			fd.Start = strings.Split(lines[i+1], " ")[0]
		case lines[i] == "##end" && i < len(lines)-1:
			// Define the end room
			fd.End = strings.Split(lines[i+1], " ")[0]
		case containsDigit(lines[i]) && !strings.Contains(lines[i], "-"):
			// Add a room
			roomErr := c.addRoom(lines[i])
			if roomErr != nil {
				return roomErr
			}
		case strings.Contains(lines[i], "-"):
			// Add a tunnel
			parts := strings.Split(lines[i], "-")
			tunnelErr := c.addTunnel(parts[0], parts[1])
			if tunnelErr != nil {
				return tunnelErr
			}
		default:
			// Handle invalid input
			return fmt.Errorf("invalid input line: %s", lines[i])
		}
	}

	// Initialize start and end rooms
	err := initializeStartEndRooms(fd, c)
	if err != nil {
		return err
	}
	return nil
}
