package hw

import (
	"fmt"
	"math"
	"strings"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Pagination is a row of small page keys with previous and next keys and
// ellipses, the current page a key in the key color. page counts from 1.
// It returns whether the page changed.
func Pagination(c *ui.Context, page *int, count int) bool {
	tk := theme.TokensOf(c)
	changed := false
	goTo := func(p int) {
		p = max(1, min(count, p))
		if p != *page {
			*page, changed = p, true
		}
	}
	key := func(label string, icon *ui.SVG, name string, current bool, disabled bool, to int) {
		b := ui.ButtonBase(c).Label(name).Disabled(disabled).Size(30, 30).Radius(10).Center().
			Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace)
		down := keyDown(c, b)
		if b.Clicked() {
			tick()
		}
		if current {
			colorKey(b, tk, tk.KeyFace, tk.KeyShade(-0.03), tk.KeyShade(0.06), tk.KeyEdge, down).TextColor(tk.OnKey)
			b.Current(ui.CurrentPage)
		} else {
			lightKey(b, tk, down).TextColor(tk.Ink)
		}
		b.Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(12, 12)
			} else {
				printed(ui.Text(c, label), 10)
			}
		})
		if b.Clicked() {
			goTo(to)
		}
	}
	ui.Row(c).Gap(4).AlignItems(ui.Center).Role(ui.RoleNavigation).Label("Pages").Children(func() {
		key("", IconChevronLeft, "Previous page", false, *page <= 1, *page-1)
		last := 0
		for _, p := range pageItems(*page, count) {
			if p-last > 1 {
				ui.Text(c, "…").Width(20).TextAlign(ui.Center).TextColor(tk.Dim)
			}
			key(fmt.Sprint(p), nil, fmt.Sprintf("Page %d", p), p == *page, false, p)
			last = p
		}
		key("", IconChevronRight, "Next page", false, *page >= count, *page+1)
	})
	return changed
}

// pageItems lists the pages a Pagination shows: the first and last, and
// those around page.
func pageItems(page, count int) []int {
	var out []int
	for p := 1; p <= count; p++ {
		if p == 1 || p == count || (p >= page-1 && p <= page+1) {
			out = append(out, p)
		}
	}
	return out
}

