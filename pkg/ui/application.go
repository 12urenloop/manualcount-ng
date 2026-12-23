package ui

import (
	_ "embed"
	"time"
	"unsafe"

	igbackend "github.com/AllenDang/cimgui-go/backend"
	"github.com/AllenDang/cimgui-go/backend/glfwbackend"
	"github.com/AllenDang/cimgui-go/imgui"
)

type Application struct {
	Title             string
	FontSize          float32
	TargetFps         uint
	backend           igbackend.Backend[glfwbackend.GLFWWindowFlags]
	lastFrameTime     int64
	lastFrameDuration int
	initted           bool
}

//go:embed font-light.ttf
var fontData []byte

func (a *Application) Init() error {
	// glfwbackend.ForceX11()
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
			io.SetBackendFlags(imgui.BackendFlagsRendererHasTextures)
			io.SetIniFilename("")

			// load embedded font, see https://github.com/AllenDang/cimgui-go/issues/303
			fontptr := unsafe.Pointer(&fontData[0])
			fontlen := int32(len(fontData))

			fontCfg := imgui.NewFontConfig()
			fontCfg.SetFontDataOwnedByAtlas(false)
			fontCfg.SetFontData(uintptr(fontptr))
			fontCfg.SetFontDataSize(fontlen)
			io.Fonts().AddFont(fontCfg)

			runInit = false
		}

		a.lastFrameDuration = int(time.Now().UnixMicro() - a.lastFrameTime)
		a.lastFrameTime = time.Now().UnixMicro()

		a.backend.SetTargetFPS(a.TargetFps)
		a.backend.SetWindowTitle(a.Title)
		imgui.CurrentStyle().SetFontSizeBase(a.FontSize)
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

func (a *Application) Fps() int {
	return 1_000_000 / a.lastFrameDuration
}
