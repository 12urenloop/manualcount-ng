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
			tableFlags := ig.TableFlagsSizingStretchProp |
				ig.TableFlagsRowBg |
				ig.TableFlagsBordersOuter |
				ig.TableFlagsBordersInnerV
			if ig.BeginTableV("teams", 5, tableFlags, ig.NewVec2(-1, 0), -1) {
				ig.TableSetupScrollFreeze(0, 1)
				ig.TableSetupColumnV("num", ig.TableColumnFlagsNone, .3, ig.IDStr("num"))
				ig.TableSetupColumn("key")
				ig.TableSetupColumn("name")
				ig.TableSetupColumn("lap time")
				ig.TableSetupColumn("last lap")
				ig.TableHeadersRow()

				for i, team := range []string{"blandina", "vgk", "zeus", "antilopen", "wetenschappen"} {
					ig.TableNextRow()
					ig.TableSetColumnIndex(0)
					ig.Text(fmt.Sprintf("%d", i))
					ig.TableSetColumnIndex(1)
					ig.Text("a")
					ig.TableSetColumnIndex(2)
					ig.Text(team)
					ig.TableSetColumnIndex(3)
					ig.Text("00:00")
					ig.TableSetColumnIndex(4)
					ig.Text("00:00:00")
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
			tableFlags := ig.TableFlagsSizingStretchProp |
				ig.TableFlagsRowBg |
				ig.TableFlagsBordersOuter |
				ig.TableFlagsBordersInnerV |
				ig.TableFlagsScrollY
			if ig.BeginTableV("teams", 3, tableFlags, ig.NewVec2(-1, 0), -1) {
				ig.TableSetupScrollFreeze(0, 1)
				ig.TableSetupColumnV("num", ig.TableColumnFlagsNone, .3, ig.IDStr("num"))
				ig.TableSetupColumn("name")
				ig.TableSetupColumn("time")
				ig.TableHeadersRow()

				for range 50 {
					for i, team := range []string{"blandina", "vgk", "zeus", "blandina", "wetenschappen", "antilopen", "zeus", "vgk", "wetenschappen"} {
						ig.TableNextRow()
						ig.TableSetColumnIndex(0)
						ig.Text(fmt.Sprintf("%d", i))
						ig.TableSetColumnIndex(1)
						ig.Text(team)
						ig.TableSetColumnIndex(2)
						ig.Text("00:00:00")
					}
				}
				ig.EndTable()
			}
		},
	}
}
