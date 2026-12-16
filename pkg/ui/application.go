package ui

import (
	igbackend "github.com/AllenDang/cimgui-go/backend"
	"github.com/AllenDang/cimgui-go/backend/glfwbackend"
	"github.com/AllenDang/cimgui-go/imgui"
)

type Application struct {
	Title     string
	TargetFps uint
	backend   igbackend.Backend[glfwbackend.GLFWWindowFlags]
	initted   bool
}

func (a *Application) Init() error {
	backend, err := igbackend.CreateBackend(glfwbackend.NewGLFWBackend())
	if err != nil {
		return err
	}
	a.backend = backend

	a.backend.CreateWindow(a.Title, 1200, 900)
	a.backend.SetTargetFPS(a.TargetFps)

	runInit := true
	a.backend.SetBeforeRenderHook(func() {
		if runInit {
			io := imgui.CurrentIO()
			io.SetConfigFlags(imgui.ConfigFlagsDockingEnable)
			io.SetIniFilename("")
			runInit = false
		}

		a.backend.SetTargetFPS(a.TargetFps)
		a.backend.SetWindowTitle(a.Title)
	})
	a.initted = true
	return nil
}

func (a *Application) Run(render func(*Application)) {
	if !a.initted {
		panic("Application.Run() called before Application.Init()!")
	}
	a.backend.Run(func() { render(a) })
}
