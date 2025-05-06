package moves

// SortAntMoves organizes the moves for each ant into steps, grouping moves by their order.
// Returns a slice where each element contains the moves for a specific step.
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
