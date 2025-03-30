package colony

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// CreateColony parses an input file and initializes the Colony structure.
// It extracts the number of ants, defines start and end rooms, and processes room and tunnel data.
func (fd *FileData) CreateColony(c *Colony) error {

	fileName := "examples/" + fd.FileName
	file, fileErr := os.ReadFile(fileName)
	if fileErr != nil {
		return fileErr
	}

	fd.InputStr = string(file)
	lines := strings.Split(fd.InputStr, "\n")

	var antsErr error
	fd.Ants, antsErr = strconv.Atoi(lines[0])
	if antsErr != nil || fd.Ants < 1 {
		log.Fatal("ERROR: invalid data format, invalid ants input")
	}

	for i := 1; i < len(lines); i++ {
		switch {
		case lines[i] == "":
			continue
		case (lines[i][0] == '#' && len(lines[i]) == 1), (lines[i][0] == '#' && lines[i][1] != '#'):
			continue

		case lines[i] == "##start" && i < len(lines)-1:
			fd.Start = strings.Split(lines[i+1], " ")[0]

		case lines[i] == "##end" && i < len(lines)-1:
			fd.End = strings.Split(lines[i+1], " ")[0]

		case containsDigit(lines[i]) && !strings.Contains(lines[i], "-"):
			roomErr := c.addRoom(lines[i])
			if roomErr != nil {
				return roomErr
			}
		case strings.Contains(lines[i], "-"):
			parts := strings.Split(lines[i], "-")
			tunnelErr := c.addTunnel(parts[0], parts[1])
			if tunnelErr != nil {
				return tunnelErr
			}
		default:
			return fmt.Errorf("invalid input line: %s", lines[i])
		}
	}

	err := initializeStartEndRooms(fd, c)
	if err != nil {
		return err
	}
	return nil
}