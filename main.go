package main

import (
	"fmt"
	"log/slog"

	"github.com/AllenDang/cimgui-go/backend"
	"github.com/AllenDang/cimgui-go/backend/glfwbackend"
	"github.com/AllenDang/cimgui-go/imgui"
)

var back backend.Backend[glfwbackend.GLFWWindowFlags]

// var back backend.Backend[sdlbackend.SDLWindowFlags]
var showDemoWindow bool

func init() {
	// runtime.LockOSThread()
}

func main() {
	fmt.Println("starting...")

	showDemoWindow = false

	back, _ = backend.CreateBackend(glfwbackend.NewGLFWBackend())
	// back, _ = backend.CreateBackend(sdlbackend.NewSDLBackend())
	back.CreateWindow("manualcount-ng", 1200, 900)
	back.SetTargetFPS(120)
	back.Run(Loop)

	io := imgui.CurrentIO()
	io.SetConfigFlags(imgui.ConfigFlagsDockingEnable)
	io.SetIniFilename("")
}

var dockBuilt bool = false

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
		imgui.InternalDockBuilderSplitNode(dockIdMain, imgui.DirLeft, .3, &dockIdLeft, &dockIdMain)
		imgui.InternalDockBuilderSplitNode(dockIdMain, imgui.DirRight, .3, &dockIdRight, &dockIdMain)
		imgui.InternalDockBuilderDockWindow("teams", dockIdLeft)
		imgui.InternalDockBuilderDockWindow("log", dockIdRight)
		imgui.InternalDockBuilderFinish(dockspaceId)

		dockBuilt = true
	}

	dockFlags := imgui.DockNodeFlagsNoDockingOverCentralNode |
		imgui.DockNodeFlagsNoDockingSplit

	imgui.DockSpaceOverViewportV(dockspaceId, viewport, dockFlags, imgui.NewWindowClass())

	if showDemoWindow {
		imgui.ShowDemoWindowV(&showDemoWindow)
	}

	// imgui.SetNextWindowDockIDV(dockIdLeft, imgui.CondAppearing)
	if imgui.BeginV("teams", new(true), imgui.WindowFlagsNoMove) {
		imgui.Checkbox("show demo window", &showDemoWindow)
	}
	imgui.End()

	// imgui.SetNextWindowDockIDV(dockIdMain, imgui.CondAppearing)
	if imgui.BeginV("log", new(true), imgui.WindowFlagsNone) {
		imgui.BulletText("team 1")
		imgui.BulletText("team 2")
		imgui.BulletText("team 3")
	}
	imgui.End()
}
