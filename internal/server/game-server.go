package server

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"game-server/internal/game"
	"game-server/internal/jwt"
	"io"
	"net/http"
	"os"
	"time"
)

type Server struct {
	GameManager    *game.GameManager
	rsaRprivateKey *rsa.PrivateKey
	rsaRbuliceKey  *rsa.PublicKey
}

func New() (*Server, error) {
	privateKey, err := ReadPrivatKey()
	if err != nil {
		return nil, fmt.Errorf("error creating server instance: %v", err)
	}

	publicKey, err := ReadPublicey()
	if err != nil {
		return nil, fmt.Errorf("error creating server instance: %v", err)
	}

	s := Server{
		GameManager:    game.StartGameManager(),
		rsaRprivateKey: privateKey,
		rsaRbuliceKey:  publicKey,
	}

	return &s, nil
}

func ReadPrivatKey() (*rsa.PrivateKey, error) {
	keyBytes, err := os.ReadFile("../private.pem")
	if err != nil {
		return nil, fmt.Errorf("cannot read private key file: %v", err)
	}

	// Extract bynary data from PEM file
	// block - private key bytes
	// rest - any other aditional or residual input (nil if the file is wel formated)
	block, rest := pem.Decode(keyBytes)
	if block == nil || block.Type != "RSA PRIVATE KEY" {
		return nil, fmt.Errorf("failed to decode PEM block containing privat key! REST: %v", rest)
	}

	// Convert key from PEM block type to pointer of rsa.PrivateKey type
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("could not parse private key")
	}

	return key, nil
}

func ReadPublicey() (*rsa.PublicKey, error) {
	keyBytes, err := os.ReadFile("../public.pem")
	if err != nil {
		return nil, fmt.Errorf("cannot read private key file: %v", err)
	}

	// Extract bynary data from PEM file
	// block - private key bytes
	// rest - any other aditional or residual input (nil if the file is wel formated)
	block, rest := pem.Decode(keyBytes)
	if block == nil || block.Type != "PUBLIC KEY" {
		return nil, fmt.Errorf("failed to decode PEM block containing public key! REST: %v", rest)
	}

	// Convert key from PEM block type to any
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("could not parse public key")
	}

	// Type assertion to get the specific *rsa.PublicKey type
	rsaKey, ok := pub.(*rsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("public key is not of type RSA")
	}

	return rsaKey, nil

}

func (s *Server) loginPlayer(w http.ResponseWriter, req *http.Request) {
	// procesing request body
	bodyBytes, err := io.ReadAll(req.Body)

	if err != nil {
		http.Error(w, fmt.Sprintf("Error procesign request body: %v", err), http.StatusInternalServerError)
		return
	}
	defer req.Body.Close()
	player := game.Player{}
	// Unmarshaling player data
	err = json.Unmarshal(bodyBytes, &player)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error unmarshaling json: %v", err), http.StatusInternalServerError)
		return
	}
	// Create JWT token instance
	token := jwt.Token{
		Header: jwt.Header{Alg: "RS256", Typ: "JWT"},
		Claim: jwt.Claim{
			PlayerName: player.Name,
			Exp:        time.Now().Add(time.Minute * 1).Unix(),
		},
	}

	// Encode Token
	tokenString, err := token.EncodeToken()
	if err != nil {
		http.Error(w, fmt.Sprintf("Error Encoding JWT Token: %v", err), http.StatusInternalServerError)
		return
	}
	// Sign with private key
	err = token.SignToken(tokenString, s.rsaRprivateKey)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error Signing JWT Token: %v", err), http.StatusInternalServerError)
		return
	}

	// Create JWT token
	tokenString = token.AssambleToken(tokenString)

	response := struct {
		Status string `json:"status"`
		Token  string `json:"token"`
	}{Status: "Ok", Token: tokenString}

	responseByte, err := json.Marshal(response)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error Marshaling Response: %v", err), http.StatusInternalServerError)
		return
	}

	err = token.CheckSignature(tokenString, s.rsaRbuliceKey)
	if err != nil {
		http.Error(w, fmt.Sprintf("%v", err), http.StatusInternalServerError)
		return
	} else {
		fmt.Println("Good signature")
	}
	// Set Response Headers
	w.Header().Set("Content-Type", "application/json")
	// Set http status
	w.WriteHeader(http.StatusOK)
	// Writter response message
	w.Write(responseByte)

}

