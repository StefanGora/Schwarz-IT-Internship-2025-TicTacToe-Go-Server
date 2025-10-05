package game

import (
	"fmt"
	"game-server/internal/utils"
)

// Request Struct used to wrapp data from the HTTP Request
// used for GameManager to handle multiple game session
// and send data corectly to sessions
type ManagerRequest struct {
	Type     utils.GameRequestType
	Payload  any
	Response chan any
}

type GameManager struct {
	GameList   map[int]*Game
	PlayerList map[string]int
	Requests   chan ManagerRequest
}

// create a new Game Manager instance
func StartGameManager() *GameManager {
	gm := GameManager{
		GameList:   make(map[int]*Game),
		PlayerList: make(map[string]int),
		Requests:   make(chan ManagerRequest),
	}

	go gm.ManagerWorker()

	return &gm
}

// Reads a game request from the game manager internal chanel
// Based on the request type triggers a function handler
// Sets the respose and loads it on the request internal chanel
func (gm *GameManager) ManagerWorker() {
	for req := range gm.Requests {
		switch req.Type {
		case utils.SelectWaitingSession:
			player := req.Payload.(*Player)
			id, game := gm.handleSelectWaitingSession(player)
			response := struct {
				Id   int
				Game *Game
			}{Id: id, Game: game}
			req.Response <- response
		case utils.CheckPlayerSession:
			player := req.Payload.(*Player)
			response := gm.handleCheckPlayerSession(player)
			req.Response <- response
		case utils.FinishSession:
			id := req.Payload.(int)
			gm.handleFinishSession(id)
			req.Response <- nil
		}
	}
}

// Creates a game request instance and loads it
// on the chanel of the internal game session
// go routine (RequestsWorker)
// @params
// reqType - ENUM for the request type
// payload - data type any to handle data for different HTTP requests
// @returns
// any - function handlers triggered in worker have diffrent returns types
func (gm *GameManager) procesManagerRequest(reqType utils.GameRequestType, payload any) any {
	resultChan := make(chan any)

	req := ManagerRequest{
		Type:     reqType,
		Payload:  payload,
		Response: resultChan,
	}
	gm.Requests <- req

	return <-resultChan
}

// Function called in the server handler for joining a game session
// It calls procesManagerRequest and sets the request type at CheckPlayerSession
// and payload as pointer to the unmarshaled player
// procesGameRequest sets the request data and waits the response from Worker
// Worker triggers a handler function that checks for an existing player-sessionId pair
// @params
// player - pointer to a player struct unmarshaled from the HTTP request
// @returns
// eror - returns an error based on thew procesed response
func (gm *GameManager) CheckPlayerSession(p *Player) error {
	response := gm.procesManagerRequest(utils.CheckPlayerSession, p).(bool)
	if response {
		return fmt.Errorf("Player already in session with id %d", gm.PlayerList[p.Name])
	}
	return nil
}

// Check if the player has an entry in the GameManager player map with a value of an
// existing game session
// player - pointer to a player struct unmarshaled from the HTTP request
// @returns
// bool
func (gm *GameManager) handleCheckPlayerSession(p *Player) bool {
	if _, ok := gm.PlayerList[p.Name]; ok {
		return true
	}
	return false
}

// Function called in the server handler for joining a game session
// It calls procesManagerRequest and sets the request type at SelectWaitingSession
// and payload as pointer to the unmarshaled player
// procesGameRequest sets the request data and waits the response from Worker
// Worker triggers a handler function that selects an watig session or creates a new session
// @params
// player - pointer to a player struct unmarshaled from the HTTP request
// @returns
// int - session id
// game - pointer to the game session struct
func (gm *GameManager) SelectWaitingSession(player *Player) (int, *Game) {
	response := gm.procesManagerRequest(utils.SelectWaitingSession, player).(struct {
		Id   int
		Game *Game
	})
	return response.Id, response.Game
}

// Check for existing sessions with status waiting
// Create a new entry in the session map if no available games
// @params
// player - pointer to a player struct unmarshaled from the HTTP request
// @returns
// int - session id
// game - pointer to the game session struct
func (gm *GameManager) handleSelectWaitingSession(p *Player) (int, *Game) {
	for id, game := range gm.GameList {
		if game.GetGameStatus() == "Waiting" {
			gm.PlayerList[p.Name] = id
			return id, game
		}
	}
	// No waiting game found, create a new one
	newID := len(gm.GameList)
	newGame := NewGame()
	gm.GameList[newID] = newGame
	gm.PlayerList[p.Name] = newID
	return newID, newGame
}

// Function called in the server handler for game session
// It calls procesManagerRequest and sets the request type at FinishSession
// and payload as an id for a game session
// procesGameRequest sets the request data and waits the response from Worker
// Worker triggers a handler function that selects an watig session or creates a new session
// @params
// id - game id
func (gm *GameManager) FinishSession(id int) {
	gm.procesManagerRequest(utils.FinishSession, id)
}

// delets session data and entryes from the player map
// @params
// id - game id
func (gm *GameManager) handleFinishSession(id int) {
	gameInstance := gm.GameList[id]

	// remove players from session
	for playerName := range gameInstance.palyerList {
		delete(gm.PlayerList, playerName)
	}
	// remove ended session
	delete(gm.GameList, id)
}
