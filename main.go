package main

import (
	"fmt"

	"github.com/AllenDang/cimgui-go/backend"
	"github.com/AllenDang/cimgui-go/backend/sdlbackend"
	"github.com/AllenDang/cimgui-go/imgui"
)

// var back backend.Backend[glfwbackend.GLFWWindowFlags]
var back backend.Backend[sdlbackend.SDLWindowFlags]
var showDemoWindow bool

func init() {
	// runtime.LockOSThread()
}

func main() {
	fmt.Println("starting...")

	showDemoWindow = true

	// back, _ = backend.CreateBackend(glfwbackend.NewGLFWBackend())
	back, _ = backend.CreateBackend(sdlbackend.NewSDLBackend())
	back.CreateWindow("manualcount-ng", 1200, 900)
	back.Run(Loop)

	io := imgui.CurrentIO()
	io.SetConfigFlags(imgui.ConfigFlagsDockingEnable)
}

func Loop() {
	imgui.ClearSizeCallbackPool()
	if showDemoWindow {
		imgui.ShowDemoWindowV(&showDemoWindow)
	}

	if imgui.Begin("main window") {
		imgui.Checkbox("show demo window", &showDemoWindow)
		imgui.DockSpaceOverViewport()
		imgui.End()
	}
}
