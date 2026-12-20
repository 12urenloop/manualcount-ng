package windows

import (
	"fmt"
	"os"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/models"
	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/pkg/ui"
	ig "github.com/AllenDang/cimgui-go/imgui"
)

func Main(settings *state.Settings) func(*ui.Application) {
	teamsModel := models.TeamsExample()
	lapsModel := models.LapsExample(&teamsModel)

	dockBuilt := false
	teamsWindow := Teams(settings, &teamsModel)
	logWindow := Log(lapsModel)
	settingsWindow := Settings(settings)
	styleEditorWindow := StyleEditor()

	return func(application *ui.Application) {
		ig.ClearSizeCallbackPool()

		application.FontSize = float32(settings.FontSize)

		dockspaceId := ig.IDStr("root dockspace")
		viewport := ig.MainViewport()

		dockIdLeft := ig.ID(200)
		dockIdRight := ig.ID(300)
		dockIdMain := dockspaceId

		if !dockBuilt {
			ig.InternalDockBuilderAddNodeV(dockspaceId, ig.DockNodeFlagsNone)
			ig.InternalDockBuilderSetNodeSize(dockspaceId, viewport.Size())
			ig.InternalDockBuilderSplitNode(dockIdMain, ig.DirLeft, .5, &dockIdLeft, &dockIdMain)
			ig.InternalDockBuilderSplitNode(dockIdMain, ig.DirRight, .5, &dockIdRight, &dockIdMain)
			ig.InternalDockBuilderDockWindow("teams", dockIdLeft)
			ig.InternalDockBuilderDockWindow("log", dockIdRight)
			ig.InternalDockBuilderFinish(dockspaceId)

			dockBuilt = true
		}

		dockFlags := ig.DockNodeFlagsNoDockingOverCentralNode |
			ig.DockNodeFlagsNoDockingSplit

		ig.DockSpaceOverViewportV(dockspaceId, viewport, dockFlags, ig.NewWindowClass())

		if ig.BeginMainMenuBar() {
			if ig.BeginMenu("file") {
				ig.MenuItemBoolPtr("show demo window", "", &settings.ShowDemoWindow)
				if ig.InternalMenuItemEx("close", "x") {
					os.Exit(0)
				}
				ig.EndMenu()
			}
			if ig.BeginMenu("options") {
				ig.MenuItemBoolPtr("settings...", "", &settingsWindow.Open)
				ig.MenuItemBoolPtr("style editor...", "", &styleEditorWindow.Open)
				if ig.MenuItemBool("reset layout") {
					dockBuilt = false
				}
				ig.EndMenu()
			}
		}
		ig.EndMainMenuBar()

		if ig.InternalBeginViewportSideBar("statusbar", viewport, ig.DirDown, 30, ig.WindowFlagsNone) {
			ig.Text(fmt.Sprintf("time: %s", time.Now().Format(time.DateTime)))
			ig.SameLine()
			ig.Text(fmt.Sprintf("| %d fps", application.Fps()))
			ig.End()
		}

		if settings.ShowDemoWindow {
			ig.ShowDemoWindowV(&settings.ShowDemoWindow)
		}

		teamsWindow.Render()
		logWindow.Render()
		settingsWindow.Render()
		styleEditorWindow.Render()
	}
}
