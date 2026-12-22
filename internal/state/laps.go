package state

import (
	"time"

	"github.com/12urenloop/manualcount-ng/internal/models"
)

type Laps []models.Lap

func (a *AppState) NewLap(team *models.Team, timestamp time.Time) {
	lap := models.Lap{
		Team:    team,
		Time:    timestamp,
		Deleted: false,
	}
	a.Laps = append(a.Laps, lap)
	team.LastLapTime = &timestamp
}

func (*AppState) DeleteLap(lap *models.Lap) {
	lap.Deleted = true
}

func (*AppState) RestoreLap(lap *models.Lap) {
	lap.Deleted = false
}
