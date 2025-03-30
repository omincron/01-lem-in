package paths

import (
	"lem-in/colony"
	"log"
)

// FindAllPaths performs a depth-first search (DFS) to find all possible paths from the start room to the end room in the colony.
// It populates the `allPaths` slice with the paths found, where each path is represented as a slice of room names.
// If no paths are found, it logs an error indicating that the start and end rooms are not connected.
func FindAllPaths(allPaths *[][]string, c *colony.Colony) error {
	var depthFirstSearch func(currentRoom *colony.Room, visitedRooms map[*colony.Room]bool, path []string, allPaths *[][]string)
	depthFirstSearch = func(currentRoom *colony.Room, visitedRooms map[*colony.Room]bool, path []string, allPaths *[][]string) {
		visitedRooms[currentRoom] = true
		path = append(path, currentRoom.Name)

		if currentRoom == c.End {
			pathCopy := make([]string, len(path))
			copy(pathCopy, path)

			*allPaths = append(*allPaths, pathCopy)
		}

		for _, neighborRoom := range currentRoom.ConnectedList {
			if !visitedRooms[neighborRoom] {
				depthFirstSearch(neighborRoom, visitedRooms, path, allPaths)
			}
		}
		delete(visitedRooms, currentRoom)
	}

	visitedRooms := make(map[*colony.Room]bool)
	depthFirstSearch(c.Start, visitedRooms, []string{}, allPaths)
	if len(*allPaths) == 0 {
		log.Fatal("start and end are not connected")
	}
	sortRoutes(*allPaths)
	return nil
}
