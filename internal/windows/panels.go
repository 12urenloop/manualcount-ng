package windows

import (
	"fmt"

	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/pkg/ui"
	ig "github.com/AllenDang/cimgui-go/imgui"
)

func Teams(settings *state.Settings) ui.Window {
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

				for i, team := range []string{"blandina", "vgk", "zeus", "antilopen", "wetenschappen"} {
					ig.TableNextRow()
					ig.TableSetColumnIndex(0)
					ig.Text(fmt.Sprintf("%d", i))
					ig.TableSetColumnIndex(1)
					ig.Text("A")
					ig.TableSetColumnIndex(2)
					ig.Text(team + "  ")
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

func Log() ui.Window {
	return ui.Window{
		Title:   "log",
		NoClose: true,
		Flags:   ig.WindowFlagsNoMove,
		RenderContent: func() {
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

				for j := range 50 {
					for i, team := range []string{"blandina", "vgk", "zeus", "blandina", "wetenschappen", "antilopen", "zeus", "vgk", "wetenschappen"} {
						ig.TableNextRow()
						if j == 49 && !(ig.IsWindowHoveredV(ig.HoveredFlagsAllowWhenBlockedByActiveItem)) {
							ig.SetScrollHereY()
						}
						ig.TableSetColumnIndex(0)
						ig.Text(fmt.Sprintf("%d", i))
						ig.TableSetColumnIndex(1)
						ig.Text(team + "  ")
						ig.TableSetColumnIndex(2)
						ig.Text("00:00:00")
						ig.TableSetColumnIndex(3)
						ig.SelectableBoolV(fmt.Sprintf("##%d", 10*j+i), false, ig.SelectableFlagsSpanAllColumns|ig.SelectableFlagsAllowOverlap, ig.NewVec2(0, 0))
						if ig.IsItemHoveredV(ig.HoveredFlagsAllowWhenBlockedByActiveItem) {
							ig.SameLine()
							ig.SmallButton("delete")
						}
					}
				}
				ig.EndTable()
			}
		},
	}
}