// PageWheel is pagination as a thumb wheel: page numbers on a drum turned
// by dragging across it or with the arrow keys, between round previous
// and next keys. page counts from 1. It returns whether the page changed.
func PageWheel(c *ui.Context, page *int, count int) bool {
	tk := theme.TokensOf(c)
	old := *page
	ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Center).Children(func() {
		round := func(icon *ui.SVG, name string, d int, disabled bool) {
			b := ui.ButtonBase(c).Label(name).Disabled(disabled)
			StyleButton(c, b, "", ButtonProps{Round: true, Icon: icon})
			if repeating(c, b) {
				*page += d
			}
		}
		round(IconChevronLeft, "Previous page", -1, *page <= 1)
		w := ui.Box(c).Grow(1).Height(52).Radius(10).Focusable().Role(ui.RoleSlider).
			Label(fmt.Sprintf("Page %d of %d", *page, count)).FocusRingColor(tk.KeyFace).Cursor(ui.CursorResizeEW).
			Background(tk.Gray(ui.RGB(239, 239, 237), 0.19)).
			InsetShadow(0, 1, 2, 0, tk.Cast(0.08)).
			InsetShadow(0, 0, 0, 1, tk.Cast(0.04)).
			Shadow(0, 1, 0, 0, tk.Emboss(1))
		const spacing = 40
		drag := ui.Local(w, "drag", func() float32 { return 0 })
		if dx, _, ok := w.Dragged(); ok {
			*drag -= dx / spacing
			for *drag >= 0.5 {
				*page++
				*drag--
			}
			for *drag <= -0.5 {
				*page--
				*drag++
			}
		} else if !w.Pressed() {
			*drag = 0
		}
		// Let go mid-spin, the drum carries on a few pages.
		if vx, _, ok := w.DragEnded(); ok {
			*page += int(math.Round(float64(-vx * 0.22 / spacing)))
		}
		for _, k := range []struct {
			key ui.Key
			d   int
		}{{ui.KeyRight, 1}, {ui.KeyUp, 1}, {ui.KeyLeft, -1}, {ui.KeyDown, -1}} {
			if w.Shortcut(0, k.key) {
				*page += k.d
			}
		}
		if w.Shortcut(0, ui.KeyHome) {
			*page = 1
		}
		if w.Shortcut(0, ui.KeyEnd) {
			*page = count
		}
		*page = max(1, min(count, *page))
		if watch(w, *page) {
			tick()
		}
		at := w.AnimateTo("at", float32(*page), ui.Animation{Duration: 220e6, Ease: settle}) + *drag
		w.Clip().Children(func() {
			// The drum, lit at its middle.
			ui.Box(c).Absolute().Top(5).Left(4).Right(4).Bottom(5).Radius(6).
				LinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
					{Color: tk.Gray(ui.RGB(221, 220, 216), 0.23), At: 0}, {Color: tk.Gray(ui.RGB(244, 244, 242), 0.36), At: 0.24},
					{Color: tk.Gray(ui.RGB(253, 253, 252), 0.41), At: 0.5}, {Color: tk.Gray(ui.RGB(244, 244, 242), 0.36), At: 0.76}, {Color: tk.Gray(ui.RGB(221, 220, 216), 0.23), At: 1},
				}}).
				Shadow(0, 0, 0, 0.5, tk.Cast(0.06)).Shadow(0, 1, 1.5, 0, tk.Cast(0.08))
		})
		w.DrawOver(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			// Teeth along the drum's edges, turning with it.
			frac := at - float32(math.Floor(float64(at)))
			for i := -12; i <= 12; i++ {
				x := cx + (float32(i)-frac)*10
				if x < r.X+11 || x > r.X+r.W-11 {
					continue
				}
				d := abs(x-cx) / (r.W / 2)
				col := tk.Cast(0.18 * (1 - d))
				p.Line(x, r.Y+5, x, r.Y+9, 1, col)
				p.Line(x, r.Y+r.H-9, x, r.Y+r.H-5, 1, col)
			}
			// The window's marks, above and below the current number.
			p.Line(cx, r.Y-2, cx, r.Y+4, 1.5, tk.KeyFace)
			p.Line(cx, r.Y+r.H-4, cx, r.Y+r.H+2, 1.5, tk.KeyFace)
			for n := int(at) - 3; n <= int(at)+3; n++ {
				if n < 1 || n > count {
					continue
				}
				off := float32(n) - at
				x := cx + off*spacing
				if x < r.X+20 || x > r.X+r.W-20 {
					continue
				}
				d := min(1, abs(off)/3)
				size := 16 - 5*d
				col := tk.Ink.Alpha(1 - 0.8*d)
				weight := 600
				if abs(off) > 0.5 {
					weight = 500
				}
				s := ui.Span{Text: fmt.Sprint(n), Size: size, Weight: weight, Color: col}
				tw, th := p.MeasureText(0, s)
				p.RichText(x-tw/2, cy-th/2, 0, s)
			}
		})
		round(IconChevronRight, "Next page", 1, *page >= count)
	})
	return *page != old
}

// Toolbar lays out keys in a row, as Toggle and Button, with Separators
// between groups.
func Toolbar(c *ui.Context, children func()) ui.Element {
	return ui.Row(c).Gap(6).AlignItems(ui.Center).Role(ui.RoleToolbar).Children(children)
}

// ToolbarSeparator is a printed rule between groups of a Toolbar.
func ToolbarSeparator(c *ui.Context) ui.Element {
	return ui.Box(c).Size(1, 28).Margin(0, 4).Background(theme.TokensOf(c).Hair).Role(ui.RoleSeparator)
}

