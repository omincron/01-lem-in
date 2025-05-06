package paths

import (
	"lem-in/moves"
)

// FindTrulyOptimalGroup returns the group of paths that results in the fewest number of total turns.
func FindTrulyOptimalGroup(pathGroups map[int][][]string, ants int) [][]string {
	var (
		bestGroup [][]string
		minTurns  = -1
	)

	for _, group := range pathGroups {
		antMoves := moves.GenerateAntMoves(ants, group)

		// Find the max length of any ant's move list (this is the number of turns)
		currentTurns := 0
		for _, moves := range antMoves {
			if len(moves) > currentTurns {
				currentTurns = len(moves)
			}
		}

		if minTurns == -1 || currentTurns < minTurns {
			minTurns = currentTurns
			bestGroup = group
		}
	}

	return bestGroup
}
