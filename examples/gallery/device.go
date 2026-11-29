package main

import (
	"fmt"

	"github.com/akring/spec01-mygo/hw"
	"github.com/egoist/mygo/ui"
)

type timerState struct {
	mode        int
	loop, chime bool
	minutes     float64
	running     bool
}

var tms = &timerState{minutes: 25, chime: true}

// devicePage builds a timer instrument from the kit's parts, as the kit's
// TM-1 demo device.
func devicePage(c *ui.Context) {
	ui.Column(c).FillWidth().Padding(40).AlignItems(ui.Center).Children(func() {
		hw.Device(c, hw.DeviceProps{Model: "TM-1", Name: "Timer", Width: 420, Off: !tms.running}, func() {
			hw.Lcd(c, hw.LcdProps{Tag: []string{"Focus", "Break", "Long"}[tms.mode], Size: hw.Large}, func() {
				hw.LcdDigits(c, fmt.Sprintf("%02.0f:00", tms.minutes), "")
			})
			ui.Row(c).FillWidth().Gap(16).AlignItems(ui.End).Children(func() {
				ui.Column(c).Grow(1).Children(func() {
					hw.SlideSwitch(c, "Mode", []string{"Focus", "Break", "Long"}, &tms.mode, false)
				})
				hw.Knob(c, "Minutes", &tms.minutes)
			})
			ui.Row(c).FillWidth().Gap(10).Children(func() {
				ui.Column(c).Grow(1).Basis(0).Children(func() { hw.Checkbox(c, "Loop", &tms.loop) })
				ui.Column(c).Grow(1).Basis(0).Children(func() { hw.Checkbox(c, "Chime", &tms.chime) })
			})
			ui.Row(c).FillWidth().Gap(10).Children(func() {
				if hw.Button(c, "Reset", hw.ButtonProps{}).Grow(1).Basis(0).Clicked() {
					tms.minutes, tms.running = 25, false
				}
				label := "Start"
				if tms.running {
					label = "Pause"
				}
				if hw.Button(c, label, hw.ButtonProps{Tone: hw.Primary}).Grow(1).Basis(0).Clicked() {
					tms.running = !tms.running
				}
			})
		})
	})
}
