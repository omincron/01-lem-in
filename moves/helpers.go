package moves

type pathData struct {
	rating int
	path   []string
}

// createPathData processes raw paths and creates a list of pathData objects, each holding path rating and the path itself.
func createPathData(rawPaths [][]string) (pathDataList []pathData) {
	for _, path := range rawPaths {
		// Exclude the start and end room from the path
		path = path[1:]
		pathDataList = append(pathDataList, pathData{len(path), path})
	}
	return
}

// getBestRatedPathIndex returns the index of the path with the best (smallest) rating.
func getBestRatedPathIndex(paths []pathData) (bestPathIndex int) {
	bestPathIndex = 0
	for idx, path := range paths {
		if paths[bestPathIndex].rating >= path.rating {
			bestPathIndex = idx
		}
	}
	return
}
