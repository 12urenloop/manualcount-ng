package windows

import (
	"fmt"

	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/pkg/ui"
	"github.com/12urenloop/manualcount-ng/pkg/utils"
	ig "github.com/AllenDang/cimgui-go/imgui"
)

func Teams(state *state.AppState) ui.Window {
	render := func() {
		teamKeys := utils.MapReverse(state.Settings.KeyMap)

		tableFlags := ig.TableFlagsSizingFixedFit |
			ig.TableFlagsRowBg |
			ig.TableFlagsBordersOuter
		if ig.BeginTableV("teams", 6, tableFlags, ig.NewVec2(-1, 0), -1) {
			ig.TableSetupScrollFreeze(0, 1)
			ig.TableSetupColumn("num ")
			ig.TableSetupColumn("key ")
			ig.TableSetupColumn("team name ")
			ig.TableSetupColumn("lap time ")
			ig.TableSetupColumn("last lap ")
			ig.TableSetupColumn("laps")
			ig.TableHeadersRow()

			for i, team := range state.Teams {
				ig.TableNextRow()
				ig.TableSetColumnIndex(0)
				ig.Text(fmt.Sprintf("%d", team.Id))
				ig.TableSetColumnIndex(1)
				ig.Text(ig.KeyName(teamKeys[team.Id]))
				ig.TableSetColumnIndex(2)
				ig.Text(team.Name + "  ")
				ig.TableSetColumnIndex(3)
				ig.Text("00:00")
				ig.TableSetColumnIndex(4)
				ig.Text("00:00:00")
				ig.TableSetColumnIndex(5)
				ig.Text(fmt.Sprintf("%d", 30-i/2))
			}
			ig.EndTable()
		}
	}

	return ui.Window{
		Title:         "teams",
		NoClose:       true,
		Flags:         ig.WindowFlagsNoMove,
		RenderContent: render,
	}
}
