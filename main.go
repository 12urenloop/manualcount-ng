package main

import (
	"log/slog"
	"os"

	"charm.land/log/v2"

	"github.com/12urenloop/manualcount-ng/internal/application"
)

func init() {
	// runtime.LockOSThread()
}

func main() {
	logger := log.NewWithOptions(os.Stderr, log.Options{
		ReportTimestamp: true,
		ReportCaller:    true,
	})
	slog.SetDefault(slog.New(logger))

	app := application.NewApp()
	slog.Info("starting...")
	app.Run()
	slog.Info("ok bye")
}
