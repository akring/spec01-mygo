// Gallery shows every component of the kit. Run it, or write a snapshot:
//
//	go run ./examples/gallery
//	go run ./examples/gallery -snapshot gallery.png
//	go run ./examples/gallery -orange
//	go run ./examples/gallery -dark
package main

import (
	"flag"
	"image/png"
	"log"
	"os"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type state struct {
	loop, shuffle bool
	wifi, sound   bool
	mode, tab     int
	name          string
	volume        float64
}

var (
	cfg = theme.Default()
	app = &state{shuffle: true, sound: true, name: "Studio monitor", volume: 40}
)

var pageNames = []string{"core", "display", "controls", "data", "overlays", "device"}

var pages = map[string]func(c *ui.Context){"core": corePage, "display": displayPage, "controls": controlsPage,
	"data": dataPage, "overlays": overlaysPage, "device": devicePage}

// window is true in a window, where a navigation bar switches pages; a
// snapshot shows one page alone.
var window bool

var page = "core"

func view(c *ui.Context) {
	cfg.Apply(c)
	hw.Root(c, func() {
		if !window {
			pages[page](c)
			return
		}
		ui.Column(c).FillWidth().Padding(20, 24, 0, 24).Children(func() {
			items := make([]hw.NavItem, len(pageNames))
			for i, n := range pageNames {
				items[i] = hw.NavItem{Label: n, Current: n == page}
			}
			if i := hw.Navbar(c, hw.NavbarProps{Model: "SPEC-01", Name: "MyGo", Items: items}); i >= 0 {
				page = pageNames[i]
			}
		})
		ui.Scroll(c).Grow(1).FillWidth().Children(func() { pages[page](c) })
	})
}

func corePage(c *ui.Context) {
	{
		ui.Grid(c).Columns(2).FillWidth().AlignItems(ui.Start).GapX(48).GapY(32).Padding(24).Children(func() {
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				hw.Button(c, "Cancel", hw.ButtonProps{})
				hw.Button(c, "Save", hw.ButtonProps{Tone: hw.Primary})
				hw.Button(c, "", hw.ButtonProps{Round: true})
			})
			ui.Row(c).Gap(16).Children(func() {
				ui.Column(c).Grow(1).Basis(0).Children(func() { hw.Checkbox(c, "Loop", &app.loop) })
				ui.Column(c).Grow(1).Basis(0).Children(func() { hw.Checkbox(c, "Shuffle", &app.shuffle) })
			})

			ui.Column(c).Gap(16).AlignItems(ui.Center).Children(func() {
				hw.Switch(c, "Wi-Fi", &app.wifi)
				hw.Switch(c, "Sound", &app.sound)
			})
			hw.Segmented(c, "Mode", []string{"Auto", "Manual", "Off"}, &app.mode)

			ui.Column(c).Gap(16).Children(func() {
				hw.TextField(c, "Name", &app.name)
				hw.Meter(c, "Level", 0.62)
			})
			ui.Column(c).Gap(16).Children(func() {
				ui.Row(c).Gap(8).Children(func() {
					hw.Badge(c, "Neutral", hw.Neutral)
					hw.Badge(c, "Info", hw.Info)
					hw.Badge(c, "Success", hw.Success)
					hw.Badge(c, "Danger", hw.Alarm)
				})
				hw.Separator(c)
			})

			hw.Tabs(c, []string{"Overview", "Usage", "Rules"}, &app.tab, func(i int) {
				ui.Text(c, []string{"Panel content goes here.", "Usage page.", "Rules page."}[i])
			})
			hw.Card(c, hw.CardProps{Title: "Storage", Description: "Local disk usage",
				Footer: func() { ui.Text(c, "Footer") }}, func() {
				ui.Text(c, "Card body text.")
			})

			hw.Lcd(c, hw.LcdProps{Tag: "Focus"}, func() { hw.LcdDigits(c, "25:00", "") })
			hw.BarGraph(c, []float32{.2, .5, .8, 1, .6, .35, .7, .1}, 18)

			hw.Slider(c, "Volume", &app.volume, hw.SliderProps{Max: 100})
		})
	}
}

func main() {
	snapshot := flag.String("snapshot", "", "write a PNG of the gallery and exit")
	orange := flag.Bool("orange", false, "use the orange-red key color")
	dark := flag.Bool("dark", false, "show the dark body whatever the system's appearance")
	flag.StringVar(&page, "page", page, "the page to show: core, display, controls, data, overlays, device")
	flag.Parse()
	if *orange {
		cfg = theme.NewConfig(theme.OrangeRed)
	}
	if *dark {
		cfg.SetAppearance(theme.Dark)
	}
	if *snapshot != "" {
		theme.RegisterFonts()
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, ui.Render(view, 820, 1000, 2)); err != nil {
			log.Fatal(err)
		}
		return
	}
	window = true
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "SPEC-01", Width: 820, Height: 1000,
			BackgroundColor: "light-dark(#eeeeec, #242423)", Content: ui.View(view)})
	})
	mygo.App.Run()
}
