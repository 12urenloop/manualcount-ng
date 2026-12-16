package windows

import (
	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/pkg/ui"
	"github.com/AllenDang/cimgui-go/imgui"
)

func Teams(settings *state.Settings) ui.Window {
	return ui.Window{
		Title:   "teams",
		NoClose: true,
		Flags:   imgui.WindowFlagsNoMove,
		RenderContent: func() {
			imgui.Checkbox("show demo window", &settings.ShowDemoWindow)
		},
	}
}

func Log() ui.Window {
	return ui.Window{
		Title:   "log",
		NoClose: true,
		Flags:   imgui.WindowFlagsNoMove,
		RenderContent: func() {
			imgui.BulletText("team 1")
			imgui.BulletText("team 2")
			imgui.BulletText("team 3")
		},
	}
}
