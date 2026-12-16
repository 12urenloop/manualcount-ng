package ui

import (
	"fmt"

	"github.com/AllenDang/cimgui-go/imgui"
)

type Window struct {
	Title         string
	DisplayTitle  func() string
	Open          bool
	RenderContent func()
}

func (w *Window) Render() {
	var title string
	if w.DisplayTitle != nil {
		title = fmt.Sprintf("%s###%s", w.DisplayTitle(), w.Title)
	} else {
		title = w.Title
	}

	if !w.Open {
		return
	}
	if imgui.BeginV(title, &w.Open, imgui.WindowFlagsNone) {
		w.RenderContent()
		imgui.End()
	}
}
