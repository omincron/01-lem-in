package paths

import (
	"lem-in/moves"
)

// FindTrulyOptimalGroup determines the group of paths that minimizes the total number of turns.
// Returns the optimal group of paths.
func FindTrulyOptimalGroup(pathGroups map[int][][]string, ants int) [][]string {
	var (
		bestGroup [][]string
		minTurns  = -1
	)

	for _, group := range pathGroups {
		antMoves := moves.GenerateAntMoves(ants, group)

		// Calculate the number of turns as the max length of any ant's move list.
		currentTurns := 0
		for _, moves := range antMoves {
			if len(moves) > currentTurns {
				currentTurns = len(moves)
			}
		}

		// Update the best group if the current group requires fewer turns.
		if minTurns == -1 || currentTurns < minTurns {
			minTurns = currentTurns
			bestGroup = group
		}
	}

	return bestGroup
}
