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
	lastSize      imgui.Vec2
	wasDocked     bool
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

		// restore window size when undocking
		if w.wasDocked && !imgui.IsWindowDocked() {
			imgui.SetWindowSizeVec2(w.lastSize)
		}
		if !imgui.IsWindowDocked() {
			w.lastSize = imgui.WindowSize()
		}
		w.wasDocked = imgui.IsWindowDocked()
	}
	imgui.End()
}
