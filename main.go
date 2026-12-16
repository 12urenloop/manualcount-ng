package main

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/internal/windows"
	"github.com/12urenloop/manualcount-ng/pkg/ui"
	"github.com/AllenDang/cimgui-go/imgui"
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
	imgui.ClearSizeCallbackPool()

	application.FontSize = float32(settings.FontSize)

	dockspaceId := imgui.IDStr("root dockspace")
	viewport := imgui.MainViewport()

	dockIdLeft := imgui.ID(200)
	dockIdRight := imgui.ID(300)
	dockIdMain := dockspaceId

	if !dockBuilt {
		slog.Info("starting dock building")
		imgui.InternalDockBuilderAddNodeV(dockspaceId, imgui.DockNodeFlagsNone)
		imgui.InternalDockBuilderSetNodeSize(dockspaceId, viewport.Size())
		imgui.InternalDockBuilderSplitNode(dockIdMain, imgui.DirLeft, .5, &dockIdLeft, &dockIdMain)
		imgui.InternalDockBuilderSplitNode(dockIdMain, imgui.DirRight, .5, &dockIdRight, &dockIdMain)
		imgui.InternalDockBuilderDockWindow("teams", dockIdLeft)
		imgui.InternalDockBuilderDockWindow("log", dockIdRight)
		imgui.InternalDockBuilderFinish(dockspaceId)

		dockBuilt = true
	}

	dockFlags := imgui.DockNodeFlagsNoDockingOverCentralNode |
		imgui.DockNodeFlagsNoDockingSplit

	imgui.DockSpaceOverViewportV(dockspaceId, viewport, dockFlags, imgui.NewWindowClass())

	if imgui.BeginMainMenuBar() {
		if imgui.BeginMenu("file") {
			imgui.MenuItemBoolPtr("show demo window", "", &settings.ShowDemoWindow)
			imgui.EndMenu()
		}
		if imgui.BeginMenu("options") {
			imgui.MenuItemBoolPtr("settings...", "", &settingsWindow.Open)
			imgui.MenuItemBoolPtr("style editor...", "", &styleEditorWindow.Open)
			if imgui.MenuItemBool("reset layout") {
				dockBuilt = false
			}
			imgui.EndMenu()
		}
	}
	imgui.EndMainMenuBar()

	if imgui.InternalBeginViewportSideBar("statusbar", viewport, imgui.DirDown, 30, imgui.WindowFlagsNone) {
		imgui.Text(fmt.Sprintf("time: %s", time.Now().Format(time.DateTime)))
		imgui.SameLine()
		imgui.Text(fmt.Sprintf("| %d fps", application.Fps()))
		imgui.End()
	}

	if settings.ShowDemoWindow {
		imgui.ShowDemoWindowV(&settings.ShowDemoWindow)
	}

	teamsWindow.Render()
	logWindow.Render()
	settingsWindow.Render()
	styleEditorWindow.Render()
}
