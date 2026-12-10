package hw

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/akring/spec01-mygo/sound"
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Progress is Meter for how far a task has gone.
func Progress[V ui.FloatValue](label string, value V) ui.Element {
	return Meter(label, value).Role(ui.RoleProgress)
}

// Select is a thumb wheel of options: the chosen one in the middle under
// printed marks, the others above and below, fading. Drag it up and down,
// click an option, or use the arrow keys, to choose into selected.
func Select(label string, options []string, selected *ui.Signal[int]) ui.Element {
	const row, height = float32(32), float32(160)
	var w ui.Element
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		w = ui.Box().Focusable().Role(ui.RoleListBox).Label(label).
			FocusRingColor(s.Palette.Focus).
			Style(
				s.Width(s.Fill), s.Height(height), s.Radius(14),
				s.Cursor(s.CursorResizeNS), s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
							{Color: tk.Gray(s.RGB(226, 225, 221), 0.17), At: 0},
							{Color: tk.Gray(s.RGB(236, 235, 232), 0.235), At: 0.3},
							{Color: tk.Gray(s.RGB(236, 235, 232), 0.235), At: 0.7},
							{Color: tk.Gray(s.RGB(226, 225, 221), 0.17), At: 1},
						}}),
						s.Shadow(
							inSh(0, 2, 4, 0, tk.Cast(0.11)),
							inSh(0, 0, 0, 1, tk.Cast(0.043)),
							sh(0, 1, 0, 0, tk.Emboss(1)),
						),
					)
				}),
			)

		// Dragged up and down, by the wheel or by an option on it, the rows
		// follow the pointer, choosing the one between the marks as they
		// pass, and settle on it when let go.
		dragOff := ui.NewSignal(float32(0))
		var (
			active, moved bool
			y0            float32
			from          int
			justDropped   bool
		)
		onWheelPointer := func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				active, moved, justDropped = true, false, false
				y0 = ev.Window.Y
				from = selected.Peek()
			case ui.PointerMove:
				if !active {
					return
				}
				if abs(ev.Window.Y-y0) > 3 {
					moved = true
				}
				if moved {
					pos := max(0, min(float32(len(options)-1), float32(from)+(y0-ev.Window.Y)/row))
					idx := int(pos + 0.5)
					selected.Set(idx)
					dragOff.Set(pos - float32(idx))
				}
			case ui.PointerRelease:
				if !active {
					return
				}
				if moved {
					justDropped = true
				}
				active, moved = false, false
				dragOff.Set(0)
			case ui.PointerCancel:
				active, moved = false, false
				dragOff.Set(0)
			}
		}
		w.OnPointer(onWheelPointer)
		w.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyDown:
				if cur := selected.Peek(); cur < len(options)-1 {
					selected.Set(cur + 1)
				}
				return true
			case ui.KeyUp:
				if cur := selected.Peek(); cur > 0 {
					selected.Set(cur - 1)
				}
				return true
			}
			return false
		})

		animAt := ui.AnimateTo(func() float32 { return float32(selected.Get()) }, ui.Animation{Duration: 200e6, Ease: settle})
		at := func() float32 { return animAt.Get() + dragOff.Get() }

		w.Draw(func(p *ui.Painter, r ui.Rect) {
			tk := theme.TokensFor(p.Theme())
			// The marks either side of the chosen row.
			y := r.Y + r.H/2
			p.Fill(ui.Rect{X: r.X + 8, Y: y - 0.5, W: 2, H: 1}, tk.KeyFace, 0)
			p.Fill(ui.Rect{X: r.X + 14, Y: y - 0.5, W: 26, H: 1.5}, tk.KeyFace, 0)
			p.Fill(ui.Rect{X: r.X + r.W - 40, Y: y - 0.5, W: 26, H: 1.5}, tk.KeyFace, 0)
			p.Fill(ui.Rect{X: r.X + r.W - 10, Y: y - 0.5, W: 2, H: 1}, tk.KeyFace, 0)
			// Ridges along the sides.
			for i := 0; i < 12; i++ {
				yy := r.Y + 10 + float32(i)*12.5
				p.Fill(ui.Rect{X: r.X + 1, Y: yy, W: 2, H: 1}, tk.Cast(0.12), 0)
				p.Fill(ui.Rect{X: r.X + r.W - 3, Y: yy, W: 2, H: 1}, tk.Cast(0.12), 0)
			}
		})
		w.Children(func() {
			for i, o := range options {
				i, o := i, o
				chosen := func() bool { return selected.Get() == i }
				b := ui.ButtonBase().FocusRing(false).Role(ui.RoleOption).AccessSelected(chosen)
				b.OnPointer(onWheelPointer)
				b.OnClick(func() {
					// The release that ends a drag is no choice.
					if justDropped {
						justDropped = false
						return
					}
					selected.Set(i)
				})
				b.Style(
					s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(row),
					s.Align(s.Center), s.Justify(s.Center),
					s.Top(func() s.Length { return s.Px(height/2 - row/2 + (float32(i)-at())*row) }),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						off := float32(i) - at()
						if off < -3 || off > 3 {
							return s.Opacity(0)
						}
						if chosen() {
							return s.Of(s.TextColor(tk.KeyInk), s.FontWeight(s.Semibold), s.Opacity(1))
						}
						d := min(1, abs(off)/2.5)
						return s.Of(
							s.TextColor(tk.Gray(s.RGB(138, 137, 132), 0.68)),
							s.FontWeight(s.Medium),
							s.Opacity(1-0.75*d),
						)
					}),
				).Children(func() {
					ui.Text(o).Style(s.FontSize(13), s.SingleLine(true))
				})
			}
		})
		watchInt(selected.Get, tick)
	})
	return w
}

