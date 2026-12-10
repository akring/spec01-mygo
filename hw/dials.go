package hw

import (
	"fmt"
	"math"
	"time"

	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RockerPart is a part of a ButtonGroup: its legend or icon, and a name for
// assistive technology.
type RockerPart struct {
	Label string
	Icon  *ui.SVG
	// Text, when set, is printed on the part in place of the icon.
	Text string
	// Repeat steps the part once as it is pressed and, held, again and
	// again, as for volume or seeking; otherwise it acts as it clicks.
	Repeat bool
}

var rockerPrimaryGrad = ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
	{Color: s.RGB(65, 65, 61), At: 0}, {Color: s.RGB(42, 42, 40), At: 0.55}, {Color: s.RGB(34, 34, 32), At: 1},
}}

// ButtonGroup is a rocker: one long key cap split into parts, tilting toward
// the part pressed, across or (vertical) down. primary makes it a dark key.
// onClick, when non-nil, is called with the index of the part triggered.
func ButtonGroup(parts []RockerPart, vertical, primary bool, onClick func(i int)) ui.Element {
	const r = float32(11)
	dir := s.Horizontal
	if vertical {
		dir = s.Vertical
	}
	return ui.Box().Role(ui.RoleGroup).Style(
		s.Padding(4, 0, 0, 0), s.AlignSelf(s.Start),
	).Children(func() {
		// The base the cap rocks on.
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(4), s.Left(0), s.Right(0), s.Bottom(0),
			s.Radius(r), s.ZIndex(-1),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				baseTop, baseBottom := tk.Gray(s.RGB(218, 218, 214), 0.21), tk.Gray(s.RGB(203, 203, 198), 0.16)
				if primary {
					baseTop, baseBottom = tk.Gray(s.RGB(22, 22, 21), 0.12), tk.Gray(s.RGB(10, 10, 10), 0.08)
				}
				return s.Of(
					ui.GradientFill(ui.LinearGradient{Angle: 180, From: baseTop, To: baseBottom}),
					s.Shadow(
						sh(0, 0, 0.5, 0, shade(tk, 0.404)),
						sh(0, 1, 0.5, 0, shade(tk, 0.145)),
						sh(0.5, 2, 3, 0, shade(tk, 0.125)),
					),
				)
			}),
		)
		ui.Box().Style(
			s.Direction(dir), s.Radius(r), s.Y(-3), s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				if primary {
					return s.Of(
						ui.GradientFill(rockerPrimaryGrad),
						s.Shadow(
							inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.18)),
							inSh(0, -1, 1, 0, s.RGBA(0, 0, 0, 0.4)),
						),
					)
				}
				return s.Of(
					s.Background(tk.Gray(s.RGB(246, 246, 244), 0.39)),
					s.Shadow(
						inSh(0, 1, 0, 0, tk.Rim(1)),
						inSh(0, -1, 1, 0, tk.Cast(0.04)),
					),
				)
			}),
		).Children(func() {
			for i, p := range parts {
				i, p := i, p
				b := ui.ButtonBase().Label(p.Label).FocusRingColor(s.Palette.Focus).FocusRingOffset(-3)
				down := keyFeel(b, false)
				var sizeAttr s.Attr
				if vertical {
					sizeAttr = s.Of(s.Width(56), s.Height(42))
				} else {
					sizeAttr = s.Of(s.Height(40), s.Padding(0, 12), s.MinWidth(48))
				}
				b.Style(
					s.Cursor(s.CursorPointer), s.Align(s.Center), s.Justify(s.Center),
					sizeAttr,
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						ink := tk.Gray(s.RGB(42, 42, 40), 0.93)
						if primary {
							ink = s.RGB(241, 241, 238)
						}
						if down.Get() {
							// The cap tilts down under the part pressed.
							return s.Of(
								s.TextColor(ink),
								s.Background(tk.Cast(0.06)),
								s.Shadow(inSh(0, 2, 4, 0, tk.Cast(0.12))),
							)
						}
						return s.Of(
							s.TextColor(ink),
							s.Background(s.Transparent),
							s.Shadow(s.BoxShadow{}),
						)
					}),
				).Children(func() {
					if i > 0 {
						rulePos := s.Of(s.Position(s.Absolute), s.Left(0), s.Top(10.4), s.Bottom(10.4), s.Width(1))
						if vertical {
							rulePos = s.Of(s.Position(s.Absolute), s.Top(0), s.Left(14.5), s.Right(14.5), s.Height(1))
						}
						ui.Box().Style(
							rulePos,
							s.Dynamic(func() s.Attr {
								tk := theme.TokensOf()
								rule, emboss := tk.Cast(0.13), tk.Emboss(0.95)
								if primary {
									rule, emboss = s.RGBA(0, 0, 0, 0.6), s.RGBA(255, 255, 255, 0.09)
								}
								if vertical {
									return s.Of(s.Background(rule), s.Shadow(sh(0, 1, 0, 0, emboss)))
								}
								return s.Of(s.Background(rule), s.Shadow(sh(1, 0, 0, 0, emboss)))
							}),
						)
					}
					switch {
					case p.Text != "":
						upperText(p.Text).Style(printedAttr(9))
					case p.Icon != nil:
						ui.Icon(p.Icon).Style(s.Width(14), s.Height(14))
					default:
						upperText(p.Label).Style(printedAttr(9))
					}
				})
				if onClick != nil {
					if p.Repeat {
						repeating(b, func() { onClick(i) })
					} else {
						b.OnClick(func() { onClick(i) })
					}
				}
			}
		})
	})
}

