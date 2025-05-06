package paths

import (
	"lem-in/colony"
	"log"
)

// FindAllPaths finds all possible paths from the start room to the end room in the colony using DFS.
// Populates `allPaths` with the paths found, where each path is a slice of room names.
// Logs an error if no paths are found.
func FindAllPaths(allPaths *[][]string, c *colony.Colony) error {
	var depthFirstSearch func(currentRoom *colony.Room, visitedRooms map[*colony.Room]bool, path []string, allPaths *[][]string)

	// Recursive DFS function to explore paths.
	depthFirstSearch = func(currentRoom *colony.Room, visitedRooms map[*colony.Room]bool, path []string, allPaths *[][]string) {
		visitedRooms[currentRoom] = true
		path = append(path, currentRoom.Name)

		// If the end room is reached, save the current path.
		if currentRoom == c.End {
			pathCopy := make([]string, len(path))
			copy(pathCopy, path)
			*allPaths = append(*allPaths, pathCopy)
		}

		// Explore connected rooms that haven't been visited.
		for _, neighborRoom := range currentRoom.ConnectedList {
			if !visitedRooms[neighborRoom] {
				depthFirstSearch(neighborRoom, visitedRooms, path, allPaths)
			}
		}

		// Backtrack by unmarking the current room as visited.
		delete(visitedRooms, currentRoom)
	}

	// Initialize visited rooms and start the DFS from the start room.
	visitedRooms := make(map[*colony.Room]bool)
	depthFirstSearch(c.Start, visitedRooms, []string{}, allPaths)

	// If no paths are found, log an error.
	if len(*allPaths) == 0 {
		log.Fatal("start and end are not connected")
	}

	// Sort the paths for consistency.
	sortRoutes(*allPaths)
	return nil
}
