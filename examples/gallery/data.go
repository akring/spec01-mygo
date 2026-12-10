package main

import (
	"time"

	"github.com/akring/spec01-mygo/hw"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type dataState struct {
	page, wheel, side, city, track, slide *ui.Signal[int]
	bold                                  *ui.Signal[bool]
	date                                  *ui.Signal[time.Time]
	split                                 *ui.Signal[float32]
}

var dts = &dataState{
	page: ui.NewSignal(2), wheel: ui.NewSignal(5), side: ui.NewSignal(0),
	city: ui.NewSignal(1), track: ui.NewSignal(1), slide: ui.NewSignal(0),
	bold:  ui.NewSignal(true),
	date:  ui.NewSignal(time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)),
	split: ui.NewSignal(float32(0.4)),
}

var tracks = [][]string{{"alpha.wav", "2 MB", "0:31"}, {"beta.wav", "5 MB", "1:12"}, {"gamma.wav", "1 MB", "0:08"}}

func dataPage() {
	ui.Box().Style(galleryGrid).Children(func() {
		ui.Column().Style(s.Gap(20)).Children(func() {
			hw.Pagination(dts.page, 9)
			hw.PageWheel(dts.wheel, 20)
		})
		ui.Column().Style(s.Gap(20)).Children(func() {
			hw.Toolbar(func() {
				hw.Toggle("B", nil, dts.bold)
				hw.Toggle("I", nil, ui.NewSignal(false))
				hw.ToolbarSeparator()
				hw.Toggle("X", nil, ui.NewSignal(false))
			})
			hw.Navbar(hw.NavbarProps{
				Model: "TM-1", Name: "Timer",
				Items: []hw.NavItem{{Label: "Home", Current: true}, {Label: "Docs"}, {Label: "About"}},
			})
		})
		hw.SideTabs([]string{"One", "Two", "Three"}, dts.side, func(i int) {
			ui.Text([]string{"Panel A", "Panel B", "Panel C"}[i])
		})
		hw.Select("City", []string{"Berlin", "Paris", "Tokyo", "Lima"}, dts.city)
		hw.DateSetter("Date", dts.date)
		hw.ItemList("Tracks", []hw.ListColumn{{Label: "Name"}, {Label: "Size", Width: 60, End: true}, {Label: "Time", Width: 50, End: true}},
			len(tracks), func(r, col int) string { return tracks[r][col] }, dts.track, 0.4)
		ui.Column().Style(s.Gap(20)).Children(func() {
			hw.CodeBlock("TypeScript", "const x = \"hi\"\n// note")
			hw.ScrollArea(150, func() {
				for _, r := range []string{"Row one", "Row two", "Row three", "Row four", "Row five", "Row six"} {
					hw.ScrollRow(r)
				}
			})
		})
		ui.Column().Style(s.Gap(20)).Children(func() {
			hw.Resizable(dts.split, func() { hw.PanelLabel("Left") }, func() { hw.PanelLabel("Right") })
			hw.Carousel(3, dts.slide, func(i int) { hw.SlideText([]string{"Slide A", "Slide B", "Slide C"}[i]) })
		})
	})
}