// DateSetter sets a date as a watch does: a black screen shows the year,
// month and day, the field being set lit, and the month as a grid of dots;
// a jog wheel beside it turns the field by dragging around it or with the
// arrow keys, and its center key moves to the next field.
func DateSetter(label string, date *ui.Signal[time.Time]) ui.Element {
	field := ui.NewSignal(0)
	step := func(d int) {
		cur := date.Peek()
		y, m, day := cur.Date()
		switch field.Peek() {
		case 0:
			y += d
		case 1:
			m = time.Month((int(m)-1+d+12)%12 + 1)
		default:
			n := daysIn(y, m)
			day = (day-1+d+n)%n + 1
		}
		day = min(day, daysIn(y, m))
		date.Set(time.Date(y, m, day, 0, 0, 0, 0, cur.Location()))
		tick()
	}
	return ui.Row().Role(ui.RoleGroup).Label(label).Style(
		s.Width(s.Fill), s.Gap(18), s.Align(s.Center),
	).Children(func() {
		ui.Column().Style(
			s.Grow(1), s.Padding(12, 14), s.Gap(8), s.Radius(10), s.BorderWidth(2),
			s.TextColor(s.RGB(242, 242, 238)),
			ui.TextShadow(0, 0, 6, s.RGBA(255, 255, 255, 0.3)),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(
					s.BorderColor(tk.Gray(s.RGB(26, 25, 24), 0.11)),
					ui.GradientFill(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0}, Stops: []ui.GradientStop{
						{Color: tk.Gray(s.RGB(18, 18, 17), 0.14), At: 0.5},
						{Color: tk.Gray(s.RGB(28, 28, 27), 0.165), At: 0.8},
						{Color: tk.Gray(s.RGB(38, 38, 36), 0.195), At: 1},
					}}),
					s.Shadow(
						inSh(0, 0, 0, 1, s.RGBA(255, 255, 255, 0.04)),
						inSh(0, 0, 12, 2, s.RGBA(255, 255, 255, 0.05)),
						inSh(0, -1, 0, 0, s.RGBA(0, 0, 0, 0.54)),
						sh(0, 1, 0, 0, tk.Emboss(1)),
						sh(0, 2, 6, -2, s.RGBA(0, 0, 0, 0.224)),
					),
				)
			}),
		).Children(func() {
			tagStyle := s.Of(s.FontSize(9), s.LetterSpacing(1.2), s.TextColor(s.RGBA(242, 242, 238, 0.55)))
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				upperText("Set date").Style(tagStyle)
				upperText(func() string { return date.Get().Weekday().String()[:3] }).Style(tagStyle)
			})
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				names := []string{"Year", "Month", "Day"}
				for i, name := range names {
					i, name := i, name
					if i > 0 {
						ui.Text("·").Style(s.FontSize(23.9), s.FontWeight(s.Light), s.TextColor(s.RGBA(242, 242, 238, 0.4)))
					}
					f := ui.ButtonBase().Role(ui.RoleSlider).Label(name).FocusRing(false).
						OnClick(func() { field.Set(i) }).
						Style(
							s.Padding(2, 3), s.Radius(2), s.Cursor(s.CursorPointer),
							s.Dynamic(func() s.Attr {
								tk := theme.TokensOf()
								if field.Get() == i {
									return s.Of(
										s.Background(tk.KeyGlow),
										s.Shadow(sh(0, 0, 8, 0, tk.KeyGlow.Alpha(0.45))),
										s.TextColor(s.Oklch(0.18, 0, 0)),
									)
								}
								return s.Of(
									s.Background(s.Transparent),
									s.Shadow(s.BoxShadow{}),
									s.TextColor(s.RGB(242, 242, 238)),
								)
							}),
						)
					f.Children(func() {
						ui.Text(func() string {
							d := date.Get()
							switch i {
							case 0:
								return fmt.Sprintf("%04d", d.Year())
							case 1:
								return fmt.Sprintf("%02d", int(d.Month()))
							default:
								return fmt.Sprintf("%02d", d.Day())
							}
						}).Style(s.FontSize(23.9), s.FontWeight(s.Light), s.FontFeatures("tnum"), s.SingleLine(true))
					})
				}
			})
			// The month: a dot for each day, the date lit.
			cal := ui.Box().Style(s.Width(7*6+6*3), s.Height(6*6+5*3))
			cal.Draw(func(p *ui.Painter, r ui.Rect) {
				tk := theme.TokensFor(p.Theme())
				y, m, d := date.Peek().Date()
				first := int(time.Date(y, m, 1, 0, 0, 0, 0, time.UTC).Weekday())
				n := daysIn(y, m)
				for i := 0; i < n; i++ {
					cell := first + i
					x := r.X + float32(cell%7)*9
					yy := r.Y + float32(cell/7)*9
					rc := ui.Rect{X: x, Y: yy, W: 6, H: 6}
					if i+1 == d {
						p.Shadow(rc, 1, 0, 0, 6, 0, tk.KeyGlow.Alpha(0.7))
						p.Fill(rc, tk.KeyGlow, 1)
					} else {
						p.Fill(rc, s.RGBA(242, 242, 238, 0.18), 1)
					}
				}
			})
			ui.Effect(func() {
				date.Get()
				cal.Repaint()
			})
		})

		// The jog wheel.
		turn := ui.NewSignal(float32(0))
		var (
			dragging     bool
			lastX, lastY float32
			rest         float32
		)
		jog := ui.Box().Focusable().Role(ui.RoleSlider).Label(label).
			FocusRingColor(s.Palette.Focus).
			Style(
				s.Width(112), s.Height(112), s.Radius(999),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorGrab),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						ui.GradientFill(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.3}, Stops: []ui.GradientStop{
							{Color: tk.Gray(s.RGB(255, 255, 255), 0.46), At: 0},
							{Color: tk.Gray(s.RGB(239, 239, 236), 0.40), At: 0.65},
							{Color: tk.Gray(s.RGB(226, 226, 222), 0.35), At: 1},
						}}),
						s.Shadow(
							inSh(0, 1, 0, 0, tk.Rim(1)),
							inSh(0, -2, 4, 0, tk.Cast(0.07)),
							sh(0, 0, 0, 1, tk.Cast(0.055)),
							sh(0, 3, 0, 0, tk.LightEdge),
							sh(0, 4, 2, 0, tk.Cast(0.07)),
							sh(0, 16, 22, -8, tk.Cast(0.27)),
						),
					)
				}),
			)
		jog.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				dragging = true
				lastX, lastY = ev.X, ev.Y
			case ui.PointerMove:
				if !dragging {
					return
				}
				dx, dy := ev.X-lastX, ev.Y-lastY
				lastX, lastY = ev.X, ev.Y
				// Around the wheel: up on the right or down on the left turns it on.
				delta := (dx*(56-ev.Y) + dy*(ev.X-56)) / 56 * 1.2
				turn.Set(turn.Peek() + delta)
				rest += delta
				for rest >= 15 {
					step(1)
					rest -= 15
				}
				for rest <= -15 {
					step(-1)
					rest += 15
				}
			case ui.PointerRelease, ui.PointerCancel:
				dragging = false
			}
		})
		jog.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyUp, ui.KeyRight:
				step(1)
				turn.Set(turn.Peek() + 15)
				return true
			case ui.KeyDown, ui.KeyLeft:
				step(-1)
				turn.Set(turn.Peek() - 15)
				return true
			}
			return false
		})
		jog.Draw(func(p *ui.Painter, r ui.Rect) {
			tk := theme.TokensFor(p.Theme())
			spin := turn.Peek()
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for a := float32(0); a < 360; a += 6 {
				ray(p, cx, cy, 36, 49, a+spin, 1.2, tk.Cast(0.1))
			}
		})
		ui.Effect(func() {
			turn.Get()
			jog.Repaint()
		})
		jog.Children(func() {
			b := ui.ButtonBase().Label("Next field").FocusRingColor(s.Palette.Focus)
			down := keyFeel(b, true)
			b.OnClick(func() { field.Set((field.Peek() + 1) % 3) })
			b.Style(
				s.Width(48), s.Height(48), s.Radius(999),
				s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer), s.TextColor(s.RGB(241, 241, 238)),
				ui.GradientFill(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.3}, Stops: []ui.GradientStop{
					{Color: s.RGB(74, 74, 69), At: 0}, {Color: s.RGB(42, 42, 40), At: 0.7},
				}}),
				s.Dynamic(func() s.Attr {
					if down.Get() {
						return s.Of(
							s.Y(1.5),
							s.Shadow(
								inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.2)),
								inSh(0, -2, 3, 0, s.RGBA(0, 0, 0, 0.36)),
								sh(0, 0.5, 0, 0, s.RGB(18, 18, 17)),
							),
						)
					}
					return s.Of(
						s.Y(0),
						s.Shadow(
							inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.2)),
							inSh(0, -2, 3, 0, s.RGBA(0, 0, 0, 0.36)),
							sh(0, 2, 0, 0, s.RGB(18, 18, 17)),
							sh(0, 4, 6, 0, s.RGBA(0, 0, 0, 0.314)),
						),
					)
				}),
			).Children(func() {
				ui.Text("SET").Style(printedAttr(10))
			})
		})
	})
}

