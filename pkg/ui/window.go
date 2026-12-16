package ui

import (
	"fmt"

	"github.com/AllenDang/cimgui-go/imgui"
)

type Window struct {
	Title         string
	DisplayTitle  func() string
	Open          bool
	NoClose       bool
	Flags         imgui.WindowFlags
	RenderContent func()
}

func (w *Window) Render() {
	title := w.Title
	if w.DisplayTitle != nil {
		title = fmt.Sprintf("%s###%s", w.DisplayTitle(), w.Title)
	}

	if !(w.NoClose || w.Open) {
		return
	}
	var open *bool
	if !w.NoClose {
		open = &w.Open
	}
	if imgui.BeginV(title, open, w.Flags) {
		w.RenderContent()
	}
	imgui.End()
}