// SlideSwitch is a lever sliding in a slot between printed positions,
// across or (vertical) down, choosing one of options into selected.
func SlideSwitch(label string, options []string, selected *ui.Signal[int], vertical bool) ui.Element {
	n := len(options)
	var e ui.Element
	ui.Column().Style(s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		e = ui.Box().Role(ui.RoleRadioGroup)
		dragging := ui.NewSignal(false)
		dragAt := ui.NewSignal(float32(0))
		var active bool

		updateDrag := func(win ui.Point) {
			b := e.Bounds()
			if b.W <= 0 || b.H <= 0 {
				return
			}
			share := (win.X - b.X) / b.W
			if vertical {
				share = (win.Y - b.Y) / b.H
			}
			follow := max(0, min(float32(n-1), share*float32(n)-0.5))
			dragAt.Set(follow)
			selected.Set(int(follow + 0.5))
		}
		onStopPointer := func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				active = true
				dragging.Set(true)
				updateDrag(ev.Window)
			case ui.PointerMove:
				if !active {
					return
				}
				updateDrag(ev.Window)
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

		slotStyle := func(pos s.Attr) s.Attr {
			return s.Of(
				pos, s.ZIndex(-1), s.Radius(3),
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
							sh(0, 0, 0, 1, s.RGBA(0, 0, 0, 0.06)),
							sh(0, 1, 0, 1, tk.Emboss(0.8)),
						),
					)
				}),
			)
		}
		makeLever := func(pos s.Attr, stripes float32) {
			ui.Box().PassThrough(true).Style(
				pos, s.ZIndex(1), s.Radius(4),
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
				// The grip: fine ridges across the lever.
				for i := float32(0); i < 4; i++ {
					if stripes > 0 {
						x := r.X + r.W/2 - 4.5 + i*3
						p.Line(x, r.Y+5, x, r.Y+r.H-5, 1, tk.Cast(0.12))
					} else {
						y := r.Y + r.H/2 - 4.5 + i*3
						p.Line(r.X+5, y, r.X+r.W-5, y, 1, tk.Cast(0.12))
					}
				}
			})
		}
		buildStop := func(i int, r ui.Element, base s.Attr) {
			chosen := func() bool { return selected.Get() == i }
			r.OnPointer(onStopPointer)
			r.FocusRingColor(s.Palette.Focus).Style(
				base, s.Cursor(s.CursorPointer),
			).Children(func() {
				tickPos := s.Of(s.Position(s.Absolute), s.Top(27), s.Left(31.5), s.Width(1), s.Height(6))
				if vertical {
					tickPos = s.Of(s.Position(s.Absolute), s.Left(30), s.Top(16.5), s.Width(7), s.Height(1))
				}
				ui.Box().Style(
					tickPos,
					s.Background(func() s.Color {
						tk := theme.TokensOf()
						if chosen() {
							return tk.KeyInk
						}
						return tk.Gray(s.RGB(181, 180, 175), 0.50)
					}),
				)
				upperText(options[i]).Style(
					printedAttr(8.5),
					s.TextColor(func() s.Color {
						tk := theme.TokensOf()
						if chosen() {
							return tk.Ink
						}
						return tk.Gray(s.RGB(138, 137, 132), 0.70)
					}),
				)
			})
		}

		if vertical {
			e.Style(s.Direction(s.Vertical), s.Width(70), s.Height(float32(n*34))).Children(func() {
				ui.Box().Style(slotStyle(s.Of(s.Position(s.Absolute), s.Left(11), s.Top(11), s.Bottom(11), s.Width(6))))
				makeLever(s.Of(
					s.Position(s.Absolute), s.Left(1),
					s.Top(func() s.Length { return s.Px(8 + at()*34) }),
					s.Width(26), s.Height(16),
				), 0)
				for i := range options {
					i := i
					r := ui.RadioBase(selected, i)
					buildStop(i, r, s.Of(s.Width(s.Fill), s.Height(34), s.Padding(0, 0, 0, 44), s.Align(s.Center)))
				}
			})
		} else {
			e.Style(s.Direction(s.Horizontal), s.Width(float32(n*64)), s.Height(50)).Children(func() {
				ui.Box().Style(slotStyle(s.Of(s.Position(s.Absolute), s.Top(9), s.Left(26), s.Right(26), s.Height(6))))
				makeLever(s.Of(
					s.Position(s.Absolute), s.Top(-2),
					s.Left(func() s.Length { return s.Px(24 + at()*64) }),
					s.Width(16), s.Height(26),
				), 1)
				for i := range options {
					i := i
					r := ui.RadioBase(selected, i)
					buildStop(i, r, s.Of(s.Direction(s.Vertical), s.Width(64), s.Height(50), s.Padding(0, 0, 4, 0), s.Justify(s.End), s.Align(s.Center)))
				}
			})
		}
	})
	return e
}

