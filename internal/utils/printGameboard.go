package utils

import (
	"fmt"
	"strings"
)

// This function creates a grid utils.BoardLen x utils.BoardLen (predefined dimestion)
// It uses a basic int - string mapping wich will later use it to
// assign a symbol to each player
//
//	0 - no player
//	1 - player with symbol X
//	2 - player with symbol 0
//
// @params
// gb - Two D integer array representing the bordgame
func PrintGameboard(gb [BoardLen][BoardLen]int) {

	for row := range gb {
		for col := range gb[row] {

			switch gb[row][col] {
			case 0:
				fmt.Print(" ")
			case 1:
				fmt.Print("X")
			case 2:
				fmt.Print("0")
			}

			if col != BoardLen-1 {
				fmt.Print("|")
			}

		}
		fmt.Println()

		if row != BoardLen-1 {
			fmt.Println(strings.Repeat("_ ", BoardLen))
		}

	}
}
