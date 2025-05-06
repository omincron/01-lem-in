package paths

import "sort"

// sortRoutes sorts the routes in ascending order based on their length.
// Shorter paths are prioritized, which can help with optimization or processing.
func sortRoutes(allRoutes [][]string) {
	sort.Slice(allRoutes, func(i, j int) bool {
		return len(allRoutes[i]) < len(allRoutes[j])
	})
}

// PathsConflict checks if the new path conflicts with any existing paths.
// A conflict occurs if any room (excluding start and end) in the new path
// is already present in any of the existing paths.
func PathsConflict(existingPaths [][]string, newPath []string) bool {
	for _, existingPath := range existingPaths {
		roomsInExistingPath := make(map[string]bool)

		// Special case: single-room paths conflict with each other.
		if len(existingPath) == 2 && len(newPath) == 2 {
			return true
		}

		// Map rooms in the existing path (excluding start and end).
		for _, currentRoom := range existingPath[1 : len(existingPath)-1] {
			roomsInExistingPath[currentRoom] = true
		}

		// Check for conflicts in the new path (excluding start and end).
		for _, currentRoom := range newPath[1 : len(newPath)-1] {
			if roomsInExistingPath[currentRoom] {
				return true
			}
		}
	}
	return false // No conflict
}