// polar returns the point r from (cx, cy) at deg degrees clockwise from up.
func polar(cx, cy, r, deg float32) (float32, float32) {
	a := float64(deg-90) * math.Pi / 180
	return cx + r*float32(math.Cos(a)), cy + r*float32(math.Sin(a))
}

func ray(p *ui.Painter, cx, cy, r0, r1, deg, width float32, col s.Color) {
	x0, y0 := polar(cx, cy, r0, deg)
	x1, y1 := polar(cx, cy, r1, deg)
	path := (&ui.Path{}).MoveTo(x0, y0).LineTo(x1, y1)
	p.StrokePath(path.Cap(ui.ButtCap), width, col)
}

// Knob is a flat knob turned by dragging up and down, or with the arrow
// keys: a white cap with a dark rim and a dot at its angle, a printed scale
// lit up to the value, the value read out under it, and its label. value
// goes from 0 to 100.
func Knob(label string, value *ui.Signal[float64]) ui.Element {
	const ticks = 27
	var dial ui.Element
	ui.Column().Style(s.Width(72), s.Gap(6), s.Align(s.Center)).Children(func() {
		dial = ui.Box().Focusable().Role(ui.RoleSlider).Label(label).
			FocusRingColor(s.Palette.Focus).FocusRingOffset(-6).
			Style(s.Width(72), s.Height(72), s.Radius(999), s.Cursor(s.CursorResizeNS))

		setVal := func(next float64) {
			old := value.Peek()
			next = max(0, min(100, next))
			value.Set(next)
			if math.Round(next) != math.Round(old) {
				dial.SetChanged()
			}
		}

		var (
			dragging bool
			lastY    float32
		)
		dial.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				dragging = true
				lastY = ev.Window.Y
			case ui.PointerMove:
				if !dragging {
					return
				}
				dy := ev.Window.Y - lastY
				lastY = ev.Window.Y
				setVal(value.Peek() - float64(dy)/2)
			case ui.PointerRelease, ui.PointerCancel:
				dragging = false
			}
		})
		dial.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyUp, ui.KeyRight:
				setVal(value.Peek() + 1)
				return true
			case ui.KeyDown, ui.KeyLeft:
				setVal(value.Peek() - 1)
				return true
			}
			return false
		})

		// A tick as each tick of the scale lights or goes out.
		watchInt(func() int { return int(value.Get() * ticks / 100) }, tick)

		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			tk := theme.TokensFor(p.Theme())
			share := float32(value.Peek() / 100)
			lit := int(share * ticks)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for i := 0; i <= ticks; i++ {
				deg := -135 + float32(i)/ticks*270
				w := float32(1)
				if i%9 == 0 {
					w = 2
				}
				col := tk.Gray(s.RGB(154, 154, 150), 0.46)
				if i <= lit {
					col = tk.KeyLamp
				}
				ray(p, cx, cy, r.W/2*0.8, r.W/2, deg, w, col)
			}
		})

		var capEl ui.Element
		dial.Children(func() {
			capEl = ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute), s.Top(12), s.Left(12),
				s.Width(48), s.Height(48), s.Radius(999),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						ui.GradientFill(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.3}, Stops: []ui.GradientStop{
							{Color: tk.Gray(s.RGB(255, 255, 255), 0.45), At: 0},
							{Color: tk.Gray(s.RGB(243, 243, 242), 0.37), At: 0.7},
						}}),
						s.Shadow(
							sh(0, 0, 0, 2, tk.Gray(s.RGB(44, 44, 43), 0.12)),
							sh(0.5, 1.5, 1.5, 0, shade(tk, 0.18)),
							sh(1, 3, 5, 0, shade(tk, 0.11)),
							sh(2, 5, 9, -3, shade(tk, 0.11)),
						),
					)
				}),
			)
			capEl.Draw(func(p *ui.Painter, r ui.Rect) {
				tk := theme.TokensFor(p.Theme())
				share := float32(value.Peek() / 100)
				x, y := polar(r.X+r.W/2, r.Y+r.H/2, 15.5, share*270-135)
				dot := ui.Rect{X: x - 2.1, Y: y - 2.1, W: 4.2, H: 4.2}
				p.Shadow(dot, 2.1, 0, 0, 2, 0, tk.KeyFace.Alpha(0.55))
				p.Fill(dot, tk.Pick(tk.KeyFace, tk.KeyInk), 2.1)
			})
		})
		ui.Effect(func() {
			value.Get()
			dial.Repaint()
			capEl.Repaint()
		})
		ui.Text(func() string { return fmt.Sprintf("%.0f", value.Get()) }).Style(
			s.FontSize(15), s.FontWeight(s.Light), s.FontFeatures("tnum"), s.Padding(2, 0),
			s.Dynamic(func() s.Attr { return ui.TextShadow(0, 1, 0, theme.TokensOf().Emboss(1)) }),
		)
		Label(label)
	})
	return dial
}

