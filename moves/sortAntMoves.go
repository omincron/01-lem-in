package moves

// SortAntMoves sorts the moves for each ant into separate paths based on steps and returns the sorted result.
func SortAntMoves(antMoves [][]string) [][]string {
	lastAntIndex := len(antMoves) - 1
	sortedMoves := make([][]string, len(antMoves[lastAntIndex]))

	for _, movesForAnt := range antMoves {
		for i, move := range movesForAnt {
			if move != "" {
				sortedMoves[i] = append(sortedMoves[i], move)
			}
		}
	}
	return sortedMoves
}