func daysIn(y int, m time.Month) int {
	return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// ListColumn is a column of an ItemList.
type ListColumn struct {
	Label string
	// Width is the column's width; 0 makes it take the room left.
	Width float32
	// End aligns the column to its end, as for numbers.
	End bool
}

// ItemList is rows in columns on a gray LCD, with one chosen row marked by
// dashes at its ends and printed bold. cell returns the text of a row's
// column. progress, when 0 to 1, shades the chosen row that far, as a
// track playing; a negative progress shows none.
func ItemList(label string, columns []ListColumn, rows int, cell func(row, col int) string, selected *ui.Signal[int], progress float32) ui.Element {
	line := func(e ui.Element, children func(col int)) {
		e.Style(s.Width(s.Fill), s.Padding(0, 24), s.Gap(12), s.Align(s.Center)).Children(func() {
			for i, col := range columns {
				i, col := i, col
				var colStyle s.Attr
				if col.Width > 0 {
					colStyle = s.Width(col.Width)
				} else {
					colStyle = s.Of(s.Grow(1), s.Basis(0))
				}
				if col.End {
					colStyle = s.Of(colStyle, s.Justify(s.End))
				}
				ui.Row().Style(colStyle).Children(func() { children(i) })
			}
		})
	}
	return ui.Column().Style(
		s.Width(s.Fill), s.Padding(6, 10, 8, 10), s.Radius(10),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: tk.LCDTop, At: 0}, {Color: tk.LCDMid, At: 0.35}, {Color: tk.LCDFoot, At: 1},
				}}),
				s.Shadow(
					inSh(0, 1, 3, 0, s.RGBA(0, 0, 0, 0.22)),
					inSh(0, 0, 0, 0.5, s.RGBA(0, 0, 0, 0.15)),
					sh(0, 0, 0, 4, tk.Gray(s.RGB(242, 242, 240), 0.36)),
					sh(0, 0, 0, 4.5, tk.Cast(0.055)),
				),
				s.TextColor(tk.LCDPrint),
			)
		}),
	).Children(func() {
		hdr := ui.Row().Style(
			s.Height(24), s.BorderWidth(0, 0, 1, 0), s.BorderStyle(s.Dashed),
			s.BorderColor(func() s.Color { return theme.TokensOf().LCDPrint.Alpha(0.22) }),
		)
		line(hdr, func(i int) {
			upperText(columns[i].Label).Style(
				s.FontSize(7.5), s.FontWeight(s.Medium), s.LetterSpacing(1), s.SingleLine(true),
				s.TextColor(func() s.Color { return theme.TokensOf().LCDPrint.Alpha(0.6) }),
			)
		})
		ui.Column().Role(ui.RoleListBox).Label(label).Style(s.Width(s.Fill)).Children(func() {
			for r := 0; r < rows; r++ {
				r := r
				chosen := func() bool { return selected.Get() == r }
				b := ui.ButtonBase().Role(ui.RoleOption).AccessSelected(chosen).
					FocusRingOffset(-2).FocusRingColor(s.Palette.Focus).
					OnClick(func() {
						if selected.Peek() != r {
							blip()
						}
						selected.Set(r)
					})
				b.Style(
					s.Height(32), s.Radius(3), s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						if chosen() {
							return s.Of(s.TextColor(tk.LCDInk), s.FontWeight(s.Semibold))
						}
						return s.Of(s.TextColor(tk.LCDPrint.Alpha(0.55)), s.FontWeight(s.Regular))
					}),
				)
				b.Children(func() {
					ui.Show(chosen, func() {
						ui.Box().Style(
							s.Position(s.Absolute), s.Left(4), s.Top(15.25), s.Width(12), s.Height(1.5),
							s.Background(func() s.Color { return theme.TokensOf().LCDInk }),
						)
						ui.Box().Style(
							s.Position(s.Absolute), s.Right(4), s.Top(15.25), s.Width(12), s.Height(1.5),
							s.Background(func() s.Color { return theme.TokensOf().LCDInk }),
						)
						if progress >= 0 {
							ui.Box().Style(
								s.Position(s.Absolute), s.Left(20), s.Top(3), s.Bottom(3), s.Radius(1.5),
								s.Width(s.Percent(max(0, min(1, progress))*90)),
								s.Background(func() s.Color { return theme.TokensOf().LCDPrint.Alpha(0.07) }),
							)
						}
					})
				})
				line(b, func(i int) {
					ui.Text(cell(r, i)).Style(
						s.FontSize(11.5), s.SingleLine(true), s.Ellipsis(""),
						s.Dynamic(func() s.Attr {
							return ui.TextShadow(0.25, 1, 0, theme.TokensOf().LCDPrint.Alpha(0.14))
						}),
					)
				})
			}
		})
	})
}

