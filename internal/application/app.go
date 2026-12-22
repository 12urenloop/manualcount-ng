package application

import (
	"log/slog"
	"os"

	"github.com/12urenloop/manualcount-ng/internal/gui"
	"github.com/12urenloop/manualcount-ng/internal/state"
	"github.com/12urenloop/manualcount-ng/pkg/ui"
)

type App struct {
	Ui    ui.Application
	State state.AppState
}

func NewApp() App {
	return App{
		Ui: ui.Application{
			Title:     "manualcount-ng",
			TargetFps: 120,
		},
		State: state.AppState{
			Settings: &state.Settings{
				FontSize: 24,
			},
		},
	}
}

func (a *App) Run() {
	if err := a.Ui.Init(); err != nil {
		slog.Error("app failed to start:", "err", err)
		os.Exit(1)
	}

	a.State.Main()
	a.Ui.Run(gui.MainRenderLoop(&a.State))
}
