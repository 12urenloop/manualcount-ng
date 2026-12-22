package state

import (
	"math/rand/v2"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/models"
)

type AppState struct {
	Teams    []models.Team
	Laps     []models.Lap
	Settings *Settings
}

func (a *AppState) Main() {
	a.Teams = []models.Team{
		{Id: 1, Name: "Hilok"},
		{Id: 2, Name: "VTK"},
		{Id: 3, Name: "VLK"},
		{Id: 4, Name: "VGK"},
		{Id: 5, Name: "VEK + Moeder Lies"},
		{Id: 6, Name: "Wetenschappen"},
		{Id: 7, Name: "Hermes + Politeia"},
		{Id: 8, Name: "VRG"},
		{Id: 9, Name: "Blandina + Lombro"},
		{Id: 11, Name: "VPPK"},
		{Id: 12, Name: "LILA + VDK"},
		{Id: 13, Name: "HILOK Ladies"},
		{Id: 14, Name: "Antilopen"},
		{Id: 15, Name: "HK"},
		{Id: 16, Name: "SK Ghendt"},
	}

	teamsAmount := len(a.Teams)

	go func() {
		for {
			delay := rand.IntN(500) + 200
			team := rand.IntN(teamsAmount)
			lap := models.Lap{
				Team:    &a.Teams[team],
				Time:    time.Now(),
				Deleted: false,
			}
			time.Sleep(time.Duration(delay) * time.Millisecond)
			a.Laps = append(a.Laps, lap)
		}
	}()
}
