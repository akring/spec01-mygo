package main

import (
	"github.com/akring/spec01-mygo/hw"
	"github.com/egoist/mygo/ui"
)

type displayState struct {
	notes, code   string
	copies        float64
	align, plan   int
	open          []bool
	details, bold bool
}

var ds = &displayState{copies: 12, code: "42", open: []bool{true}}

func displayPage(c *ui.Context) {
	ui.Grid(c).Columns(2).FillWidth().AlignItems(ui.Start).GapX(48).GapY(32).Padding(24).Children(func() {
		ui.Column(c).Gap(16).Children(func() {
			hw.Alert(c, hw.Info, "Update ready", "Version 2.1 installs on restart.")
			hw.Alert(c, hw.Alarm, "Disk full", "Free some space to keep recording.")
			hw.Alert(c, hw.Neutral, "Note", "Neutral tone.")
		})
		ui.Column(c).Gap(16).Children(func() {
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				hw.Avatar(c, "Ada Lovelace", hw.Medium)
				hw.Avatar(c, "Lin", hw.Small)
				hw.Avatar(c, "Grace Hopper", hw.Large)
			})
			hw.Breadcrumb(c, []string{"Home", "Projects", "Spec"})
			hw.Skeleton(c, 3)
		})
		ui.Column(c).Gap(16).Children(func() {
			hw.Fieldset(c, "Output", func() { hw.Caption(c, "body here") })
			hw.Feed(c, []hw.FeedItem{{Who: "Ada", What: "pushed to main", When: "2m"}, {Who: "Lin", What: "opened a review", When: "1h"}})
		})
		hw.Display(c, "Preview", 16.0/10, func() { ui.Text(c, "screen").Padding(8) })
		ui.Column(c).Gap(16).Children(func() {
			hw.TextArea(c, "Notes", &ds.notes, "Write something")
			hw.Stepper(c, "Copies", &ds.copies, 0, 999, 1)
			hw.OTP(c, "Code", &ds.code, 6)
		})
		ui.Column(c).Gap(16).Children(func() {
			hw.ToggleGroup(c, []hw.ToggleOption{{Label: "Left", Icon: hw.IconAlignLeft}, {Label: "Center", Icon: hw.IconAlignCenter}, {Label: "Right", Icon: hw.IconAlignRight}}, &ds.align)
			hw.RadioGroup(c, "Plan", []string{"Free", "Pro", "Team"}, &ds.plan)
		})
		hw.Accordion(c, []hw.AccordionItem{
			{Label: "General", Body: func() { ui.Text(c, "Panel body text for the first section.") }},
			{Label: "Advanced", Body: func() { ui.Text(c, "More settings.") }},
		}, &ds.open)
		hw.Collapsible(c, "Details", &ds.details, func() { ui.Text(c, "Hidden details.") })
	})
}