// NavItem is a page of a Navbar.
type NavItem struct {
	Label   string
	Current bool
}

// NavbarProps fill in a Navbar.
type NavbarProps struct {
	// Model and Name make up the brand at the left, as "TM-1 Timer".
	Model, Name string
	Items       []NavItem
	// Trailing is built at the right end.
	Trailing func()
}

// Navbar is a navigation bar on acrylic: the brand at the left, then the
// pages, each with a lamp lit for the current one. It returns the index of
// the page clicked this frame, or -1.
func Navbar(c *ui.Context, p NavbarProps) int {
	tk := theme.TokensOf(c)
	clicked := -1
	ui.Row(c).Height(52).Padding(0, 22).Gap(28).AlignItems(ui.Center).Radius(16).Role(ui.RoleBanner).
		LinearGradient(ui.LinearGradient{Angle: 180, From: tk.Pick(ui.RGBA(248, 248, 246, 0.84), ui.RGBA(62, 62, 60, 0.84)), To: tk.Pick(ui.RGBA(242, 242, 240, 0.74), ui.RGBA(50, 50, 49, 0.74))}).
		InsetShadow(0, 1, 0, 0, tk.Rim(0.95)).
		InsetShadow(0, -1, 0, 0, tk.Rim(0.35)).
		InsetShadow(0, 0, 0, 1, tk.Rim(0.4)).
		Shadow(0, 0, 0, 1, tk.Cast(0.07)).
		Shadow(0, 1, 2, 0, shade(tk, 0.11)).
		Shadow(0, 12, 28, -12, shade(tk, 0.27)).
		Children(func() {
			if p.Name != "" {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
					if p.Model != "" {
						ui.Text(c, strings.ToUpper(p.Model)).FontSize(20).FontWeight(200).TextColor(tk.Gray(ui.RGB(122, 121, 116), 0.66)).SingleLine()
					}
					ui.Text(c, strings.ToUpper(p.Name)).FontSize(20).FontWeight(200).SingleLine()
				})
			}
			ui.Row(c).Padding(0, 10).Gap(26).AlignItems(ui.Center).Role(ui.RoleNavigation).Children(func() {
				for i, it := range p.Items {
					b := ui.ButtonBase(c).Gap(7).AlignItems(ui.Center).Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace)
					if b.Clicked() && !it.Current {
						tick()
					}
					col := tk.Gray(ui.RGB(111, 110, 105), 0.72)
					if it.Current {
						col = tk.Ink
						b.Current(ui.CurrentPage)
					} else if b.Hovered() {
						col = tk.Ink
					}
					b.Children(func() {
						d := ui.Box(c).Size(5, 5).Radius(999)
						if it.Current {
							d.Background(tk.KeyLamp).InsetShadow(0, 0.5, 0.5, 0, ui.RGBA(255, 255, 255, 0.5)).
								Shadow(0, 0, 4, 1, tk.KeyLamp.Alpha(0.55))
						} else {
							d.Background(tk.LED).InsetShadow(0, 0.5, 1, 0, tk.Cast(0.25)).
								Shadow(0, 0.5, 0, 0, tk.Emboss(0.9))
						}
						printed(ui.Text(c, strings.ToUpper(it.Label)), 8.5).TextColor(col)
					})
					if b.Clicked() {
						clicked = i
					}
				}
			})
			if p.Trailing != nil {
				ui.Spacer(c)
				p.Trailing()
			}
		})
	return clicked
}

