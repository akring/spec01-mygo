package main

import (
	"fmt"

	"github.com/akring/spec01-mygo/hw"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type timerState struct {
	mode        *ui.Signal[int]
	loop, chime *ui.Signal[bool]
	minutes     *ui.Signal[float64]
	running     *ui.Signal[bool]
}

var tms = &timerState{
	mode:    ui.NewSignal(0),
	loop:    ui.NewSignal(false),
	chime:   ui.NewSignal(true),
	minutes: ui.NewSignal(25.0),
	running: ui.NewSignal(false),
}

// devicePage builds a timer instrument from the kit's parts, as the kit's
// TM-1 demo device.
func devicePage() {
	ui.Column().Style(s.Width(s.Fill), s.Padding(40), s.Align(s.Center)).Children(func() {
		hw.Device(hw.DeviceProps{
			Model: "TM-1", Name: "Timer", Width: 420,
			OffFunc: func() bool { return !tms.running.Get() },
		}, func() {
			hw.Lcd(hw.LcdProps{
				TagFunc: func() string { return []string{"Focus", "Break", "Long"}[tms.mode.Get()] },
				Size:    hw.Large,
			}, func() {
				hw.LcdDigits(func() string { return fmt.Sprintf("%02.0f:00", tms.minutes.Get()) }, "")
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.End)).Children(func() {
				ui.Column().Style(s.Grow(1)).Children(func() {
					hw.SlideSwitch("Mode", []string{"Focus", "Break", "Long"}, tms.mode, false)
				})
				hw.Knob("Minutes", tms.minutes)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() { hw.Checkbox("Loop", tms.loop) })
				ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() { hw.Checkbox("Chime", tms.chime) })
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
				hw.Button("Reset", hw.ButtonProps{}).Style(s.Grow(1), s.Basis(0)).OnClick(func() {
					tms.minutes.Set(25)
					tms.running.Set(false)
				})
				hw.Button(func() string {
					if tms.running.Get() {
						return "Pause"
					}
					return "Start"
				}, hw.ButtonProps{Tone: hw.Primary}).Style(s.Grow(1), s.Basis(0)).OnClick(func() {
					tms.running.Set(!tms.running.Peek())
				})
			})
		})
	})
}
