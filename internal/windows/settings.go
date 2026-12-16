package windows

import (
	"fmt"
	"time"

	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/pkg/ui"
	"github.com/AllenDang/cimgui-go/imgui"
)

func SettingsWindow(settings *state.Settings) ui.Window {
	return ui.Window{
		Title: "settings",
		DisplayTitle: func() string {
			variant := (time.Now().UnixMilli() / 80) % 4
			var spinner string
			switch variant {
			case 0:
				spinner = "|"
			case 1:
				spinner = "/"
			case 2:
				spinner = "-"
			case 3:
				spinner = `\`
			}
			return fmt.Sprintf("settings %s", spinner)
		},
		Open: false,
		RenderContent: func() {
			imgui.Checkbox("show demo window", &settings.ShowDemoWindow)
		}}
}