// ModeDial is a rotary selector: a knurled knob whose pointer turns to one
// of the stops printed around it on a scale, chosen into selected by
// clicking a stop or the knob's side, or with the arrow keys. sweep is the
// angle the stops span, 240 when 0.
func ModeDial(label string, stops []string, selected *ui.Signal[int], sweep float32) ui.Element {
	if sweep <= 0 {
		sweep = 240
	}
	n := len(stops)
	step := float32(0)
	if n > 1 {
		step = sweep / float32(n-1)
	}
	angle := func(i int) float32 { return -sweep/2 + float32(i)*step }
	var dial ui.Element
	ui.Column().Style(s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		const size, cx, cy = 214, 107, 107
		dial = ui.Box().Role(ui.RoleRadioGroup).Label(label).Style(s.Width(size), s.Height(184))
		turn := ui.AnimateTo(func() float32 { return angle(selected.Get()) }, detentIn(220e6))

		var active bool
		pickAngle := func(win ui.Point) {
			b := dial.Bounds()
			x, y := win.X-b.X, win.Y-b.Y
			a := float32(math.Atan2(float64(x-cx), float64(-(y-cy)))) * 180 / math.Pi
			best := 0
			for i := range stops {
				if abs(angle(i)-a) < abs(angle(best)-a) {
					best = i
				}
			}
			selected.Set(best)
		}
		onDialPointer := func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				active = true
				pickAngle(ev.Window)
			case ui.PointerMove:
				if !active {
					return
				}
				pickAngle(ev.Window)
			case ui.PointerRelease, ui.PointerCancel:
				active = false
			}
		}
		dial.OnPointer(onDialPointer)

		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			tk := theme.TokensFor(p.Theme())
			// The printed scale: a tick every 6 degrees across the sweep.
			ink := tk.Gray(s.RGB(106, 105, 100), 0.70)
			for d := -sweep/2 - 3; d <= sweep/2+3; d += 6 {
				ray(p, r.X+cx, r.Y+cy, 99, 105, d, 1.1, ink)
			}
		})

		var knurlEl, capEl ui.Element
		dial.Children(func() {
			// The knob: knurled edge, a white cap and its pointer. The body, its
			// shadow and the light on its cap stay put, as on a real knob
			// under a lamp; only the knurling and the pointer turn.
			knurlEl = ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute), s.Left(cx-40), s.Top(cy-43),
				s.Width(80), s.Height(80), s.Radius(999),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						s.Background(tk.Gray(s.RGB(217, 216, 211), 0.33)),
						s.Shadow(
							sh(0, 3, 0, 0, tk.Gray(s.RGB(196, 195, 190), 0.17)),
							sh(0, 3, 0, 0.5, tk.Cast(0.1)),
							sh(0.5, 4, 2, 0, shade(tk, 0.18)),
							sh(1, 8, 14, -3, shade(tk, 0.16)),
						),
					)
				}),
			)
			knurlEl.Draw(func(p *ui.Painter, r ui.Rect) {
				tk := theme.TokensFor(p.Theme())
				t := turn.Peek()
				kx, ky := r.X+r.W/2, r.Y+r.H/2
				for d := float32(0); d < 360; d += 4 {
					ray(p, kx, ky, 36, 40, d+t, 1.2, tk.Gray(s.RGB(200, 199, 194), 0.24))
				}
			}).Children(func() {
				capEl = ui.Box().PassThrough(true).Style(
					s.Position(s.Absolute), s.Left(4), s.Top(4),
					s.Width(72), s.Height(72), s.Radius(999),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						return s.Of(
							ui.GradientFill(ui.RadialGradient{Center: ui.Point{X: 0.35, Y: 0.25}, Stops: []ui.GradientStop{
								{Color: tk.Gray(s.RGB(255, 255, 255), 0.47), At: 0},
								{Color: tk.Gray(s.RGB(233, 232, 228), 0.39), At: 0.6},
								{Color: tk.Gray(s.RGB(220, 219, 214), 0.35), At: 1},
							}}),
							s.Shadow(inSh(0, 1, 0, 0, tk.Rim(1))),
						)
					}),
				)
				capEl.Draw(func(p *ui.Painter, r ui.Rect) {
					tk := theme.TokensFor(p.Theme())
					t := turn.Peek()
					// The pointer, from 13 to 29 DIPs out, at the dial's angle.
					x0, y0 := polar(r.X+r.W/2, r.Y+r.H/2, 13.5, t)
					x1, y1 := polar(r.X+r.W/2, r.Y+r.H/2, 27.5, t)
					p.StrokePath((&ui.Path{}).MoveTo(x0, y0).LineTo(x1, y1), 3, tk.Pick(tk.KeyFace, tk.KeyInk))
				})
			})
			for i, str := range stops {
				i, str := i, str
				x, y := polar(cx, cy, 74, angle(i))
				chosen := func() bool { return selected.Get() == i }
				st := ui.RadioBase(selected, i)
				st.OnPointer(onDialPointer)
				st.FocusRingColor(s.Palette.Focus).Style(
					s.Position(s.Absolute), s.Left(x), s.Top(y),
					s.Height(20), s.Padding(0, 5), s.Radius(10),
					s.TranslatePercent(-50, -50),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						if chosen() {
							return s.Of(s.Background(tk.KeyFace), s.Shadow(sh(0, 1, 0, 0, tk.Emboss(0.6))))
						}
						return s.Of(s.Background(s.Transparent), s.Shadow(s.BoxShadow{}))
					}),
				).Children(func() {
					upperText(str).Style(
						printedAttr(8),
						s.TextColor(func() s.Color {
							tk := theme.TokensOf()
							if chosen() {
								return tk.OnKey
							}
							return legendInk(tk)
						}),
					)
				})
			}
		})
		ui.Effect(func() {
			turn.Get()
			knurlEl.Repaint()
			capEl.Repaint()
		})
		watchInt(selected.Get, tick)
	})
	return dial
}

