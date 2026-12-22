package state

import "github.com/AllenDang/cimgui-go/imgui"

type Settings struct {
	ShowDemoWindow bool
	FontSize       int32
	KeyMap         map[imgui.Key]int8
}
