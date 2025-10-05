package main

import (
	"fmt"
	gameServer "game-server/internal/server"
)

func main() {

	server, err := gameServer.New()
	if err != nil {
		fmt.Println(err)
		return
	}
	server.Start()
}
