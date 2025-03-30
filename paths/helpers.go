package paths

import "sort"

// sortRoutes sorts the provided slice of routes in ascending order based on the length of each route.
// The sorting ensures that shorter paths come first, which can be useful for optimizing or processing the paths.
func sortRoutes(allRoutes [][]string) {
	sort.Slice(allRoutes, func(i int, j int) bool {
		return len(allRoutes[i]) < len(allRoutes[j])
	})
}

// PathsConflict checks if there is any conflict between the given path and the list of existing paths.
// A conflict occurs if any room (except the start and end) in the new path is already present in any of the existing paths.
func PathsConflict(existingPaths [][]string, newPath []string) bool {
    for _, existingPath := range existingPaths {
        roomsInExistingPath := make(map[string]bool)

        if len(existingPath) == 2 && len(newPath) == 2 {
            return true
        }

        for _, currentRoom := range existingPath[1 : len(existingPath)-1] {
            roomsInExistingPath[currentRoom] = true
        }

        for _, currentRoom := range newPath[1 : len(newPath)-1] {
            if roomsInExistingPath[currentRoom] {
                return true
            }
        }
    }
    return false // No conflict
}
