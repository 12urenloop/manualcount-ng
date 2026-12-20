package models

import (
	"math/rand/v2"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/types"
)

type Laps struct {
	Laps []types.Lap
}

func LapsExample(teams *Teams) *Laps {
	laps := &Laps{}
	teamsAmount := len(teams.Teams)

	go func() {
		for {
			delay := rand.IntN(500) + 200
			team := rand.IntN(teamsAmount)
			lap := types.Lap{
				Team:    &teams.Teams[team],
				Time:    time.Now(),
				Deleted: false,
			}
			time.Sleep(time.Duration(delay) * time.Millisecond)
			laps.Laps = append(laps.Laps, lap)
		}
	}()

	return laps
}
