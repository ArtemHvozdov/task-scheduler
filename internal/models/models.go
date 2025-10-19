package models

type Game struct {
	ID         int
	Name       string
	GameChatID int64
	CurrentTaskID int
	TimeUpdateTask int64 // Unix timestamp of the last task update
	TotalPlayers  int    // max 5
	Status        string // "waiting", "playing", "finished"
}

const (
	StatusGameWaiting  = "waiting"
	StatusGamePlaying  = "playing"
	StatusGameFinished = "finished"
)