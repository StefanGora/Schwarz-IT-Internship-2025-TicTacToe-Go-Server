package utils

const BoardLen = 3

type GameRequestType int

const (
	JoinGame GameRequestType = iota
	MakeMove
)

type ManagerRequestType int

const (
	SelectWaitingSession GameRequestType = iota
	CheckPlayerSession
	FinishSession
)