// SideTabs are tabs down the side of a panel, chosen with a lever in a slot
// like a vertical SlideSwitch, the chosen tab's page in a recessed panel
// beside them, which panel builds.
func SideTabs(c *ui.Context, labels []string, selected *int, panel func(i int)) ui.Element {
	tk := theme.TokensOf(c)
	n := len(labels)
	var list ui.Element
	ui.Row(c).FillWidth().Gap(18).AlignItems(ui.Start).Children(func() {
		parts := ui.TabsBase(c, selected, n)
		list = parts.List
		// Pressed on a tab and dragged, the lever follows the pointer down
		// the slot, choosing the tab it passes, as a SlideSwitch's does. A
		// tab holds the press, so the list asks where the pointer is.
		holding := ui.Local(list, "held", func() bool { return false })
		_, py, _ := list.PointerPosition()
		follow := float32(-1)
		if *holding {
			follow = max(0, min(float32(n-1), py/38-0.5))
			*selected = int(follow + 0.5)
		}
		at := list.AnimateTo("at", float32(*selected), detentIn(140e6))
		if follow >= 0 {
			at = follow
		}
		if watch(list, *selected) {
			tick()
		}
		pressed := false
		defer func() { *holding = pressed }()
		list.Column().Padding(0, 0, 0, 0).Children(func() {
			ui.Box(c).Absolute().Top(13).Bottom(13).Right(11).Width(6).Radius(3).ZIndex(-1).
				LinearGradient(ui.LinearGradient{Angle: 90, From: tk.Gray(ui.RGB(27, 27, 26), 0.13), To: tk.Gray(ui.RGB(44, 44, 42), 0.17)}).
				InsetShadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.5)).
				Shadow(0, 0, 0, 1, tk.Cast(0.06)).
				Shadow(0, 1, 0, 1, tk.Emboss(0.8))
			ui.Box(c).Absolute().Right(1).Top(11+at*38).Size(26, 16).Radius(4).ZIndex(1).PassThrough().
				LinearGradient(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
					{Color: tk.Gray(ui.RGB(255, 255, 255), 0.42), At: 0}, {Color: tk.Gray(ui.RGB(239, 239, 236), 0.44), At: 0.7}, {Color: tk.Gray(ui.RGB(233, 233, 230), 0.47), At: 1},
				}}).
				InsetShadow(0, 1, 0, 0, tk.Rim(1)).
				Shadow(0, 0, 0, 0.5, tk.Cast(0.18)).
				Shadow(0, 2, 0, 0, tk.Gray(ui.RGB(210, 210, 206), 0.2)).
				Shadow(0, 2.5, 1, 0, tk.Cast(0.125)).
				Shadow(0, 4, 8, -3, tk.Cast(0.16)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					for i := float32(0); i < 4; i++ {
						y := r.Y + r.H/2 - 4.5 + i*3
						p.Line(r.X+5, y, r.X+r.W-5, y, 1, tk.Cast(0.12))
					}
				})
			for i, l := range labels {
				chosen := i == *selected
				t := parts.Tab(i)
				pressed = pressed || held(t)
				t.Height(38).Padding(0, 36, 0, 0).AlignItems(ui.Center).Justify(ui.End).
					Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace)
				col, tick := tk.Gray(ui.RGB(138, 137, 132), 0.70), tk.Gray(ui.RGB(181, 180, 175), 0.50)
				if chosen {
					col, tick = tk.Ink, tk.KeyLamp
				}
				t.Children(func() {
					printed(ui.Text(c, strings.ToUpper(l)), 8.5).TextColor(col)
					m := ui.Box(c).Absolute().Right(22).Top(18.5).Size(7, 1).Background(tick)
					if chosen {
						m.Shadow(0, 0, 4, 1, tick.Alpha(0.5))
					}
				})
			}
		})
		ui.Column(c).Grow(1).MinHeight(168).Padding(18, 20).Radius(12).Background(tk.Gray(ui.RGB(244, 244, 242), 0.225)).
			InsetShadow(0, 1, 3, 0, tk.Cast(0.07)).
			InsetShadow(0, 0, 0, 1, tk.Cast(0.03)).
			Shadow(0, 1, 0, 0, tk.Emboss(1)).
			TextColor(tk.Dim).Children(func() { panel(*selected) })
	})
	return list
}

