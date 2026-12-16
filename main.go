package main

import (
	"log/slog"

	"github.com/12urenloop/manualcount-ng/internal/application"
)

func init() {
	// runtime.LockOSThread()
}

func main() {
	app := application.NewApp()
	slog.Info("starting...")
	app.Run()
	slog.Info("ok bye")
}
