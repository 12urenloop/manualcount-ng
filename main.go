package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/internal/windows"
	"github.com/12urenloop/manualcount-ng/pkg/ui"
	ig "github.com/AllenDang/cimgui-go/imgui"
)

func init() {
	// runtime.LockOSThread()
}

func main() {
	fmt.Println("starting...")

	app := ui.Application{
		Title:     "manualcount-ng",
		TargetFps: 120,
		FontSize:  16,
	}
	app.Init()
	app.Run(Loop)
}

var dockBuilt bool = false

var settings = state.Settings{
	ShowDemoWindow: false,
	FontSize:       16,
}

var teamsWindow = windows.Teams(&settings)
var logWindow = windows.Log()
var settingsWindow = windows.Settings(&settings)
var styleEditorWindow = windows.StyleEditor()

func Loop(application *ui.Application) {
	ig.ClearSizeCallbackPool()

	application.FontSize = float32(settings.FontSize)

	dockspaceId := ig.IDStr("root dockspace")
	viewport := ig.MainViewport()

	dockIdLeft := ig.ID(200)
	dockIdRight := ig.ID(300)
	dockIdMain := dockspaceId

	if !dockBuilt {
		slog.Info("starting dock building")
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
