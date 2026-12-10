package main

import (
	"github.com/akring/spec01-mygo/hw"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type controlsState struct {
	look, speed, effort *ui.Signal[int]
	gain, tone, mix     *ui.Signal[float64]
}

var cs = &controlsState{
	look: ui.NewSignal(1), speed: ui.NewSignal(0), effort: ui.NewSignal(1),
	gain: ui.NewSignal(60.0), tone: ui.NewSignal(20.0), mix: ui.NewSignal(50.0),
}

func controlsPage() {
	ui.Box().Style(galleryGrid, s.GapY(40)).Children(func() {
		ui.Column().Style(s.Gap(16)).Children(func() {
			ui.Box().Style(s.Width(200)).Children(func() {
				hw.ButtonGroup([]hw.RockerPart{
					{Label: "Previous", Icon: hw.IconChevronLeft},
					{Label: "Next", Icon: hw.IconChevronRight},
				}, false, false, nil)
			})
			hw.ButtonGroup([]hw.RockerPart{
				{Label: "Up", Icon: hw.IconPlus},
				{Label: "Down", Icon: hw.IconMinus},
			}, true, true, nil)
		})
		ui.Column().Style(s.Gap(24)).Children(func() {
			hw.SlideSwitch("Look", []string{"Warm", "Neutral", "Cool"}, cs.look, false)
			hw.SlideSwitch("Speed", []string{"Fast", "Mid", "Slow"}, cs.speed, true)
		})
		ui.Row().Style(s.Gap(16)).Children(func() {
			hw.Knob("Gain", cs.gain)
			hw.Knob("Tone", cs.tone)
			hw.Knob("Mix", cs.mix)
		})
		hw.ModeDial("Effort", []string{"Low", "Med", "High"}, cs.effort, 0)
		hw.DPad("Navigate", nil)
	})
}
