package hw

import (
	"fmt"
	"math"
	"time"

	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pagination is a row of small page keys with previous and next keys and
// ellipses, the current page a key in the key color. page counts from 1.
func Pagination(page *ui.Signal[int], count int) ui.Element {
	goTo := func(p int) {
		p = max(1, min(count, p))
		if p != page.Peek() {
			page.Set(p)
		}
	}
	key := func(label string, icon *ui.SVG, name string, current bool, disabled bool, to int) {
		b := ui.ButtonBase().Label(name).Disabled(disabled).
			FocusRingColor(s.Palette.Focus)
		down := keyDown(b)
		if current {
			b.Current(ui.CurrentPage)
		}
		b.OnClick(func() {
			tick()
			goTo(to)
		})
		b.Style(
			s.Width(30), s.Height(30), s.Radius(10),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				d := down.Get()
				if current {
					return s.Of(
						colorKeyAttr(tk, tk.KeyFace, tk.KeyShade(-0.03), tk.KeyShade(0.06), tk.KeyEdge, d),
						s.TextColor(tk.OnKey),
					)
				}
				return s.Of(lightKeyAttr(tk, d), s.TextColor(tk.Ink))
			}),
		).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(12), s.Height(12))
			} else {
				ui.Text(label).Style(printedAttr(10))
			}
		})
	}
	return ui.Row().Role(ui.RoleNavigation).Label("Pages").Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		ui.DynamicOn(page.Get, func(cur int) {
			key("", IconChevronLeft, "Previous page", false, cur <= 1, cur-1)
			last := 0
			for _, p := range pageItems(cur, count) {
				if p-last > 1 {
					ui.Text("…").Style(s.Width(20), s.TextAlign(s.Center), s.TextColor(s.Palette.TextMuted))
				}
				key(fmt.Sprint(p), nil, fmt.Sprintf("Page %d", p), p == cur, false, p)
				last = p
			}
			key("", IconChevronRight, "Next page", false, cur >= count, cur+1)
		})
	})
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
// and next keys. page counts from 1.
func PageWheel(page *ui.Signal[int], count int) ui.Element {
	c := ui.Current()
	clamp := func(p int) int { return max(1, min(count, p)) }
	return ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center)).Children(func() {
		round := func(icon *ui.SVG, name string, d int, disabled func() bool) {
			b := ui.ButtonBase().Label(name).Disabled(disabled)
			StyleButton(b, "", ButtonProps{Round: true, Icon: icon})
			repeating(b, func() {
				page.Set(clamp(page.Peek() + d))
			})
		}
		round(IconChevronLeft, "Previous page", -1, func() bool { return page.Get() <= 1 })
		w := ui.Box().Focusable().Role(ui.RoleSlider).
			Label(func() string { return fmt.Sprintf("Page %d of %d", page.Get(), count) }).
			FocusRingColor(s.Palette.Focus).
			Style(
				s.Grow(1), s.Height(52), s.Radius(10), s.Cursor(s.CursorResizeEW), s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						s.Background(tk.Gray(s.RGB(239, 239, 237), 0.19)),
						s.Shadow(
							inSh(0, 1, 2, 0, tk.Cast(0.08)),
							inSh(0, 0, 0, 1, tk.Cast(0.04)),
							sh(0, 1, 0, 0, tk.Emboss(1)),
						),
					)
				}),
			)
		const spacing = float32(40)
		dragOff := ui.NewSignal(float32(0))
		var (
			dragging bool
			lastX    float32
			lastTime time.Time
			vx       float32
		)
		w.OnPointer(func(ev ui.PointerEvent) {
			now := c.Now()
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				dragging = true
				lastX = ev.Window.X
				lastTime = now
				vx = 0
			case ui.PointerMove:
				if !dragging {
					return
				}
				dx := ev.Window.X - lastX
				if dt := now.Sub(lastTime).Seconds(); dt > 0.001 {
					vx = dx / float32(dt)
				}
				lastX = ev.Window.X
				lastTime = now
				d := dragOff.Peek() - dx/spacing
				p := page.Peek()
				for d >= 0.5 {
					p++
					d--
				}
				for d <= -0.5 {
					p--
					d++
				}
				page.Set(clamp(p))
				dragOff.Set(d)
			case ui.PointerRelease:
				if !dragging {
					return
				}
				dragging = false
				dragOff.Set(0)
				// Let go mid-spin, the drum carries on a few pages.
				if abs(vx) > 50 {
					page.Set(clamp(page.Peek() + int(math.Round(float64(-vx*0.22/spacing)))))
				}
				vx = 0
			case ui.PointerCancel:
				dragging = false
				dragOff.Set(0)
				vx = 0
			}
		})
		w.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyRight, ui.KeyUp:
				page.Set(clamp(page.Peek() + 1))
				return true
			case ui.KeyLeft, ui.KeyDown:
				page.Set(clamp(page.Peek() - 1))
				return true
			case ui.KeyHome:
				page.Set(1)
				return true
			case ui.KeyEnd:
				page.Set(count)
				return true
			}
			return false
		})
		watchInt(page.Get, tick)

		animAt := ui.AnimateTo(func() float32 { return float32(page.Get()) }, ui.Animation{Duration: 220e6, Ease: settle})
		w.Children(func() {
			// The drum, lit at its middle.
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(5), s.Left(4), s.Right(4), s.Bottom(5), s.Radius(6),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
							{Color: tk.Gray(s.RGB(221, 220, 216), 0.23), At: 0},
							{Color: tk.Gray(s.RGB(244, 244, 242), 0.36), At: 0.24},
							{Color: tk.Gray(s.RGB(253, 253, 252), 0.41), At: 0.5},
							{Color: tk.Gray(s.RGB(244, 244, 242), 0.36), At: 0.76},
							{Color: tk.Gray(s.RGB(221, 220, 216), 0.23), At: 1},
						}}),
						s.Shadow(
							sh(0, 0, 0, 0.5, tk.Cast(0.06)),
							sh(0, 1, 1.5, 0, tk.Cast(0.08)),
						),
					)
				}),
			)
		})
		w.DrawOver(func(p *ui.Painter, r ui.Rect) {
			tk := theme.TokensFor(p.Theme())
			at := animAt.Peek() + dragOff.Peek()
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
				weight := s.Semibold
				if abs(off) > 0.5 {
					weight = s.Medium
				}
				lay := p.ShapeText(fmt.Sprint(n), s.Of(s.FontSize(size), s.FontWeight(weight)), 0)
				p.Text(lay, x-lay.Width/2, cy-lay.Height/2, col)
			}
		})
		ui.Effect(func() {
			animAt.Get()
			dragOff.Get()
			w.Repaint()
		})
		round(IconChevronRight, "Next page", 1, func() bool { return page.Get() >= count })
	})
}

