package gui

import (
	"math/rand/v2"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/state"
	ig "github.com/AllenDang/cimgui-go/imgui"
)

func HandleKeyboard(state *state.AppState) {
	teamsAmount := len(state.Teams)

	if ig.IsKeyChordPressed(ig.KeyChord(ig.KeyA)) {
		team := rand.IntN(teamsAmount)
		state.NewLap(&state.Teams[team], time.Now())
	}
}
