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
	"slices"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type state struct {
	loop, shuffle *ui.Signal[bool]
	wifi, sound   *ui.Signal[bool]
	mode, tab     *ui.Signal[int]
	name          *ui.Signal[string]
	volume        *ui.Signal[float64]
}

var (
	cfg = theme.Default()
	app = &state{
		loop: ui.NewSignal(false), shuffle: ui.NewSignal(true),
		wifi: ui.NewSignal(false), sound: ui.NewSignal(true),
		mode: ui.NewSignal(0), tab: ui.NewSignal(0),
		name: ui.NewSignal("Studio monitor"), volume: ui.NewSignal(40.0),
	}
)

var pageNames = []string{"core", "display", "controls", "data", "overlays", "device"}

var pages = map[string]func(){
	"core": corePage, "display": displayPage, "controls": controlsPage,
	"data": dataPage, "overlays": overlaysPage, "device": devicePage,
}

// window is true in a window, where a navigation bar switches pages; a
// snapshot shows one page alone.
var window bool

var pageIdx = ui.NewSignal(0)

var galleryGrid = s.Of(
	s.Columns(s.Repeat(2, s.Fr(1))),
	s.Width(s.Fill), s.Align(s.Start), s.GapX(48), s.GapY(32), s.Padding(24),
)

func view() {
	cfg.Apply()
	hw.Root(func() {
		if !window {
			pages[pageNames[pageIdx.Peek()]]()
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24, 0, 24)).Children(func() {
			items := make([]hw.NavItem, len(pageNames))
			for i, n := range pageNames {
				items[i] = hw.NavItem{Label: n}
			}
			hw.Navbar(hw.NavbarProps{Model: "SPEC-01", Name: "MyGo", Items: items, Current: pageIdx})
		})
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.DynamicOn(pageIdx.Get, func(i int) {
				pages[pageNames[i]]()
			})
		})
	})
}

func corePage() {
	ui.Box().Style(galleryGrid).Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			hw.Button("Cancel", hw.ButtonProps{})
			hw.Button("Save", hw.ButtonProps{Tone: hw.Primary})
			hw.Button("", hw.ButtonProps{Round: true})
		})
		ui.Row().Style(s.Gap(16)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() { hw.Checkbox("Loop", app.loop) })
			ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() { hw.Checkbox("Shuffle", app.shuffle) })
		})

		ui.Column().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			hw.Switch("Wi-Fi", app.wifi)
			hw.Switch("Sound", app.sound)
		})
		hw.Segmented("Mode", []string{"Auto", "Manual", "Off"}, app.mode)

		ui.Column().Style(s.Gap(16)).Children(func() {
			hw.TextField("Name", app.name)
			hw.Meter("Level", 0.62)
		})
		ui.Column().Style(s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				hw.Badge("Neutral", hw.Neutral)
				hw.Badge("Info", hw.Info)
				hw.Badge("Success", hw.Success)
				hw.Badge("Danger", hw.Alarm)
			})
			hw.Separator()
		})

		hw.Tabs([]string{"Overview", "Usage", "Rules"}, app.tab, func(i int) {
			ui.Text([]string{"Panel content goes here.", "Usage page.", "Rules page."}[i])
		})
		hw.Card(hw.CardProps{Title: "Storage", Description: "Local disk usage",
			Footer: func() { ui.Text("Footer") }}, func() {
			ui.Text("Card body text.")
		})

		hw.Lcd(hw.LcdProps{Tag: "Focus"}, func() { hw.LcdDigits("25:00", "") })
		hw.BarGraph([]float32{.2, .5, .8, 1, .6, .35, .7, .1}, 18)

		hw.Slider("Volume", app.volume, hw.SliderProps{Max: 100})
	})
}

func main() {
	snapshot := flag.String("snapshot", "", "write a PNG of the gallery and exit")
	orange := flag.Bool("orange", false, "use the orange-red key color")
	dark := flag.Bool("dark", false, "show the dark body whatever the system's appearance")
	page := flag.String("page", "core", "the page to show: core, display, controls, data, overlays, device")
	flag.Parse()
	if i := slices.Index(pageNames, *page); i >= 0 {
		pageIdx.Set(i)
	}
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