// Toolbar lays out keys in a row, as Toggle and Button, with Separators
// between groups.
func Toolbar(children func()) ui.Element {
	return ui.Row().Role(ui.RoleToolbar).Style(s.Gap(6), s.Align(s.Center)).Children(children)
}

// ToolbarSeparator is a printed rule between groups of a Toolbar.
func ToolbarSeparator() ui.Element {
	return ui.Box().Role(ui.RoleSeparator).Style(
		s.Width(1), s.Height(28), s.Margin(0, 4), s.Background(s.Palette.Border),
	)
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
	// Current, when set, selects the active item index reactively (overriding
	// NavItem.Current).
	Current *ui.Signal[int]
	// OnSelect, when set, is called with the clicked item's index. If nil and
	// Current is set, clicking updates Current directly.
	OnSelect func(i int)
	// Trailing is built at the right end.
	Trailing func()
}

// Navbar is a navigation bar on acrylic: the brand at the left, then the
// pages, each with a lamp lit for the current one.
func Navbar(p NavbarProps) ui.Element {
	return ui.Row().Role(ui.RoleBanner).Style(
		s.Height(52), s.Padding(0, 22), s.Gap(28), s.Align(s.Center), s.Radius(16),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				ui.GradientFill(ui.LinearGradient{
					Angle: 180,
					From:  tk.Pick(s.RGBA(248, 248, 246, 0.84), s.RGBA(62, 62, 60, 0.84)),
					To:    tk.Pick(s.RGBA(242, 242, 240, 0.74), s.RGBA(50, 50, 49, 0.74)),
				}),
				s.Shadow(
					inSh(0, 1, 0, 0, tk.Rim(0.95)),
					inSh(0, -1, 0, 0, tk.Rim(0.35)),
					inSh(0, 0, 0, 1, tk.Rim(0.4)),
					sh(0, 0, 0, 1, tk.Cast(0.07)),
					sh(0, 1, 2, 0, shade(tk, 0.11)),
					sh(0, 12, 28, -12, shade(tk, 0.27)),
				),
			)
		}),
	).Children(func() {
		if p.Name != "" {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				if p.Model != "" {
					upperText(p.Model).Style(
						s.FontSize(20), s.FontWeight(s.Weight(200)), s.SingleLine(true),
						s.TextColor(func() s.Color {
							return theme.TokensOf().Gray(s.RGB(122, 121, 116), 0.66)
						}),
					)
				}
				upperText(p.Name).Style(s.FontSize(20), s.FontWeight(s.Weight(200)), s.SingleLine(true))
			})
		}
		ui.Row().Role(ui.RoleNavigation).Style(s.Padding(0, 10), s.Gap(26), s.Align(s.Center)).Children(func() {
			for i, it := range p.Items {
				i, it := i, it
				isCurrent := func() bool {
					if p.Current != nil {
						return p.Current.Get() == i
					}
					return it.Current
				}
				b := ui.ButtonBase().FocusRingColor(s.Palette.Focus).
					OnClick(func() {
						was := it.Current
						if p.Current != nil {
							was = p.Current.Peek() == i
						}
						if !was {
							tick()
						}
						if p.OnSelect != nil {
							p.OnSelect(i)
						} else if p.Current != nil {
							p.Current.Set(i)
						}
					})
				if p.Current != nil {
					ui.Effect(func() {
						if isCurrent() {
							b.Current(ui.CurrentPage)
						} else {
							b.Current(0)
						}
					})
				} else if it.Current {
					b.Current(ui.CurrentPage)
				}
				b.Style(
					s.Gap(7), s.Align(s.Center), s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						if isCurrent() {
							return s.TextColor(tk.Ink)
						}
						return s.TextColor(tk.Gray(s.RGB(111, 110, 105), 0.72))
					}),
					s.Hover(s.TextColor(s.Palette.Text)),
				).Children(func() {
					ui.Box().Style(
						s.Width(5), s.Height(5), s.Radius(999),
						s.Dynamic(func() s.Attr {
							tk := theme.TokensOf()
							if isCurrent() {
								return s.Of(
									s.Background(tk.KeyLamp),
									s.Shadow(
										inSh(0, 0.5, 0.5, 0, s.RGBA(255, 255, 255, 0.5)),
										sh(0, 0, 4, 1, tk.KeyLamp.Alpha(0.55)),
									),
								)
							}
							return s.Of(
								s.Background(tk.LED),
								s.Shadow(
									inSh(0, 0.5, 1, 0, tk.Cast(0.25)),
									sh(0, 0.5, 0, 0, tk.Emboss(0.9)),
								),
							)
						}),
					)
					upperText(it.Label).Style(printedAttr(8.5))
				})
			}
		})
		if p.Trailing != nil {
			ui.Spacer()
			p.Trailing()
		}
	})
}

