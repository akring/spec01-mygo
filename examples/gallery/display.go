package main

import (
	"github.com/akring/spec01-mygo/hw"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type displayState struct {
	notes, code *ui.Signal[string]
	copies      *ui.Signal[float64]
	align, plan *ui.Signal[int]
	open        []*ui.Signal[bool]
	details     *ui.Signal[bool]
}

var ds = &displayState{
	notes: ui.NewSignal(""), code: ui.NewSignal("42"),
	copies:  ui.NewSignal(12.0),
	align:   ui.NewSignal(0), plan: ui.NewSignal(0),
	open:    []*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(false)},
	details: ui.NewSignal(false),
}

func displayPage() {
	ui.Box().Style(galleryGrid).Children(func() {
		ui.Column().Style(s.Gap(16)).Children(func() {
			hw.Alert(hw.Info, "Update ready", "Version 2.1 installs on restart.")
			hw.Alert(hw.Alarm, "Disk full", "Free some space to keep recording.")
			hw.Alert(hw.Neutral, "Note", "Neutral tone.")
		})
		ui.Column().Style(s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				hw.Avatar("Ada Lovelace", hw.Medium)
				hw.Avatar("Lin", hw.Small)
				hw.Avatar("Grace Hopper", hw.Large)
			})
			hw.Breadcrumb([]string{"Home", "Projects", "Spec"}, nil)
			hw.Skeleton(3)
		})
		ui.Column().Style(s.Gap(16)).Children(func() {
			hw.Fieldset("Output", func() { hw.Caption("body here") })
			hw.Feed([]hw.FeedItem{{Who: "Ada", What: "pushed to main", When: "2m"}, {Who: "Lin", What: "opened a review", When: "1h"}})
		})
		hw.Display("Preview", 16.0/10, func() { ui.Text("screen").Style(s.Padding(8)) })
		ui.Column().Style(s.Gap(16)).Children(func() {
			hw.TextArea("Notes", ds.notes, "Write something")
			hw.Stepper("Copies", ds.copies, 0, 999, 1)
			hw.OTP("Code", ds.code, 6)
		})
		ui.Column().Style(s.Gap(16)).Children(func() {
			hw.ToggleGroup([]hw.ToggleOption{
				{Label: "Left", Icon: hw.IconAlignLeft},
				{Label: "Center", Icon: hw.IconAlignCenter},
				{Label: "Right", Icon: hw.IconAlignRight},
			}, ds.align)
			hw.RadioGroup("Plan", []string{"Free", "Pro", "Team"}, ds.plan)
		})
		hw.Accordion([]hw.AccordionItem{
			{Label: "General", Open: ds.open[0], Body: func() { ui.Text("Panel body text for the first section.") }},
			{Label: "Advanced", Open: ds.open[1], Body: func() { ui.Text("More settings.") }},
		})
		hw.Collapsible("Details", ds.details, func() { ui.Text("Hidden details.") })
	})
}
