package windows

import (
	"fmt"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/models"
	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/pkg/ui"
	ig "github.com/AllenDang/cimgui-go/imgui"
)

func Teams(settings *state.Settings, teams *models.Teams) ui.Window {
	return ui.Window{
		Title:   "teams",
		NoClose: true,
		Flags:   ig.WindowFlagsNoMove,
		RenderContent: func() {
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

				for i, team := range teams.Teams {
					ig.TableNextRow()
					ig.TableSetColumnIndex(0)
					ig.Text(fmt.Sprintf("%d", team.Id))
					ig.TableSetColumnIndex(1)
					ig.Text("A")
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
		},
	}
}

func Log(laps *models.Laps) ui.Window {
	return ui.Window{
		Title:   "log",
		NoClose: true,
		Flags:   ig.WindowFlagsNoMove,
		RenderContent: func() {
			renderLog(laps)
		},
	}
}

func renderLog(laps *models.Laps) {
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

		for i := range laps.Laps {
			lap := laps.Laps[i]
			ig.TableNextRow()
			if i+1 == len(laps.Laps) && !(ig.IsWindowHoveredV(ig.HoveredFlagsAllowWhenBlockedByActiveItem)) {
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
			ig.SelectableBoolV(fmt.Sprintf("##%d", lap.Time.UnixMilli()), false, ig.SelectableFlagsSpanAllColumns|ig.SelectableFlagsAllowOverlap, ig.NewVec2(0, 0))
			ig.SameLine()
			if ig.IsItemHoveredV(ig.HoveredFlagsAllowWhenBlockedByActiveItem) {
				buttonText := "delete"
				if lap.Deleted {
					buttonText = "restore"
				}
				if ig.SmallButton(buttonText) {
					laps.Laps[i].Deleted = !lap.Deleted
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
