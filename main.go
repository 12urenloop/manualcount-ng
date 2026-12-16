package main

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/internal/windows"
	"github.com/AllenDang/cimgui-go/backend"
	"github.com/AllenDang/cimgui-go/backend/glfwbackend"
	"github.com/AllenDang/cimgui-go/imgui"
)

var back backend.Backend[glfwbackend.GLFWWindowFlags]

func init() {
	// runtime.LockOSThread()
}

func main() {
	fmt.Println("starting...")

	back, _ = backend.CreateBackend(glfwbackend.NewGLFWBackend())
	back.CreateWindow("manualcount-ng", 1200, 900)
	back.SetTargetFPS(120)
	back.Run(Loop)

	io := imgui.CurrentIO()
	io.SetConfigFlags(imgui.ConfigFlagsDockingEnable)
	io.SetIniFilename("")
}

var dockBuilt bool = false

var settings = state.Settings{
	ShowDemoWindow: false,
}

var settingsWindow = windows.SettingsWindow(&settings)

func Loop() {
	imgui.ClearSizeCallbackPool()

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
		imgui.MenuItemBoolPtr("settings", "", &settingsWindow.Open)
	}
	imgui.EndMainMenuBar()

	imgui.InternalBeginViewportSideBar("statusbar", viewport, imgui.DirDown, 30, imgui.WindowFlagsNone)
	imgui.Text(fmt.Sprintf("time: %s", time.Now().Format(time.DateTime)))
	imgui.End()

	if settings.ShowDemoWindow {
		imgui.ShowDemoWindowV(&settings.ShowDemoWindow)
	}

	if imgui.BeginV("teams", new(true), imgui.WindowFlagsNoMove) {
		imgui.Checkbox("show demo window", &settings.ShowDemoWindow)
	}
	imgui.End()

	if imgui.BeginV("log", new(true), imgui.WindowFlagsNoMove) {
		imgui.BulletText("team 1")
		imgui.BulletText("team 2")
		imgui.BulletText("team 3")
	}
	imgui.End()

	settingsWindow.Render()
}
