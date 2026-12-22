package gui

import (
	"log/slog"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/state"
	ig "github.com/AllenDang/cimgui-go/imgui"
)

func HandleKeyboard(state *state.AppState) {
	for key, teamId := range state.Settings.KeyMap {
		if ig.IsKeyChordPressed(ig.KeyChord(key)) {
			team := state.GetTeamById(teamId)
			if team == nil {
				slog.Error("tried to find team with id that doesn't exist:", "id", teamId)
				return
			}
			state.NewLap(team, time.Now())
		}
	}
}
