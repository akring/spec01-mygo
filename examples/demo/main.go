// Demo is a checklist app of the SPEC-01 kit: every component on a card
// that says what to check, with its live state printed at the foot, and
// the key color switchable across the top.
//
//	go run ./examples/demo
//	go tool mygo build examples/demo   # a .app in examples/demo/build
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"strings"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/sound"
	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// keyColors are the key colors to check the skin in: the kit's black, its
// orange-red, a blue, and a yellow light enough that legends turn dark.
var keyColors = []struct {
	name string
	key  theme.KeyColor
}{
	{"Black", theme.Black},
	{"Orange", theme.OrangeRed},
	{"Blue", theme.KeyColor{L: 0.58, C: 0.2, H: 258}},
	{"Yellow", theme.KeyColor{L: 0.88, C: 0.17, H: 95}},
}

var configs []*theme.Config

type page struct {
	name  string
	build func(c *ui.Context)
}

var pages []page

func init() {
	pages = []page{
		{"按键", keysPage},
		{"选择", choicePage},
		{"数值", valuesPage},
		{"输入", inputPage},
		{"屏幕", screensPage},
		{"版式", layoutPage},
		{"导航", navPage},
		{"浮层", overlayPage},
		{"数据", dataPage},
		{"设备", devicePage},
	}
}

var (
	current  int
	keyIndex int
	events   []string // the latest things done, newest first
)

// logEvent notes what the user did, for the event strip.
func logEvent(format string, args ...any) {
	events = append([]string{fmt.Sprintf(format, args...)}, events...)
	if len(events) > 6 {
		events = events[:6]
	}
}

func view(c *ui.Context) {
	configs[keyIndex].Apply(c)
	hw.Root(c, func() {
		header(c)
		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(8, 28, 40, 28).Gap(20).Children(func() {
				pages[current].build(c)
			})
		})
		eventStrip(c)
		hw.Toaster(c)
	})
}

func header(c *ui.Context) {
	ui.Row(c).FillWidth().Padding(20, 28, 16, 28).Gap(20).AlignItems(ui.Center).Children(func() {
		items := make([]hw.NavItem, len(pages))
		for i, p := range pages {
			items[i] = hw.NavItem{Label: p.name, Current: i == current}
		}
		if i := hw.Navbar(c, hw.NavbarProps{Model: "SPEC-01", Name: "Demo", Items: items}); i >= 0 {
			current = i
		}
		ui.Spacer(c)
		ui.Column(c).Width(300).Children(func() {
			names := make([]string, len(keyColors))
			for i, k := range keyColors {
				names[i] = k.name
			}
			old := keyIndex
			hw.Segmented(c, "", names, &keyIndex)
			if keyIndex != old {
				logEvent("主色 → %s", names[keyIndex])
			}
		})
		on := sound.Enabled()
		if hw.Switch(c, "Sound", &on).Changed() {
			sound.SetEnabled(on)
			logEvent("音效 → %s", yes(on))
		}
	})
}

func eventStrip(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Row(c).FillWidth().Height(36).Padding(0, 28).Gap(18).AlignItems(ui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(tk.Hair).Background(tk.PanelHi).Children(func() {
		hw.Caption(c, "事件")
		if len(events) == 0 {
			ui.Text(c, "操作任意组件，这里会记录它报告的事件").TextColor(tk.Dim)
		}
		for i, e := range events {
			t := ui.Text(c, e).SingleLine()
			if i > 0 {
				t.TextColor(tk.Dim)
			}
		}
	})
}

// demo is a card for one component: its name, what to check, the
// component, and its state at the foot.
func demo(c *ui.Context, name, check string, body func(), state func() string) {
	p := hw.CardProps{Title: name, Description: check}
	if state != nil {
		p.Footer = func() {
			hw.Caption(c, "状态")
			ui.Text(c, state()).TextColor(theme.TokensOf(c).KeyInk).FontFeatures("tnum")
		}
	}
	hw.Card(c, p, body)
}

// grid lays cards out in two columns.
func grid(c *ui.Context, children func()) {
	ui.Grid(c).Columns(2).FillWidth().GapX(20).GapY(20).AlignItems(ui.Start).Children(children)
}

func section(c *ui.Context, title string) {
	hw.Fieldset(c, title, func() {})
}

func yes(b bool) string {
	if b {
		return "开"
	}
	return "关"
}

func list(xs []bool) string {
	var out []string
	for i, x := range xs {
		if x {
			out = append(out, fmt.Sprint(i+1))
		}
	}
	if len(out) == 0 {
		return "无"
	}
	return strings.Join(out, ", ")
}

func main() {
	snapshot := flag.String("snapshot", "", "write a PNG of each page with this prefix and exit")
	flag.Parse()
	for _, k := range keyColors {
		configs = append(configs, theme.NewConfig(k.key))
	}
	if *snapshot != "" {
		for i := range pages {
			current = i
			f, err := os.Create(fmt.Sprintf("%s-%02d.png", *snapshot, i))
			if err != nil {
				log.Fatal(err)
			}
			if err := png.Encode(f, ui.Render(view, 1280, 1400, 1)); err != nil {
				log.Fatal(err)
			}
			f.Close()
		}
		return
	}
	mygo.App.SetName("SPEC-01 Demo")
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "SPEC-01 Demo", Width: 1280, Height: 860, Content: ui.View(view)})
	})
	mygo.App.Run()
}