// SideTabs are tabs down the side of a panel, chosen with a lever in a slot
// like a vertical SlideSwitch, the chosen tab's page in a recessed panel
// beside them, which panel builds.
func SideTabs(labels []string, selected *ui.Signal[int], panel func(i int)) ui.Element {
	n := len(labels)
	var list ui.Element
	ui.Row().Style(s.Width(s.Fill), s.Gap(18), s.Align(s.Start)).Children(func() {
		parts := ui.TabsBase(selected)
		list = parts.List

		dragging := ui.NewSignal(false)
		dragAt := ui.NewSignal(float32(0))
		var active bool

		updateDrag := func(winY float32) {
			py := winY - list.Bounds().Y
			follow := max(0, min(float32(n-1), py/38-0.5))
			dragAt.Set(follow)
			selected.Set(int(follow + 0.5))
		}
		onTabPointer := func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				active = true
				dragging.Set(true)
				updateDrag(ev.Window.Y)
			case ui.PointerMove:
				if !active {
					return
				}
				updateDrag(ev.Window.Y)
			case ui.PointerRelease, ui.PointerCancel:
				if !active {
					return
				}
				active = false
				dragging.Set(false)
			}
		}

		animAt := ui.AnimateTo(func() float32 { return float32(selected.Get()) }, detentIn(140e6))
		at := func() float32 {
			if dragging.Get() {
				return dragAt.Get()
			}
			return animAt.Get()
		}
		watchInt(selected.Get, tick)

		list.Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Padding(0)).Children(func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(13), s.Bottom(13), s.Right(11),
				s.Width(6), s.Radius(3), s.ZIndex(-1),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						ui.GradientFill(ui.LinearGradient{
							Angle: 90,
							From:  tk.Gray(s.RGB(27, 27, 26), 0.13),
							To:    tk.Gray(s.RGB(44, 44, 42), 0.17),
						}),
						s.Shadow(
							inSh(0, 1, 2, 0, s.RGBA(0, 0, 0, 0.5)),
							sh(0, 0, 0, 1, tk.Cast(0.06)),
							sh(0, 1, 0, 1, tk.Emboss(0.8)),
						),
					)
				}),
			)
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute), s.Right(1),
				s.Top(func() s.Length { return s.Px(11 + at()*38) }),
				s.Width(26), s.Height(16), s.Radius(4), s.ZIndex(1),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						ui.GradientFill(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
							{Color: tk.Gray(s.RGB(255, 255, 255), 0.42), At: 0},
							{Color: tk.Gray(s.RGB(239, 239, 236), 0.44), At: 0.7},
							{Color: tk.Gray(s.RGB(233, 233, 230), 0.47), At: 1},
						}}),
						s.Shadow(
							inSh(0, 1, 0, 0, tk.Rim(1)),
							sh(0, 0, 0, 0.5, tk.Cast(0.18)),
							sh(0, 2, 0, 0, tk.Gray(s.RGB(210, 210, 206), 0.2)),
							sh(0, 2.5, 1, 0, tk.Cast(0.125)),
							sh(0, 4, 8, -3, tk.Cast(0.16)),
						),
					)
				}),
			).Draw(func(p *ui.Painter, r ui.Rect) {
				tk := theme.TokensFor(p.Theme())
				for i := float32(0); i < 4; i++ {
					y := r.Y + r.H/2 - 4.5 + i*3
					p.Line(r.X+5, y, r.X+r.W-5, y, 1, tk.Cast(0.12))
				}
			})
			for i, l := range labels {
				i, l := i, l
				chosen := func() bool { return selected.Get() == i }
				t := parts.Tab()
				t.OnPointer(onTabPointer)
				t.FocusRingColor(s.Palette.Focus).Style(
					s.Height(38), s.Padding(0, 36, 0, 0),
					s.Align(s.Center), s.Justify(s.End), s.Cursor(s.CursorPointer),
				).Children(func() {
					upperText(l).Style(
						printedAttr(8.5),
						s.TextColor(func() s.Color {
							tk := theme.TokensOf()
							if chosen() {
								return tk.Ink
							}
							return tk.Gray(s.RGB(138, 137, 132), 0.70)
						}),
					)
					ui.Box().Style(
						s.Position(s.Absolute), s.Right(22), s.Top(18.5),
						s.Width(7), s.Height(1),
						s.Dynamic(func() s.Attr {
							tk := theme.TokensOf()
							if chosen() {
								return s.Of(
									s.Background(tk.KeyLamp),
									s.Shadow(sh(0, 0, 4, 1, tk.KeyLamp.Alpha(0.5))),
								)
							}
							return s.Of(
								s.Background(tk.Gray(s.RGB(181, 180, 175), 0.50)),
								s.Shadow(s.BoxShadow{}),
							)
						}),
					)
				})
			}
		})
		ui.Column().Style(
			s.Grow(1), s.MinHeight(168), s.Padding(18, 20), s.Radius(12),
			s.TextColor(s.Palette.TextMuted),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(
					s.Background(tk.Gray(s.RGB(244, 244, 242), 0.225)),
					s.Shadow(
						inSh(0, 1, 3, 0, tk.Cast(0.07)),
						inSh(0, 0, 0, 1, tk.Cast(0.03)),
						sh(0, 1, 0, 0, tk.Emboss(1)),
					),
				)
			}),
		).Children(func() {
			if panel != nil {
				ui.DynamicOn(selected.Get, panel)
			}
		})
	})
	return list
}

