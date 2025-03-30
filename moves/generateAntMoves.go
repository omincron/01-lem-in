package moves

import "fmt"

// GenerateAntMoves assigns paths to ants based on the best-rated paths and returns a slice of moves for each ant.
func GenerateAntMoves(numAnts int, paths [][]string) [][]string {
	pathInfo := createPathData(paths)

	movesPerAnt := make([][]string, numAnts)

	for antIndex := 0; antIndex < numAnts; antIndex++ {
		bestPathIndex := getBestRatedPathIndex(pathInfo)

		selectedPath := pathInfo[bestPathIndex]
		movesForAnt := make([]string, selectedPath.rating-len(selectedPath.path))
		for _, room := range selectedPath.path {
			movesForAnt = append(movesForAnt, fmt.Sprintf("L%d-%s", antIndex+1, room))
		}
		movesPerAnt[antIndex] = movesForAnt
		pathInfo[bestPathIndex].rating++
	}
	return movesPerAnt
}
