package moves

type pathData struct {
	rating int
	path   []string
}

// createPathData converts raw paths into a list of pathData objects.
// Each object contains the path's rating (length) and the path itself.
func createPathData(rawPaths [][]string) (pathDataList []pathData) {
	for _, path := range rawPaths {
		// Exclude the start and end room from the path.
		path = path[1:]
		pathDataList = append(pathDataList, pathData{len(path), path})
	}
	return
}

// getBestRatedPathIndex finds the index of the path with the smallest rating.
func getBestRatedPathIndex(paths []pathData) (bestPathIndex int) {
	bestPathIndex = 0
	for idx, path := range paths {
		if paths[bestPathIndex].rating >= path.rating {
			bestPathIndex = idx
		}
	}
	return
}