// Carousel shows slides on a screen, stepped by round keys and chosen with
// indicator dots under it; slide builds slide i. selected is the slide
// shown.
func Carousel(count int, selected *ui.Signal[int], slide func(i int)) ui.Element {
	c := ui.Current()
	watchInt(selected.Get, tick)
	return ui.Column().Role(ui.RoleGroup).Style(
		s.Width(s.Fill), s.Gap(12), s.Align(s.Center),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Center)).Children(func() {
			round := func(icon *ui.SVG, name string, d int) {
				b := ui.ButtonBase().Label(name).OnClick(func() {
					selected.Set((selected.Peek() + d + count) % count)
				})
				StyleButton(b, "", ButtonProps{Round: true, Icon: icon}).Style(s.Width(36), s.Height(36))
			}
			round(IconChevronLeft, "Previous slide", -1)
			// Swiped across, the slide follows the pointer and, let go past a
			// third of the screen or flung, moves on to the next.
			shift := ui.NewSignal(float32(0))
			var (
				active, moved bool
				x0, lastX     float32
				lastTime      time.Time
				vx            float32
			)
			scr := ui.Box()
			scr.OnPointer(func(ev ui.PointerEvent) {
				now := c.Now()
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button != 0 {
						return
					}
					active, moved = true, false
					x0, lastX, lastTime, vx = ev.Window.X, ev.Window.X, now, 0
				case ui.PointerMove:
					if !active {
						return
					}
					if abs(ev.Window.X-x0) > 3 {
						moved = true
					}
					if dt := now.Sub(lastTime).Seconds(); dt > 0.001 {
						vx = (ev.Window.X - lastX) / float32(dt)
					}
					lastX, lastTime = ev.Window.X, now
					if moved {
						shift.Set(ev.Window.X - x0)
					}
				case ui.PointerRelease:
					if !active {
						return
					}
					wasMoved := moved
					active, moved = false, false
					shift.Set(0)
					if wasMoved {
						w := max(1, scr.Bounds().W)
						dx := ev.Window.X - x0
						switch {
						case dx < -w/3 || vx < -400:
							selected.Set((selected.Peek() + 1) % count)
						case dx > w/3 || vx > 400:
							selected.Set((selected.Peek() - 1 + count) % count)
						}
					}
					vx = 0
				case ui.PointerCancel:
					active, moved = false, false
					shift.Set(0)
					vx = 0
				}
			})
			scr.Style(
				s.Grow(1), s.Cursor(s.CursorGrab), s.Radius(14),
				s.BorderWidth(6), s.BorderColor(s.RGB(18, 18, 17)),
				s.Background(s.RGB(9, 9, 8)), s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Shadow(
						inSh(0, 0, 0, 1, s.RGBA(255, 255, 255, 0.05)),
						sh(0, 0, 0, 1, s.RGBA(0, 0, 0, 0.35)),
						sh(0, 1, 0, 1, tk.Emboss(1)),
						sh(0, 2, 6, -2, s.RGBA(0, 0, 0, 0.224)),
					)
				}),
			).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill), s.AspectRatio(2.6),
					s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(s.Palette.InverseText),
					s.X(shift),
				).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("P%02d", selected.Get()+1) }).Style(
						s.Position(s.Absolute), s.Top(10), s.Left(14),
						s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(s.RGB(98, 98, 96)),
					)
					ui.DynamicOn(selected.Get, slide)
					ui.Box().Style(
						s.Position(s.Absolute), s.Left(14), s.Right(14), s.Bottom(12), s.Height(2),
					).Draw(func(p *ui.Painter, r ui.Rect) {
						for x := r.X; x < r.X+r.W; x += 6 {
							p.Fill(ui.Rect{X: x, Y: r.Y, W: 2, H: 2}, s.RGBA(255, 255, 255, 0.22), 0)
						}
					})
				})
			})
			round(IconChevronRight, "Next slide", 1)
		})
		ui.Row().Style(s.Gap(10)).Children(func() {
			for i := range count {
				i := i
				ui.ButtonBase().Label(fmt.Sprintf("Slide %d", i+1)).
					FocusRingColor(s.Palette.Focus).
					OnClick(func() { selected.Set(i) }).
					Style(
						s.Width(5), s.Height(5), s.Radius(999), s.Cursor(s.CursorPointer),
						s.Dynamic(func() s.Attr {
							tk := theme.TokensOf()
							if selected.Get() == i {
								return s.Of(
									s.Background(tk.KeyLamp),
									s.Shadow(sh(0, 0, 4, 1, tk.KeyLamp.Alpha(0.5))),
								)
							}
							return s.Of(s.Background(tk.LED), s.Shadow(s.BoxShadow{}))
						}),
					)
			}
		})
	})
}

// SlideText prints a slide's title as Carousel's demo does: large, light
// and glowing a little.
func SlideText[V ui.StringValue](text V) ui.Element {
	return upperText(text).Style(
		s.FontSize(26), s.FontWeight(s.Weight(200)), s.LetterSpacing(2),
		ui.TextShadow(0, 0, 8, s.RGBA(255, 255, 255, 0.25)),
	)
}
