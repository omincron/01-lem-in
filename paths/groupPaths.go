package paths

// GroupPaths groups the provided paths into different groups based on their conflicts. Paths that do not have conflicts
// with each other are grouped together, and the result is returned as a map where the key is an index and the value is
// a slice of paths that belong to that group.
func GroupPaths(paths [][]string) map[int][][]string {
	pathGroups := make(map[int][][]string)
	
	// Initially group paths by their index
	for pathIndex, path := range paths {
		pathGroups[pathIndex] = append(pathGroups[pathIndex], path)
	}

	// Compare paths and add them to the groups if they do not conflict
	for _, path := range paths {
		for groupIndex, group := range pathGroups {
			if !PathsConflict(group, path) {
				pathGroups[groupIndex] = append(pathGroups[groupIndex], path)
			}
		}
	}
	
	return pathGroups
}