func abs(x float32) float32 { return float32(math.Abs(float64(x))) }

// crossPath is the D-pad's cap: one outline, its outer corners rounded at
// 9 and its inner ones filleted at 4, as the kit's SVG draws it on a 108
// grid, here scaled to span DIPs from (x, y).
func crossPath(x, y, span float32) *ui.Path {
	k := span / 108
	pt := func(px, py float32) (float32, float32) { return x + px*k, y + py*k }
	p := &ui.Path{}
	p.MoveTo(pt(45, 0))
	// Each step is a line to a point, then a quarter circle round the
	// corner where the two straight edges would meet, to its end.
	steps := [][6]float32{
		{63, 0, 72, 0, 72, 9}, {72, 32, 72, 36, 76, 36}, {99, 36, 108, 36, 108, 45},
		{108, 63, 108, 72, 99, 72}, {76, 72, 72, 72, 72, 76}, {72, 99, 72, 108, 63, 108},
		{45, 108, 36, 108, 36, 99}, {36, 76, 36, 72, 32, 72}, {9, 72, 0, 72, 0, 63},
		{0, 45, 0, 36, 9, 36}, {32, 36, 36, 36, 36, 32}, {36, 9, 36, 0, 45, 0},
	}
	const c = 0.5523 // a cubic's handles for a quarter circle
	for _, st := range steps {
		x0, y0 := pt(st[0], st[1])
		cx, cy := pt(st[2], st[3])
		x1, y1 := pt(st[4], st[5])
		p.LineTo(x0, y0)
		p.CubeTo(x0+c*(cx-x0), y0+c*(cy-y0), x1+c*(cx-x1), y1+c*(cy-y1), x1, y1)
	}
	return p.Close()
}