var (
	codeTokens  = regexp.MustCompile(`(//.*$)|("(?:\\.|[^"])*"|'(?:\\.|[^'])*'|` + "`[^`]*`" + `)|\b(import|from|export|const|let|var|func|function|return|if|else|for|range|while|await|async|new|type|interface|struct|package|extends|class|default|true|false|nil|null)\b|\b(\d+(?:\.\d+)?)\b`)
	codeComment = s.RGBA(242, 242, 238, 0.4)
	codeString  = s.Oklch(0.8, 0.13, 70)
	codeKeyword = s.Oklch(0.78, 0.11, 235)
	codeNumber  = s.Oklch(0.8, 0.12, 150)

	codeBgGrad = ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0}, Stops: []ui.GradientStop{
		{Color: s.RGB(22, 22, 21), At: 0}, {Color: s.RGB(5, 5, 5), At: 0.7},
	}}
	copyTabGrad = ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
		{Color: s.RGB(18, 18, 17), At: 0}, {Color: s.RGB(58, 58, 56), At: 0.55}, {Color: s.RGB(35, 35, 34), At: 1},
	}}
)

// CodeBlock shows code on a black screen, with line numbers, its language
// printed above, and a copy tab at its side that copies it. Attach OnChange
// on the returned Element (or pass an optional onCopy callback) to react
// when the code is copied.
func CodeBlock(label, code string, onCopy ...func()) ui.Element {
	c := ui.Current()
	var e ui.Element
	e = ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(0, 8, 0, 0)).Children(func() {
		if label != "" {
			upperText(label).Style(printedAttr(10), s.TextColor(s.Palette.TextMuted))
		}
		ui.Box().Style(s.Width(s.Fill)).Children(func() {
			ui.Column().Selectable().Style(
				s.Width(s.Fill), s.Padding(14, 16, 16, 16),
				ui.GradientFill(codeBgGrad),
				s.TextColor(s.RGB(242, 242, 238)),
				ui.TextShadow(0, 0, 6, s.RGBA(255, 255, 255, 0.35)),
				s.LineHeight(1.65),
			).Children(func() {
				for i, l := range strings.Split(strings.TrimRight(code, "\n"), "\n") {
					spans := []ui.Span{{Text: fmt.Sprintf("%-4d", i+1), Style: s.TextColor(s.RGBA(242, 242, 238, 0.35))}}
					spans = append(spans, highlight(l)...)
					ui.Spans(spans).Style(s.FontSize(12))
				}
			})
			b := ui.ButtonBase().Label("Copy code").FocusRingColor(s.Palette.Focus)
			down := keyFeel(b, false)
			b.OnClick(func() {
				c.WriteClipboard(code)
				sound.Play(sound.Success)
				e.SetChanged()
				for _, fn := range onCopy {
					if fn != nil {
						fn()
					}
				}
			})
			b.Style(
				s.Position(s.Absolute), s.Top(30), s.Right(-9),
				s.Width(9), s.Height(44), s.Radius(0, 4, 4, 0),
				s.Cursor(s.CursorPointer),
				ui.GradientFill(copyTabGrad),
				s.X(func() float32 {
					if down.Get() {
						return -2
					}
					return 0
				}),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Shadow(
						inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.12)),
						sh(1, 0, 0, 0, s.RGB(12, 12, 11)),
						sh(2, 2, 3, 0, shade(tk, 0.35)),
					)
				}),
			)
		})
	})
	return e
}

