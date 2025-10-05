package utils

import "math/rand/v2"

func AssignMoves(playerMap map[string]int) {
	codeMoves := rand.Perm(len(playerMap))
	// 1 indexing
	for i := range codeMoves {
		codeMoves[i]++
	}

	keys := make([]string, 0, len(playerMap))
	for k := range playerMap {
		keys = append(keys, k)
	}

	for i, codeMove := range codeMoves {
		playerName := keys[i]
		playerMap[playerName] = codeMove
	}
}
