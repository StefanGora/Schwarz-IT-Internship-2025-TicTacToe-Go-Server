package game

import "game-server/internal/utils"

type BoardMove struct {
	PlayerName string `json:"PlayerName"`
	Row        int    `json:"Row"`
	Col        int    `json:"Col"`
}

// Function used to validade stdin input fot a move
// @params
// row - integer speciffing the row index
// col - integer speciffing the collumn index
// gb - Two D integer array representing the bordgame
// @return
// false - row or col fail any validation check
// true - row and col are valid inputs
func (bm *BoardMove) MoveCheck(gb [utils.BoardLen][utils.BoardLen]int) (ok bool, message string) {

	//check if row out of bounds
	if (bm.Row < 0) || bm.Row > (utils.BoardLen-1) {
		return false, "Move out of bounds"
	}

	//check if collumn out of bounds
	if (bm.Col < 0) || (bm.Col > (utils.BoardLen - 1)) {
		return false, "Move out of bounds"
	}

	//check if a player already used this move to avoid overight
	// 0 - valid space
	// 1 - player with symbol X
	// 2 - player with symbol Y
	if gb[bm.Row][bm.Col] != 0 {
		return false, "Square Already used"
	}
	return true, "Valid Move"
}
