package state

import (
	"github.com/12urenloop/manualcount-ng/internal/models"
)

func (a *AppState) GetTeamById(id int8) *models.Team {
	for i := range a.Teams {
		if a.Teams[i].Id == id {
			return &a.Teams[i]
		}
	}
	return nil
}
