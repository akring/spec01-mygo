package main

import (
	"time"

	"github.com/akring/spec01-mygo/hw"
	"github.com/egoist/mygo/ui"
)

type dataState struct {
	page, wheel, side, city, track, slide int
	bold                                  bool
	date                                  time.Time
	split                                 float32
}

var dts = &dataState{page: 2, wheel: 5, city: 1, track: 1, bold: true,
	date: time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC), split: 0.4}

var tracks = [][]string{{"alpha.wav", "2 MB", "0:31"}, {"beta.wav", "5 MB", "1:12"}, {"gamma.wav", "1 MB", "0:08"}}

func dataPage(c *ui.Context) {
	ui.Grid(c).Columns(2).FillWidth().AlignItems(ui.Start).GapX(48).GapY(32).Padding(24).Children(func() {
		ui.Column(c).Gap(20).Children(func() {
			hw.Pagination(c, &dts.page, 9)
			hw.PageWheel(c, &dts.wheel, 20)
		})
		ui.Column(c).Gap(20).Children(func() {
			hw.Toolbar(c, func() {
				hw.Toggle(c, "B", nil, &dts.bold)
				off := false
				hw.Toggle(c, "I", nil, &off)
				hw.ToolbarSeparator(c)
				hw.Toggle(c, "X", nil, &off)
			})
			hw.Navbar(c, hw.NavbarProps{Model: "TM-1", Name: "Timer", Items: []hw.NavItem{{Label: "Home", Current: true}, {Label: "Docs"}, {Label: "About"}}})
		})
		hw.SideTabs(c, []string{"One", "Two", "Three"}, &dts.side, func(i int) {
			ui.Text(c, []string{"Panel A", "Panel B", "Panel C"}[i])
		})
		hw.Select(c, "City", []string{"Berlin", "Paris", "Tokyo", "Lima"}, &dts.city)
		hw.DateSetter(c, "Date", &dts.date)
		hw.ItemList(c, "Tracks", []hw.ListColumn{{Label: "Name"}, {Label: "Size", Width: 60, End: true}, {Label: "Time", Width: 50, End: true}},
			len(tracks), func(r, col int) string { return tracks[r][col] }, &dts.track, 0.4)
		ui.Column(c).Gap(20).Children(func() {
			hw.CodeBlock(c, "TypeScript", "const x = \"hi\"\n// note")
			hw.ScrollArea(c, 150, func() {
				for _, r := range []string{"Row one", "Row two", "Row three", "Row four", "Row five", "Row six"} {
					hw.ScrollRow(c, r)
				}
			})
		})
		ui.Column(c).Gap(20).Children(func() {
			hw.Resizable(c, &dts.split, func() { hw.PanelLabel(c, "Left") }, func() { hw.PanelLabel(c, "Right") })
			hw.Carousel(c, 3, &dts.slide, func(i int) { hw.SlideText(c, []string{"Slide A", "Slide B", "Slide C"}[i]) })
		})
	})
}
