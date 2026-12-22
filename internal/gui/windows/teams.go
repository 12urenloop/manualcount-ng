package windows

import (
	"fmt"
	"time"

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
				{
					t := team.TimeSinceLastLap()
					if t == nil {
						ig.Text("--:--.-")
					} else {
						ig.Text(fmt.Sprintf("%02d:%02d.%01d", int(t.Minutes()), int(t.Seconds())%60, int(t.Milliseconds()/100)%10))
					}
				}
				ig.TableSetColumnIndex(4)
				{
					t := team.LastLapTime
					if t == nil {
						ig.Text("--:--:--")
					} else {
						ig.Text(team.LastLapTime.Format(time.TimeOnly))
					}
				}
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
