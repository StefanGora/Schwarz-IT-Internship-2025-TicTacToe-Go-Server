package game

import (
	"fmt"
	"game-server/internal/utils"
	"net/http"
)

// Request for a single game session
// Used to get data from the server HTTP request,
// process a game action
type GameRequest struct {
	Type     utils.GameRequestType
	Payload  any
	Response chan any
}

// Creating the response data based on the selected game acction
type ServerResponse struct {
	Message string
	Code    int
	Error   error
}

type Game struct {
	palyerList    map[string]int
	gameBoard     [utils.BoardLen][utils.BoardLen]int
	drawCount     int
	status        string
	currentPlayer string
	Requests      chan GameRequest
}

// Creates a new game instancee
func NewGame() *Game {
	game := &Game{
		palyerList:    make(map[string]int),
		status:        "Waiting",
		currentPlayer: "",
		Requests:      make(chan GameRequest),
	}

	go game.RequestsWorker()

	return game
}

// Get game stasus outside game pack
func (g *Game) GetGameStatus() string {
	return g.status
}

// Reads a game request from the game sessin internal chanel
// Based on the request type triggers a function handler
// Sets the respose and loads it on the request internal chanel
func (g *Game) RequestsWorker() {
	for req := range g.Requests {
		response := ServerResponse{}
		switch req.Type {
		case utils.JoinGame:
			response.Error = g.handleJoinGameSession(req.Payload.(*Player))
		case utils.MakeMove:
			response.Message, response.Code, response.Error = g.handleGameSession(req.Payload.(*BoardMove))
		}
		req.Response <- response
	}
}

// Creates a game request instance and loads it
// on the chanel of the internal game session
// go routine (RequestsWorker)
// @params
// reqType - ENUM for the request type
// payload - data type any to handle data for different HTTP requests
// @returns
// ServerResponse struct, loaded with with different data based on the HTTP request
func (g *Game) procesGameRequest(reqType utils.GameRequestType, payload any) ServerResponse {
	resultChan := make(chan any)

	// Set the new requesr=t instance
	req := GameRequest{
		Type:     reqType,
		Payload:  payload,
		Response: resultChan,
	}
	// Put the request on the chanel
	g.Requests <- req

	// Wait and a recive a procesed respomse from worker
	response := (<-resultChan).(ServerResponse)
	return response
}

// Function called in the server handler for joining a game session
// It calls procesGameRequests and sets the request type at JoinGame
// and payload as pointer to the unmarshaled player
// procesGameRequest sets the request data and waits the response from Worker
// Worker triggers a handler function with all the player validation logic
// @params
// player - pointer to a player struct unmarshaled from the HTTP request
// @returns
// eror - returns an error based on thew procesed response
func (g *Game) JoinGameSession(player *Player) error {
	response := g.procesGameRequest(utils.JoinGame, player)
	return response.Error
}

// function handler used on on JoinGame requests in the Worker
// Dooes all the platyer valiidation and sets up a games session ready to play
// @params
// player - pointer to the unmarshaled player
// @returns
// error - based on the plyaer data validation
func (g *Game) handleJoinGameSession(player *Player) error {
	// Check if game is full
	if len(g.palyerList) >= 2 {
		return fmt.Errorf("Game is full")
	}

	// Input Name Validation
	ok, message := player.inputValidation()
	if !ok {
		return fmt.Errorf("%s", message)
	}

	// Check for duplicated name
	if _, ok := g.palyerList[player.Name]; ok {
		return fmt.Errorf("Player Name already exists")
	}

	// Assign zero value at the player creation
	g.palyerList[player.Name] = 0

	/*  Assign randomlly Move Codes for mapping the player symbol
	See assignMoves function for details
	1 - X
	2 - Y
	*/
	if len(g.palyerList) != 2 {
		return nil
	}

	utils.AssignMoves(g.palyerList)
	g.status = "Playing"
	for k, v := range g.palyerList {
		switch v {
		case 1:
			fmt.Printf("Player %s starts with X\n", k)
		case 2:
			fmt.Printf("Player %s starts with 0\n", k)
		}
	}

	return nil
}

// check if the unmarhsaled move was made by a player with acces to
// the g game instance
// @params
// bm - pointer to a boardMove struct with the unmarhsaled data fron an HTTP request
// @returns
// error
func (g *Game) playerValidation(bm *BoardMove) error {
	// Check if player has access to the game
	if _, ok := g.palyerList[bm.PlayerName]; !ok {
		return fmt.Errorf("Player %s can't acces this game session", bm.PlayerName)
	}
	return nil
}