/*
Function used to register player on a game seesion
Proces a POST request from clients who send theri input data
Adds palyers to the game instance
*/
func (s *Server) registerPlayer(w http.ResponseWriter, req *http.Request) {
	// procesing request body
	bodyBytes, err := io.ReadAll(req.Body)

	if err != nil {
		http.Error(w, fmt.Sprintf("Error procesign request body: %v", err), http.StatusInternalServerError)
		return
	}
	defer req.Body.Close()

	player := game.Player{}
	// Unmarshaling player data
	err = json.Unmarshal(bodyBytes, &player)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error unmarshaling json: %v", err), http.StatusInternalServerError)
		return
	}

	// Call game manager to check if player is already in an another session
	err = s.GameManager.CheckPlayerSession(&player)
	if err != nil {
		http.Error(w, fmt.Sprintf("%v", err), http.StatusBadRequest)
		return
	}

	// Call game manager to search for available sessions
	id, game := s.GameManager.SelectWaitingSession(&player)
	// Join the player to the game and start the game if the session player list is full
	err = game.JoinGameSession(&player)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error geting player %v", err), http.StatusInternalServerError)
		return
	}

	fmt.Printf("Player %s joined game session with id %d\n", player.Name, id)
}

func (s *Server) gameSession(w http.ResponseWriter, req *http.Request) {
	// Proces request
	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error procesign request body: %v", err), http.StatusInternalServerError)
		return
	}
	defer req.Body.Close()

	// Unmarshaling board move
	curPlayerMove := game.BoardMove{}
	err = json.Unmarshal(bodyBytes, &curPlayerMove)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error unmarshaling json: %v", err), http.StatusInternalServerError)
		return
	}

	// Check if player is in any Active Games
	if _, ok := s.GameManager.PlayerList[curPlayerMove.PlayerName]; !ok {
		http.Error(w, fmt.Sprintf("no session available for player %s", curPlayerMove.PlayerName), http.StatusBadRequest)
		return
	}

	// Call game manager to return the session Id in wich the current player is
	sessionId := s.GameManager.PlayerList[curPlayerMove.PlayerName]
	// Get the pointet to the current player game session
	currentGame := s.GameManager.GameList[sessionId]
	// Check for error or response message
	message, httpCode, err := currentGame.GameSession(&curPlayerMove)
	if err != nil {
		http.Error(w, fmt.Sprintf("%v", err), httpCode)
		return
	}

	// Send Response
	if message != "" {
		// Marshaling response
		messageJson, err := json.Marshal(message)
		if err != nil {
			http.Error(w, "Error creating JSON response", http.StatusInternalServerError)
			return
		}
		// Set Response Headers
		w.Header().Set("Content-Type", "application/json")
		// Set http status
		w.WriteHeader(httpCode)
		// Writter response message
		w.Write(messageJson)

		// Call game manger to end the session if the game ended
		if currentGame.GetGameStatus() == "Ended" {
			s.GameManager.FinishSession(sessionId)
		}
	}
}

func (s *Server) registerRoute() {
	http.HandleFunc("/get-player", s.registerPlayer)
	http.HandleFunc("/game-session", s.gameSession)
	http.HandleFunc("/login", s.loginPlayer)
}

func (s *Server) Start() {
	s.registerRoute()
	fmt.Println("Listening on port 5050")
	http.ListenAndServe(":5050", nil)
}
