package paths

// FindOptimalGroup selects and returns the group with the most paths from the given path groups.
func FindOptimalGroup(pathGroups map[int][][]string) [][]string {
	if len(pathGroups) == 0 {
		return nil
	}

	largestGroupIndex := 0
	for groupIndex := range pathGroups {
		if len(pathGroups[groupIndex]) > len(pathGroups[largestGroupIndex]) {
			largestGroupIndex = groupIndex
		}
	}
	return pathGroups[largestGroupIndex]
}
