// Demo is a checklist app of the SPEC-01 kit: every component on a card
// that says what to check, with its live state printed at the foot, and
// the key color and the appearance switchable across the top.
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
	"slices"
	"strings"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/sound"
	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// keyColors are the key colors to check the skin in: the kit's black, its
// orange-red, a blue, and the phosphor green of an old terminal, light
// enough that legends turn dark.
var keyColors = []struct {
	name string
	key  theme.KeyColor
}{
	{"Black", theme.Black},
	{"Orange", theme.OrangeRed},
	{"Blue", theme.KeyColor{L: 0.58, C: 0.2, H: 258}},
	{"CRT", theme.KeyColor{L: 0.82, C: 0.25, H: 142}},
}

var configs []*theme.Config

type page struct {
	name  string
	build func()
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
	current  = ui.NewSignal(0)
	keyIndex = ui.NewSignal(0)
	events   = ui.NewSignalFunc([]string(nil), slices.Equal)
)

// logEvent notes what the user did, for the event strip.
func logEvent(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	events.Update(func(prev []string) []string {
		next := make([]string, 0, min(len(prev)+1, 6))
		next = append(next, msg)
		for i := 0; i < len(prev) && len(next) < 6; i++ {
			next = append(next, prev[i])
		}
		return next
	})
}

// isCompact reports whether the window is phone-narrow: one column of cards,
// the header stacked, tighter margins.
func isCompact() bool {
	return ui.Current().Size().Get().Width < 720
}

// margin is the space at each side of the page.
func margin() float32 {
	if isCompact() {
		return 16
	}
	return 28
}

func view() {
	ui.Effect(func() {
		configs[keyIndex.Get()].Apply()
	})
	hw.Root(func() {
		ui.Show(isCompact, compactHeader, header)
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill), s.Gap(20),
				s.Padding(func() s.Edges {
					m := margin()
					return s.Pad(8, m, 40, m)
				}),
			).Children(func() {
				ui.DynamicOn(current.Get, func(i int) {
					pages[i].build()
				})
			})
		})
		eventStrip()
		hw.Toaster()
	})
}

func navItems() []hw.NavItem {
	items := make([]hw.NavItem, len(pages))
	for i, p := range pages {
		items[i] = hw.NavItem{Label: p.name}
	}
	return items
}

func keyColorPicker() {
	names := make([]string, len(keyColors))
	for i, k := range keyColors {
		names[i] = k.name
	}
	first := true
	ui.Watch(keyIndex.Get, func(now, prev int) {
		if first {
			first = false
			return
		}
		if now != prev {
			logEvent("主色 → %s", names[now])
		}
	})
	hw.Segmented("", names, keyIndex)
}

// labeledSwitch is a switch under its label: the kit's Switch, or on a phone
// the switch alone, without OFF and ON printed beside it.
func labeledSwitch(label string, on *ui.Signal[bool], compact bool) ui.Element {
	if !compact {
		return hw.Switch(label, on)
	}
	var sw ui.Element
	ui.Column().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		hw.Label(label)
		sw = hw.SwitchControl(on).Label(label)
	})
	return sw
}

// looks are the appearances to check the skin in.
var looks = []struct {
	name   string
	source mygo.ThemeSource
}{
	{"Auto", mygo.ThemeSystem},
	{"Light", mygo.ThemeLight},
	{"Dark", mygo.ThemeDark},
}

var look = ui.NewSignal(0)

// lookKey steps through the appearances. It sets the app's, which the skin
// follows, for the window's title bar to change with it.
func lookKey() {
	hw.Button(func() string { return looks[look.Get()].name }, hw.ButtonProps{}).
		Label(func() string { return "Appearance: " + looks[look.Get()].name }).
		OnClick(func() {
			next := (look.Peek() + 1) % len(looks)
			look.Set(next)
			mygo.Theme.SetSource(looks[next].source)
			logEvent("外观 → %s", looks[next].name)
		})
}

func soundSwitch(compact bool) {
	on := ui.NewSignal(sound.Enabled())
	labeledSwitch("Sound", on, compact).OnChange(func() {
		v := on.Peek()
		sound.SetEnabled(v)
		logEvent("音效 → %s", yes(v))
	})
}

// hapticsSwitch is shown on a phone, which has them.
func hapticsSwitch(compact bool) {
	on := ui.NewSignal(sound.Haptics())
	labeledSwitch("Haptics", on, compact).OnChange(func() {
		v := on.Peek()
		sound.SetHaptics(v)
		logEvent("震动 → %s", yes(v))
	})
}