func highlight(line string) []ui.Span {
	var out []ui.Span
	last := 0
	for _, m := range codeTokens.FindAllStringSubmatchIndex(line, -1) {
		if m[0] > last {
			out = append(out, ui.Span{Text: line[last:m[0]]})
		}
		col := codeNumber
		switch {
		case m[2] >= 0:
			col = codeComment
		case m[4] >= 0:
			col = codeString
		case m[6] >= 0:
			col = codeKeyword
		}
		out = append(out, ui.Span{Text: line[m[0]:m[1]], Style: s.TextColor(col)})
		last = m[1]
	}
	if last < len(line) {
		out = append(out, ui.Span{Text: line[last:]})
	}
	if len(out) == 0 {
		out = append(out, ui.Span{Text: " "})
	}
	return out
}

// ScrollArea is a scrolling panel with its own slim scrollbar in the key
// color, height tall, which body fills.
func ScrollArea(height float32, body func()) ui.Element {
	return ui.ScrollView().Scrollbars(true).
		ScrollbarStyle(ui.ScrollbarStyle{TrackWidth: 10, ThumbWidth: 4, MinLength: 24}).
		Style(
			s.Width(s.Fill), s.Height(height), s.Radius(4),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(
					s.Background(tk.Gray(s.RGB(247, 246, 243), 0.22)),
					s.Shadow(inSh(0, 0, 0, 1, tk.Gray(s.RGB(201, 201, 197), 0.36))),
				)
			}),
		).Children(body)
}