// DPad is a four-way directional pad: one matte cross-shaped cap standing
// in a round well, rocking on its middle toward the arm pressed, as the
// kit's does: the middle sinks, the pressed end tips down to the well and
// turns from the light, the opposite end rises. Held, an arm presses again
// and again. onPress, when non-nil, is called with 'U', 'D', 'L' or 'R';
// the arrow keys press it too while it has the focus.
func DPad(label string, onPress func(dir rune)) ui.Element {
	const arm, span = 34, 102
	return ui.Box().Role(ui.RoleGroup).Label(label).Style(
		s.Width(122), s.Height(122), s.Radius(999), s.Padding(10),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: tk.Gray(s.RGB(230, 230, 226), 0.16), At: 0},
					{Color: tk.Gray(s.RGB(241, 241, 238), 0.19), At: 0.6},
					{Color: tk.Gray(s.RGB(245, 245, 243), 0.205), At: 1},
				}}),
				s.Shadow(
					inSh(0, 1.5, 3, 0, tk.Cast(0.18)),
					inSh(0, 0, 0, 0.5, tk.Cast(0.11)),
					sh(0, 1, 0, 0, tk.Emboss(1)),
					sh(0, -0.5, 0, 0, tk.Cast(0.055)),
				),
			)
		}),
	).Children(func() {
		grid := ui.Box().Style(
			s.Columns(s.Repeat(3, s.Fr(1))), s.Width(span), s.Height(span),
		)
		zones := map[rune][2]int{'U': {0, 1}, 'L': {1, 0}, 'R': {1, 2}, 'D': {2, 1}}
		names := map[rune]string{'U': "Up", 'D': "Down", 'L': "Left", 'R': "Right"}
		dirs := []rune{'U', 'L', 'R', 'D'}
		downs := map[rune]*ui.Signal[bool]{}
		var armEls [4]ui.Element

		grid.Children(func() {
			for idx, d := range dirs {
				d := d
				pos := zones[d]
				z := ui.ButtonBase().Label(names[d]).FocusRing(false).Style(
					s.Width(arm), s.Height(arm),
					s.RowStart(pos[0]+1), s.ColumnStart(pos[1]+1),
					s.Cursor(s.CursorPointer),
				)
				downs[d] = keyFeel(z, false)
				armEls[idx] = z
				if onPress != nil {
					repeating(z, func() { onPress(d) })
				}
			}
		})
		grid.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || onPress == nil {
				return false
			}
			switch k.Key {
			case ui.KeyUp:
				onPress('U')
				return true
			case ui.KeyDown:
				onPress('D')
				return true
			case ui.KeyLeft:
				onPress('L')
				return true
			case ui.KeyRight:
				onPress('R')
				return true
			}
			return false
		})

		downDir := ui.NewMemo(func() rune {
			for _, d := range dirs {
				if downs[d].Get() {
					return d
				}
			}
			return 0
		})
		rock := ui.Animation{Duration: 80 * time.Millisecond, Ease: ui.CubicBezier(0.3, 0, 0.4, 1)}
		lift := ui.AnimateTo(func() float32 {
			if downDir.Get() != 0 {
				return 1.5
			}
			return 2
		}, rock)
		shear := ui.AnimateTo(func() float32 {
			switch downDir.Get() {
			case 'L':
				return -1.4
			case 'R':
				return 1.4
			default:
				return 0
			}
		}, rock)
		stretch := ui.AnimateTo(func() float32 {
			switch downDir.Get() {
			case 'U':
				return 0.9755
			case 'D':
				return 1.0245
			default:
				return 1
			}
		}, rock)

		grid.Draw(func(p *ui.Painter, r ui.Rect) {
			tk := theme.TokensFor(p.Theme())
			curDown := downDir.Peek()
			shadeDir := float32(-1)
			switch curDown {
			case 'U':
				shadeDir = 0
			case 'D':
				shadeDir = 180
			case 'L':
				shadeDir = 270
			case 'R':
				shadeDir = 90
			}
			var focused rune
			for idx, d := range dirs {
				if armEls[idx].FocusVisible() {
					focused = d
					break
				}
			}
			cx, cy := r.X+span/2, r.Y+span/2
			// The shadow the cap casts on the well, down and to the right
			// of the light, then its black side wall.
			for _, shd := range []struct{ dx, dy, a float32 }{{1.5, 4, 0.08}, {1, 3, 0.1}, {0.5, 2, 0.14}, {0, 0.5, 0.4}} {
				p.FillPath(crossPath(r.X+shd.dx, r.Y+shd.dy, span), shade(tk, shd.a))
			}
			p.FillPath(crossPath(r.X, r.Y, span), s.RGB(10, 10, 10))
			p.Transform(ui.Translation(0, -lift.Peek()), func() {
				p.Transform(ui.Skewing(0, shear.Peek()).Around(cx, cy), func() {
					p.Transform(ui.Scaling(1, stretch.Peek()).Around(cx, cy), func() {
						cap := crossPath(r.X, r.Y, span)
						p.FillPathGradient(cap, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
							{Color: tk.Gray(s.RGB(58, 58, 56), 0.42), At: 0},
							{Color: tk.Gray(s.RGB(38, 38, 37), 0.36), At: 0.5},
							{Color: tk.Gray(s.RGB(28, 28, 27), 0.32), At: 1},
						}})
						// The pressed end in shade.
						if shadeDir >= 0 {
							p.FillPathGradient(cap, ui.LinearGradient{Angle: shadeDir, Stops: []ui.GradientStop{
								{Color: s.Transparent, At: 0.35}, {Color: s.RGBA(0, 0, 0, 0.3), At: 1},
							}})
						}
						// The chamfer round its edge: bright toward the light,
						// gone by the middle, a faint bounce at the foot.
						p.ClipPath(cap, func() {
							p.StrokePathGradient(crossPath(r.X, r.Y, span), 2.5, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
								{Color: s.RGBA(255, 255, 255, 0.34), At: 0}, {Color: s.RGBA(255, 255, 255, 0.05), At: 0.45},
								{Color: s.RGBA(255, 255, 255, 0), At: 0.7}, {Color: s.RGBA(255, 255, 255, 0.07), At: 1},
							}})
						})
						// The dish at the pivot.
						rad := float32(arm) * 0.27
						dish := (&ui.Path{}).Circle(cx, cy, rad)
						p.FillPath((&ui.Path{}).Circle(cx, cy+0.5, rad), s.RGBA(255, 255, 255, 0.12))
						p.FillPathGradient(dish, ui.LinearGradient{
							Angle: 180,
							From:  tk.Gray(s.RGB(20, 20, 19), 0.25),
							To:    tk.Gray(s.RGB(43, 43, 41), 0.36),
						})
						p.ClipPath(dish, func() {
							p.StrokePath((&ui.Path{}).Circle(cx, cy+1, rad+0.8), 2.2, s.RGBA(0, 0, 0, 0.5))
						})
						// An arrow engraved near the end of each arm.
						arrow := func(d rune, tx, ty, deg float32) {
							col := tk.Gray(s.RGB(14, 14, 13), 0.17)
							if focused == d {
								col = tk.KeyGlow
							}
							x0, y0 := polar(tx, ty, 2.5, deg)
							x1, y1 := polar(tx, ty, 3.1, deg+126)
							x2, y2 := polar(tx, ty, 3.1, deg-126)
							p.FillPath((&ui.Path{}).MoveTo(x0, y0).LineTo(x1, y1).LineTo(x2, y2).Close(), col)
						}
						arrow('U', cx, r.Y+11.5, 0)
						arrow('D', cx, r.Y+span-11.5, 180)
						arrow('L', r.X+11.5, cy, 270)
						arrow('R', r.X+span-11.5, cy, 90)
					})
				})
			})
		})
		ui.Effect(func() {
			downDir.Get()
			lift.Get()
			shear.Get()
			stretch.Get()
			for _, el := range armEls {
				el.FocusVisible()
			}
			grid.Repaint()
		})
	})
}