// ensures that player from the HTTP requets didn't register a move outsied of his turn
// @parmas
// bm - pointer to a boardMove struct with the unmarhsaled data fron an HTTP request
// @returns
// error
func (g *Game) tooManyMovesValidation(bm *BoardMove) error {
	if bm.PlayerName == g.currentPlayer {
		return fmt.Errorf("Player %s already moved", g.currentPlayer)
	} else {
		g.currentPlayer = bm.PlayerName
	}
	return nil
}

// function used for validation and registering a correct move to the game board
// @parmas
// bm - pointer to a boardMove struct with the unmarhsaled data fron an HTTP request
// @returns
// error
func (g *Game) registerMove(bm *BoardMove) error {
	// Check for valid move
	if ok, message := bm.MoveCheck(g.gameBoard); ok {
		// Increment draw counter
		g.drawCount++
		// Register new move
		g.gameBoard[bm.Row][bm.Col] = g.palyerList[bm.PlayerName]
		// Print GameBoard
		fmt.Println("================")
		utils.PrintGameboard(g.gameBoard)
		fmt.Println("================")
	} else {
		// Empty current player to try again
		g.currentPlayer = ""
		return fmt.Errorf("%v", message)
	}

	return nil
}

// check for draw
// @returns
// string - server response
func (g *Game) Draw() string {
	if g.drawCount >= len(g.gameBoard)*len(g.gameBoard) {
		fmt.Println("Draw")
		fmt.Println("Game session ended")
		// set server message response
		message := "Game ended in a draw"
		// set game status to ended
		g.status = "Ended"
		return message
	}
	return ""
}

// check for win-condtion
// bm - pointer to a boardMove struct with the unmarhsaled data fron an HTTP request
// @returns
// string - server response
func (g *Game) Win(bm *BoardMove) string {
	winCondition := utils.WinCondition(bm.Row, bm.Col, g.gameBoard)
	if winCondition {
		fmt.Printf("Player %s won", bm.PlayerName)
		// set server message response
		message := fmt.Sprintf("Player %s won", bm.PlayerName)
		// set game status to ended
		g.status = "Ended"
		return message
	}
	return ""
}

// Function called in the server handler for a game session
// It calls procesGameRequests and sets the request type at MakeMove
// and payload as pointer to the unmarshaled player
// procesGameRequest sets the request data and waits the response from Worker
// Worker triggers a handler function with all the gameplay logic
// @params
// bm - pointer to a boardMove struct with the unmarhsaled data fron an HTTP request
// @returns
// string - server response message
// int - HTTP Code
// eror - returns an error based on the game state or move validation
func (g *Game) GameSession(bm *BoardMove) (string, int, error) {
	response := g.procesGameRequest(utils.MakeMove, bm)
	return response.Message, response.Code, response.Error
}

// function handler used on on MakeMove requests in the Worker
// Checks the game status and if the game is stil playng doese move validation
// if not returns an error acording to the game status
// @params
// bm - pointer to a boardMove struct with the unmarhsaled data fron an HTTP request
// @returns
// string - server response message
// int - HTTP Code
// eror - returns an error based on the game state or move validation
func (g *Game) handleGameSession(bm *BoardMove) (string, int, error) {

	// Check game status
	switch g.status {
	case "Playing":
		// Check if player has access to the game
		err := g.playerValidation(bm)
		if err != nil {
			return "", http.StatusForbidden, err
		}

		// Check if player already moved
		err = g.tooManyMovesValidation(bm)
		if err != nil {
			return "", http.StatusBadRequest, err
		}

		// Register valid move
		err = g.registerMove(bm)
		if err != nil {
			return "", http.StatusBadRequest, err
		}
		// Check for draw
		message := g.Draw()
		if message != "" {
			return message, http.StatusOK, nil
		}

		// Check for win
		message = g.Win(bm)
		if message != "" {
			return message, http.StatusOK, nil
		}
		return "", http.StatusOK, nil
	case "Waiting":
		return "", http.StatusBadRequest, fmt.Errorf("waiting for players to join the game")
	case "Ended":
		return "", http.StatusBadRequest, fmt.Errorf("game has ended")
	default:
		return "", http.StatusInternalServerError, fmt.Errorf("unexpected server bevavoire! Game Status: %s", g.status)
	}
}
