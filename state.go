package main

import (
	"strconv"
	"time"
)

var activeGames = map[string]*ActiveGame{}

type ActiveGame struct {
	lastUpdate   time.Time
	lastProcTime time.Duration
	rtt          time.Duration
}

func (self *ActiveGame) Update(move *MoveRequest) {
	self.lastUpdate = time.Now()
	if n, err := strconv.ParseInt(move.You.Latency, 10, 0); err == nil {
		latency := time.Duration(n) * time.Millisecond
		self.rtt = latency - self.lastProcTime
	}
}

func (self *ActiveGame) SetProcTime(procTime time.Duration) {
	self.lastProcTime = procTime
}

func (self *ActiveGame) RoundTripTime() time.Duration {
	return self.rtt
}

func GetGame(move *MoveRequest) *ActiveGame {
	if game, exists := activeGames[move.Game.Id]; exists {
		return game
	}
	timeout := time.Duration(move.Game.Timeout) * time.Millisecond
	game := &ActiveGame{
		lastUpdate:   time.Now(),
		lastProcTime: 0,
		rtt:          min(timeout/2, 100*time.Millisecond),
	}

	activeGames[move.Game.Id] = game
	return game
}

func EndGame(move *MoveRequest) {
	delete(activeGames, move.Game.Id)
}

func PruneGames() time.Time {
	nextTime := time.Now().Add(time.Minute * 10)
	to_delete := make([]string, 0, len(activeGames))
	for key, game := range activeGames {
		expires := game.lastUpdate.Add(time.Minute * 10)
		if time.Now().After(expires) {
			to_delete = append(to_delete, key)
		} else if nextTime.After(expires) {
			nextTime = expires
		}
	}

	for _, key := range to_delete {
		delete(activeGames, key)
	}

	return nextTime
}

func PruneGamesProcess() {
	for {
		deadline := PruneGames()
		time.Sleep(deadline.Sub(time.Now()))
	}
}
