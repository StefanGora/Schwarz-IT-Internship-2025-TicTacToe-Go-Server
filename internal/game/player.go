package game

import "strings"

type Player struct {
	Name string `json:"Name"`
}

func (player *Player) inputValidation() (ok bool, message string) {
	// Returns empty slice if Player Name contains only spaces
	inputCheck := strings.Fields(player.Name)

	// Check for empty string name
	if len(inputCheck) == 0 {
		return false, "Invalid Name: Empty Name"
	}

	// Check for extra space at the beging and end of name
	if strings.HasPrefix(player.Name, " ") || strings.HasSuffix(player.Name, " ") {
		return false, "Invalid Name: To many spaces at the begening or end"
	}

	return true, "Valid Name"
}
