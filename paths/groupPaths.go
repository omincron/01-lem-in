package paths

// GroupPaths organizes paths into groups based on conflicts.
// Paths without conflicts are grouped together and returned as a map.
// The map key is the group index, and the value is a slice of paths in that group.
func GroupPaths(paths [][]string) map[int][][]string {
	pathGroups := make(map[int][][]string)

	// Initially group each path by its index.
	for pathIndex, path := range paths {
		pathGroups[pathIndex] = append(pathGroups[pathIndex], path)
	}

	// Compare paths and add them to groups if they do not conflict.
	for _, path := range paths {
		for groupIndex, group := range pathGroups {
			if !PathsConflict(group, path) {
				pathGroups[groupIndex] = append(pathGroups[groupIndex], path)
			}
		}
	}

	return pathGroups
}