// Carousel shows slides on a screen, stepped by round keys and chosen with
// indicator dots under it; slide builds slide i. selected is the slide
// shown.
func Carousel(c *ui.Context, count int, selected *int, slide func(i int)) ui.Element {
	tk := theme.TokensOf(c)
	var e ui.Element
	e = ui.Column(c).FillWidth().Gap(12).AlignItems(ui.Center).Role(ui.RoleGroup).Children(func() {
		ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Center).Children(func() {
			round := func(icon *ui.SVG, name string, d int) {
				b := ui.ButtonBase(c).Label(name)
				StyleButton(c, b, "", ButtonProps{Round: true, Icon: icon}).Size(36, 36)
				if b.Clicked() {
					*selected = (*selected + d + count) % count
				}
			}
			round(IconChevronLeft, "Previous slide", -1)
			// Swiped across, the slide follows the pointer and, let go past a
			// third of the screen or flung, moves on to the next.
			screen := ui.Box(c).Grow(1).Cursor(ui.CursorGrab)
			d := ui.Local(screen, "drag", func() drag { return drag{} })
			d.track(screen)
			shift := float32(0)
			if d.dragging() {
				shift = d.x - d.x0
			}
			vx, _, flung := screen.DragEnded()
			if d.dropped() {
				w := max(1, screen.Bounds().W)
				moved := d.x - d.x0
				switch {
				case moved < -w/3 || flung && vx < -400:
					*selected = (*selected + 1) % count
				case moved > w/3 || flung && vx > 400:
					*selected = (*selected - 1 + count) % count
				}
			}
			screen.Radius(14).Border(6, ui.RGB(18, 18, 17)).Background(ui.RGB(9, 9, 8)).Clip().
				InsetShadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.05)).
				Shadow(0, 0, 0, 1, ui.RGBA(0, 0, 0, 0.35)).
				Shadow(0, 1, 0, 1, tk.Emboss(1)).
				Shadow(0, 2, 6, -2, ui.RGBA(0, 0, 0, 0.224)).
				Children(func() {
					ui.Column(c).FillWidth().AspectRatio(2.6).Center().TextColor(tk.GlassText).Translate(shift, 0).
						Children(func() {
							ui.Text(c, fmt.Sprintf("P%02d", *selected+1)).Absolute().Top(10).Left(14).
								FontSize(10).FontWeight(500).TextColor(ui.RGB(98, 98, 96))
							slide(*selected)
							ui.Box(c).Absolute().Left(14).Right(14).Bottom(12).Height(2).Draw(func(p *ui.Painter, r ui.Rect) {
								for x := r.X; x < r.X+r.W; x += 6 {
									p.Fill(ui.Rect{X: x, Y: r.Y, W: 2, H: 2}, ui.RGBA(255, 255, 255, 0.22), 0)
								}
							})
						})
				})
			round(IconChevronRight, "Next slide", 1)
		})
		ui.Row(c).Gap(10).Children(func() {
			for i := range count {
				b := ui.ButtonBase(c).Size(5, 5).Radius(999).Label(fmt.Sprintf("Slide %d", i+1)).
					Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace)
				if i == *selected {
					b.Background(tk.KeyLamp).Shadow(0, 0, 4, 1, tk.KeyLamp.Alpha(0.5))
				} else {
					b.Background(tk.LED)
				}
				if b.Clicked() {
					*selected = i
				}
			}
		})
	})
	if watch(e, *selected) {
		tick()
	}
	return e
}

// SlideText prints a slide's title as Carousel's demo does: large, light
// and glowing a little.
func SlideText(c *ui.Context, s string) ui.Element {
	return ui.Text(c, strings.ToUpper(s)).FontSize(26).FontWeight(200).LetterSpacing(2).
		TextShadow(0, 0, 8, ui.RGBA(255, 255, 255, 0.25))
}