func header() {
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(20, 28, 16, 28), s.Gap(14), s.Align(s.Center),
	).Children(func() {
		hw.Navbar(hw.NavbarProps{Model: "SPEC-01", Name: "Demo", Items: navItems(), Current: current})
		ui.Spacer()
		lookKey()
		ui.Column().Style(s.Width(220)).Children(keyColorPicker)
		soundSwitch(false)
	})
}

// compactHeader stacks the header for a phone: the brand with the sound
// switch, the pages in a bar that scrolls sideways, and the key colors.
func compactHeader() {
	ui.Column().Style(s.Width(s.Fill), s.Padding(12, 0, 12, 0), s.Gap(14)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(0, 16), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Text("SPEC-01").Style(
				s.FontSize(20), s.FontWeight(s.Weight(200)), s.SingleLine(true),
				s.TextColor(func() s.Color { return theme.TokensOf().Gray(s.RGB(122, 121, 116), 0.66) }),
			)
			ui.Text("DEMO").Style(s.FontSize(20), s.FontWeight(s.Weight(200)), s.SingleLine(true))
			ui.Spacer()
			ui.Row().Style(s.Gap(16), s.NoShrink(true)).Children(func() {
				hapticsSwitch(true)
				soundSwitch(true)
			})
		})
		// Room around the bar for its shadow, which the scroll would clip.
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Padding(4, 16, 18, 16)).Children(func() {
				hw.Navbar(hw.NavbarProps{Items: navItems(), Current: current})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(0, 16), s.Gap(12), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(keyColorPicker)
			lookKey()
		})
	})
}

func eventStrip() {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(36), s.Gap(18), s.Align(s.Center),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
		s.Padding(func() s.Edges { return s.Pad(0, margin()) }),
		s.Background(func() s.Color { return theme.TokensOf().PanelHi }),
	).Children(func() {
		hw.Caption("事件").Style(s.NoShrink(true))
		ui.Dynamic(func() {
			shown := events.Get()
			if isCompact() && len(shown) > 1 {
				shown = shown[:1] // a phone has room for the latest only
			}
			if len(shown) == 0 {
				ui.Text("操作任意组件，这里会记录它报告的事件").Style(
					s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
				)
				return
			}
			for i, e := range shown {
				t := ui.Text(e).Style(s.SingleLine(true))
				if i > 0 {
					t.Style(s.TextColor(s.Palette.TextMuted))
				}
			}
		})
	})
}

// demo is a card for one component: its name, what to check, the
// component, and its state at the foot.
func demo(name, check string, body func(), state func() string) {
	p := hw.CardProps{Title: name, Description: check}
	if state != nil {
		p.Footer = func() {
			hw.Caption("状态").Style(s.NoShrink(true))
			ui.Text(state).Style(
				s.TextColor(func() s.Color { return theme.TokensOf().KeyInk }),
				s.FontFeatures("tnum"), s.Grow(1), s.Shrink(1), s.MinWidth(0),
			)
		}
	}
	hw.Card(p, body)
}

// grid lays cards out in two columns, or one on a phone.
func grid(children func()) {
	ui.Box().Style(
		s.Columns(func() s.TrackList {
			if isCompact() {
				return s.Repeat(1, s.Fr(1))
			}
			return s.Repeat(2, s.Fr(1))
		}),
		s.Width(s.Fill), s.GapX(20), s.GapY(20), s.Align(s.Start),
	).Children(children)
}

// wide builds body at least minWidth wide, scrolling sideways on a phone
// where it doesn't fit.
func wide(minWidth float32, body func()) {
	ui.Show(isCompact, func() {
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.MinWidth(minWidth), s.Width(s.Fill)).Children(body)
		})
	}, body)
}

func yes(b bool) string {
	if b {
		return "开"
	}
	return "关"
}

func listSignals(xs []*ui.Signal[bool]) string {
	var out []string
	for i, x := range xs {
		if x.Get() {
			out = append(out, fmt.Sprint(i+1))
		}
	}
	if len(out) == 0 {
		return "无"
	}
	return strings.Join(out, ", ")
}

func listSet(set *ui.Set[int], n int) string {
	var out []string
	for i := range n {
		if set.Has(i) {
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
	dark := flag.Bool("dark", false, "take the snapshots in the dark")
	flag.Parse()
	for _, k := range keyColors {
		cfg := theme.NewConfig(k.key)
		if *dark {
			cfg.SetAppearance(theme.Dark)
		}
		configs = append(configs, cfg)
	}
	if *snapshot != "" {
		for i := range pages {
			current.Set(i)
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
		mygo.NewWindow(mygo.WindowOptions{Title: "SPEC-01 Demo", Width: 1280, Height: 860,
			BackgroundColor: "light-dark(#eeeeec, #242423)", Content: ui.View(view)})
	})
	mygo.App.Run()
}
