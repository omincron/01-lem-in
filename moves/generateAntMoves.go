package moves

import "fmt"

// GenerateAntMoves assigns paths to ants based on the best-rated paths.
// Returns a slice of moves for each ant.
func GenerateAntMoves(numAnts int, paths [][]string) [][]string {
	pathInfo := createPathData(paths) // Initialize path data with ratings.

	movesPerAnt := make([][]string, numAnts)

	for antIndex := 0; antIndex < numAnts; antIndex++ {
		bestPathIndex := getBestRatedPathIndex(pathInfo) // Select the best path.

		selectedPath := pathInfo[bestPathIndex]
		movesForAnt := make([]string, selectedPath.rating-len(selectedPath.path))

		// Generate moves for the current ant along the selected path.
		for _, room := range selectedPath.path {
			movesForAnt = append(movesForAnt, fmt.Sprintf("L%d-%s", antIndex+1, room))
		}

		movesPerAnt[antIndex] = movesForAnt
		pathInfo[bestPathIndex].rating++ // Update the path rating.
	}
	return movesPerAnt
}
