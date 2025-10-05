package utils

// This function takes the index of a row and colum and checks if
// either the line or collumn are meeting a win condtion
// If the coordonates are on one of the diagonals the function also
// checks that diagonal
// The function can suport a matrix of arbitrary dimention
// @params
// row - integer speciffing the row index
// col - integer speciffing the collumn index
// gb - Two D integer array representing the bordgame
// @returns
// win - bool True if the valueCheck is equal with all values
// on either a line, column or diagonal
func WinCondition(row, col int, gb [BoardLen][BoardLen]int) bool {

	win := false

	//target value used to compare a portion of the gameboard
	//use it to store the current move of the game
	valueCheck := gb[row][col]

	//check line
	for i := range BoardLen {
		if gb[row][i] != valueCheck {

			win = false
			break
		} else {
			win = true
		}
	}

	if win {
		return win
	}

	//check col
	for i := range BoardLen {
		if gb[i][col] != valueCheck {
			win = false
			break
		} else {
			win = true
			//return win
		}
	}

	if win {
		return win
	}

	//check first diagonal
	if row == col {
		for i := range BoardLen {
			if gb[i][i] != valueCheck {
				win = false
				break
			} else {
				win = true
				//return win
			}
		}
	}

	if win {
		return win
	}

	//check second diagonal
	if row+col == BoardLen-1 {
		for i := range BoardLen {
			if gb[i][BoardLen-i-1] != valueCheck {
				win = false
				break
			} else {
				win = true
				//return win
			}
		}
	}

	return win

}
