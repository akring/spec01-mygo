package main

import (
	"github.com/akring/spec01-mygo/hw"
	"github.com/egoist/mygo/ui"
)

type controlsState struct {
	look, speed, effort int
	gain, tone, mix     float64
}

var cs = &controlsState{look: 1, effort: 1, gain: 60, tone: 20, mix: 50}

func controlsPage(c *ui.Context) {
	ui.Grid(c).Columns(2).FillWidth().AlignItems(ui.Start).GapX(48).GapY(40).Padding(24).Children(func() {
		ui.Column(c).Gap(16).Children(func() {
			ui.Box(c).Width(200).Children(func() {
				hw.ButtonGroup(c, []hw.RockerPart{{Label: "Previous", Icon: hw.IconChevronLeft}, {Label: "Next", Icon: hw.IconChevronRight}}, false, false)
			})
			hw.ButtonGroup(c, []hw.RockerPart{{Label: "Up", Icon: hw.IconPlus}, {Label: "Down", Icon: hw.IconMinus}}, true, true)
		})
		ui.Column(c).Gap(24).Children(func() {
			hw.SlideSwitch(c, "Look", []string{"Warm", "Neutral", "Cool"}, &cs.look, false)
			hw.SlideSwitch(c, "Speed", []string{"Fast", "Mid", "Slow"}, &cs.speed, true)
		})
		ui.Row(c).Gap(16).Children(func() {
			hw.Knob(c, "Gain", &cs.gain)
			hw.Knob(c, "Tone", &cs.tone)
			hw.Knob(c, "Mix", &cs.mix)
		})
		hw.ModeDial(c, "Effort", []string{"Low", "Med", "High"}, &cs.effort, 0)
		hw.DPad(c, "Navigate")
	})
}
