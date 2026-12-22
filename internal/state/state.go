package state

import (
	"github.com/12urenloop/manualcount-ng/internal/models"
	ig "github.com/AllenDang/cimgui-go/imgui"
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

	a.Settings.KeyMap = map[ig.Key]int8{
		ig.KeyQ: 1,
		ig.KeyW: 2,
		ig.KeyE: 3,
		ig.KeyR: 4,
		ig.KeyT: 5,
		ig.KeyY: 6,
		ig.KeyU: 7,
		ig.KeyI: 8,
		ig.KeyO: 9,
		ig.KeyP: 11,
		ig.KeyA: 12,
		ig.KeyS: 13,
		ig.KeyD: 14,
		ig.KeyF: 15,
		ig.KeyG: 16,
	}
}
