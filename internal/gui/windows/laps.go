package windows

import (
	"fmt"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/pkg/ui"
	ig "github.com/AllenDang/cimgui-go/imgui"
)

func Laps(state *state.AppState) ui.Window {
	render := func() {
		tableFlags := ig.TableFlagsSizingFixedFit |
			ig.TableFlagsRowBg |
			ig.TableFlagsBordersOuter |
			ig.TableFlagsScrollY
		if ig.BeginTableV("teams", 4, tableFlags, ig.NewVec2(-1, 0), -1) {
			ig.TableSetupScrollFreeze(0, 1)
			ig.TableSetupColumn("num ")
			ig.TableSetupColumn("name ")
			ig.TableSetupColumn("time ")
			ig.TableSetupColumn("actions")
			ig.TableHeadersRow()

			for i := range state.Laps {
				lap := state.Laps[i]
				ig.TableNextRow()
				if i+1 == len(state.Laps) && !(ig.IsWindowHoveredV(ig.HoveredFlagsAllowWhenBlockedByActiveItem)) {
					ig.SetScrollHereY()
				}

				ig.BeginDisabledV(lap.Deleted)

				ig.TableSetColumnIndex(0)
				ig.Text(fmt.Sprintf("%d", lap.Team.Id))
				ig.TableSetColumnIndex(1)
				ig.Text(lap.Team.Name + "  ")
				ig.TableSetColumnIndex(2)
				ig.Text(lap.Time.Format(time.TimeOnly))

				ig.EndDisabled()

				ig.TableSetColumnIndex(3)
				ig.SelectableBoolV(
					fmt.Sprintf("##%d", lap.Time.UnixMilli()),
					false,
					ig.SelectableFlagsSpanAllColumns|ig.SelectableFlagsAllowOverlap|ig.SelectableFlagsDisabled,
					ig.NewVec2(0, 0),
				)
				ig.SameLine()
				if ig.IsItemHoveredV(ig.HoveredFlagsAllowWhenBlockedByActiveItem | ig.HoveredFlagsAllowWhenDisabled) {
					buttonText := "delete"
					action := state.DeleteLap
					if lap.Deleted {
						buttonText = "restore"
						action = state.RestoreLap
					}
					if ig.SmallButton(buttonText) {
						action(&state.Laps[i])
					}
				} else {
					if lap.Deleted {
						ig.Text("[deleted]")
					}
				}
			}
			ig.EndTable()
		}
	}

	return ui.Window{
		Title:         "log",
		NoClose:       true,
		Flags:         ig.WindowFlagsNoMove,
		RenderContent: render,
	}
}