// ScrollRow is a line of a ScrollArea, ruled under.
func ScrollRow(text string) ui.Element {
	return ui.Text(text).Style(
		s.Width(s.Fill), s.Padding(8, 12), s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(func() s.Color {
			return theme.TokensOf().Gray(s.RGB(207, 207, 203), 0.33)
		}),
	)
}

// Resizable splits two panels by a handle dragged across, or stepped with
// the arrow keys, under a printed ruler. split is the first panel's share,
// from 0.2 to 0.8.
func Resizable(split *ui.Signal[float32], first, second func()) ui.Element {
	clamp := func(v float32) float32 { return max(0.2, min(0.8, v)) }
	panel := func(share func() float32, body func()) {
		ui.Column().Style(
			s.Grow(share), s.Basis(0), s.Height(82), s.Radius(10),
			s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(wellAttr(tk), s.TextColor(tk.Gray(s.RGB(95, 94, 89), 0.78)))
			}),
		).Children(body)
	}
	var row ui.Element
	ui.Column().Style(s.Width(s.Fill), s.Padding(14, 0, 0, 0)).Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(8),
		).Draw(func(p *ui.Painter, r ui.Rect) {
			tk := theme.TokensFor(p.Theme())
			for i := 0; i <= 26; i++ {
				x := r.X + r.W*float32(i)/26
				x = max(r.X+0.5, min(r.X+r.W-0.5, x))
				h, col := float32(4), tk.Gray(s.RGB(169, 167, 161), 0.46)
				if i%5 == 0 {
					h, col = 8, tk.Gray(s.RGB(29, 29, 28), 0.78)
				}
				p.Line(x, r.Y+r.H-h, x, r.Y+r.H, 1, col)
			}
		})
		row = ui.Row().Style(s.Width(s.Fill)).Children(func() {
			panel(func() float32 { return clamp(split.Get()) }, first)
			h := ui.Box().Focusable().Role(ui.RoleSeparator).Label("Resize").
				FocusRingColor(s.Palette.Focus).
				Style(s.Width(12), s.Height(82), s.Margin(0, 1), s.Cursor(s.CursorResizeEW))
			var (
				dragging bool
				lastX    float32
			)
			h.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button != 0 {
						return
					}
					dragging = true
					lastX = ev.Window.X
				case ui.PointerMove:
					if !dragging {
						return
					}
					dx := ev.Window.X - lastX
					lastX = ev.Window.X
					w := float32(360)
					if b := row.Bounds(); b.W > 0 {
						w = b.W
					}
					split.Set(clamp(split.Peek() + dx/w))
				case ui.PointerRelease, ui.PointerCancel:
					dragging = false
				}
			})
			watchInt(func() int { return int(clamp(split.Get()) * 20) }, tick)
			h.OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				switch k.Key {
				case ui.KeyLeft:
					split.Set(clamp(split.Peek() - 0.05))
					return true
				case ui.KeyRight:
					split.Set(clamp(split.Peek() + 0.05))
					return true
				}
				return false
			})
			h.Children(func() {
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(5), s.Top(6), s.Bottom(6),
					s.Width(2), s.Radius(2),
					s.Background(func() s.Color { return theme.TokensOf().Gray(s.RGB(28, 28, 27), 0.13) }),
					s.Shadow(inSh(0, 1, 2, 0, s.RGBA(0, 0, 0, 0.54))),
				)
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(3), s.Top(24),
					s.Width(6), s.Height(34), s.Radius(1.5),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						return s.Of(
							ui.GradientFill(ui.LinearGradient{
								Angle: 0,
								From:  tk.Gray(s.RGB(255, 255, 255), 0.46),
								To:    tk.Gray(s.RGB(240, 240, 238), 0.52),
							}),
							s.Shadow(
								sh(0, 0, 0, 0.5, tk.Cast(0.16)),
								sh(0, 1, 1.5, 0, tk.Cast(0.145)),
								sh(0, 3, 6, -2, tk.Cast(0.16)),
							),
						)
					}),
				).Draw(func(p *ui.Painter, r ui.Rect) {
					tk := theme.TokensFor(p.Theme())
					for y := r.Y + 4; y < r.Y+r.H-4; y += 5 {
						p.Fill(ui.Rect{X: r.X + 1, Y: y, W: r.W - 2, H: 1}, tk.Cast(0.14), 0)
					}
				})
			})
			panel(func() float32 { return 1 - clamp(split.Get()) }, second)
		})
	})
	return row
}

// PanelLabel prints a short name in a Resizable's panel.
func PanelLabel(text string) ui.Element {
	return upperText(text).Style(printedAttr(8.5))
}
