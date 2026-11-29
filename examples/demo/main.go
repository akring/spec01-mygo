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

// compact is set while the window is phone-narrow: one column of cards,
// the header stacked, tighter margins.
var compact bool

// margin is the space at each side of the page.
func margin() float32 {
	if compact {
		return 16
	}
	return 28
}

func view(c *ui.Context) {
	w, _ := c.Size()
	compact = w < 720
	configs[keyIndex].Apply(c)
	hw.Root(c, func() {
		if compact {
			compactHeader(c)
		} else {
			header(c)
		}
		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(8, margin(), 40, margin()).Gap(20).Children(func() {
				pages[current].build(c)
			})
		})
		eventStrip(c)
		hw.Toaster(c)
	})
}

func navItems() []hw.NavItem {
	items := make([]hw.NavItem, len(pages))
	for i, p := range pages {
		items[i] = hw.NavItem{Label: p.name, Current: i == current}
	}
	return items
}

func keyColorPicker(c *ui.Context) {
	names := make([]string, len(keyColors))
	for i, k := range keyColors {
		names[i] = k.name
	}
	old := keyIndex
	hw.Segmented(c, "", names, &keyIndex)
	if keyIndex != old {
		logEvent("主色 → %s", names[keyIndex])
	}
}

// labeledSwitch is a switch under its label: the kit's Switch, or on a phone
// the switch alone, without OFF and ON printed beside it.
func labeledSwitch(c *ui.Context, label string, on *bool) ui.Element {
	if !compact {
		return hw.Switch(c, label, on)
	}
	var sw ui.Element
	ui.Column(c).AlignItems(ui.Center).Gap(8).Children(func() {
		hw.Label(c, label)
		sw = hw.SwitchControl(c, on).Label(label)
	})
	return sw
}

func soundSwitch(c *ui.Context) {
	on := sound.Enabled()
	if labeledSwitch(c, "Sound", &on).Changed() {
		sound.SetEnabled(on)
		logEvent("音效 → %s", yes(on))
	}
}

// hapticsSwitch is shown on a phone, which has them.
func hapticsSwitch(c *ui.Context) {
	on := sound.Haptics()
	if labeledSwitch(c, "Haptics", &on).Changed() {
		sound.SetHaptics(on)
		logEvent("震动 → %s", yes(on))
	}
}

func header(c *ui.Context) {
	ui.Row(c).FillWidth().Padding(20, 28, 16, 28).Gap(20).AlignItems(ui.Center).Children(func() {
		if i := hw.Navbar(c, hw.NavbarProps{Model: "SPEC-01", Name: "Demo", Items: navItems()}); i >= 0 {
			current = i
		}
		ui.Spacer(c)
		ui.Column(c).Width(300).Children(func() { keyColorPicker(c) })
		soundSwitch(c)
	})
}

// compactHeader stacks the header for a phone: the brand with the sound
// switch, the pages in a bar that scrolls sideways, and the key colors.
func compactHeader(c *ui.Context) {
	ui.Column(c).FillWidth().Padding(12, 0, 12, 0).Gap(14).Children(func() {
		ui.Row(c).FillWidth().Padding(0, margin()).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "SPEC-01").FontSize(20).FontWeight(200).TextColor(ui.RGB(122, 121, 116)).SingleLine()
			ui.Text(c, "DEMO").FontSize(20).FontWeight(200).SingleLine()
			ui.Spacer(c)
			ui.Row(c).Gap(16).Shrink(0).Children(func() {
				hapticsSwitch(c)
				soundSwitch(c)
			})
		})
		// Room around the bar for its shadow, which the scroll would clip.
		ui.ScrollHorizontal(c).FillWidth().Children(func() {
			ui.Row(c).Padding(4, margin(), 18, margin()).Children(func() {
				if i := hw.Navbar(c, hw.NavbarProps{Items: navItems()}); i >= 0 {
					current = i
				}
			})
		})
		ui.Column(c).FillWidth().Padding(0, margin()).Children(func() { keyColorPicker(c) })
	})
}

func eventStrip(c *ui.Context) {
	tk := theme.TokensOf(c)
	shown := events
	if compact && len(shown) > 1 {
		shown = shown[:1] // a phone has room for the latest only
	}
	ui.Row(c).FillWidth().Height(36).Padding(0, margin()).Gap(18).AlignItems(ui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(tk.Hair).Background(tk.PanelHi).Children(func() {
		hw.Caption(c, "事件").Shrink(0)
		if len(shown) == 0 {
			ui.Text(c, "操作任意组件，这里会记录它报告的事件").TextColor(tk.Dim).SingleLine()
		}
		for i, e := range shown {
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
			hw.Caption(c, "状态").Shrink(0)
			ui.Text(c, state()).TextColor(theme.TokensOf(c).KeyInk).FontFeatures("tnum").Grow(1).Shrink(1).MinWidth(0)
		}
	}
	hw.Card(c, p, body)
}

// grid lays cards out in two columns, or one on a phone.
func grid(c *ui.Context, children func()) {
	cols := 2
	if compact {
		cols = 1
	}
	ui.Grid(c).Columns(cols).FillWidth().GapX(20).GapY(20).AlignItems(ui.Start).Children(children)
}

// wide builds body at least minWidth wide, scrolling sideways on a phone
// where it doesn't fit.
func wide(c *ui.Context, minWidth float32, body func()) {
	if !compact {
		body()
		return
	}
	ui.ScrollHorizontal(c).FillWidth().Children(func() {
		ui.Column(c).MinWidth(minWidth).FillWidth().Children(body)
	})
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
	width := flag.Int("width", 1280, "the width of the snapshots, as 402 for a phone")
	height := flag.Int("height", 1400, "the height of the snapshots")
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
			if err := png.Encode(f, ui.Render(view, *width, *height, 1)); err != nil {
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
