package hw

import (
	"fmt"
	"math"

	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextField is a labeled text input on black glass, its caret in the key
// color's glow.
func TextField(label string, value *ui.Signal[string]) *ui.TextInputElement {
	var in *ui.TextInputElement
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		in = Input(value)
	})
	return in
}

// Input is TextField's glass alone, without its label.
func Input(value *ui.Signal[string]) *ui.TextInputElement {
	in := ui.TextInputBase(value)
	typingFeel(in.Element)
	in.FocusRingColor(s.Palette.Focus).Style(
		s.Width(s.Fill), s.Height(42), s.Padding(0, 16), s.Radius(12),
		s.Background(s.RGB(9, 9, 8)),
		s.FontSize(14),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				s.Shadow(
					inSh(0, 0, 0, 1, s.RGBA(255, 255, 255, 0.05)),
					inSh(0, 0, 10, 2, s.RGBA(255, 255, 255, 0.07)),
					inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.08)),
					inSh(0, -1, 0, 0, s.RGBA(0, 0, 0, 0.54)),
					sh(0, 1, 0, 0, tk.Emboss(1)),
					sh(0, 2, 6, -2, s.RGBA(0, 0, 0, 0.224)),
				),
				s.TextColor(tk.GlassText),
				s.SelectionColor(tk.KeyGlow.Alpha(0.3)),
				s.PlaceholderColor(tk.Dim),
			)
		}),
	)
	return blockCaret(in, value, 14, 16, func(*theme.Tokens) s.Color { return s.RGB(9, 9, 8) })
}

// Meter is a labeled level from 0 to 1, as a row of LEDs in a recessed
// track, lit in the key color up to the level.
func Meter[V ui.FloatValue](label string, value V) ui.Element {
	getVal := readFloat(value)
	clamped := func() float32 { return float32(max(0, min(1, getVal()))) }
	return ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			Caption(label)
			Value(func() string {
				return fmt.Sprintf("%d%%", int(math.Round(float64(clamped()*100))))
			})
		})
		lit := ui.AnimateTo(clamped, ui.Animation{Duration: 300e6, Ease: settle})
		track := ui.Box().Style(
			s.Width(s.Fill), s.Height(16), s.Radius(10),
			s.Dynamic(func() s.Attr { return wellAttr(theme.TokensOf()) }),
		)
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			tk := theme.TokensFor(p.Theme())
			cur := lit.Peek()
			const pitch, radius = 10, 2.4
			inner := ui.Rect{X: r.X + 5, Y: r.Y + 3, W: r.W - 10, H: r.H - 6}
			n := int(inner.W / pitch)
			for i := range n {
				cx := inner.X + float32(i)*pitch + pitch/2
				dot := ui.Rect{X: cx - radius, Y: inner.Y + inner.H/2 - radius, W: radius * 2, H: radius * 2}
				if (float32(i)+0.5)/float32(n) <= cur {
					p.Shadow(dot, radius, 0, 0, 2, 0, tk.KeyLamp.Alpha(0.55))
					p.Fill(dot, tk.KeyLamp, radius)
				} else {
					p.Fill(dot, tk.LED, radius)
				}
			}
		})
		ui.Effect(func() {
			lit.Get()
			track.Repaint()
		})
	})
}

// SliderProps set a Slider's range and printing.
type SliderProps struct {
	Min, Max float64
	// Step snaps the value; 0 leaves it free.
	Step float64
	// Format prints the value beside the label; "%.0f" when empty.
	Format string
}

// Slider is a fader: a white cap with a hairline over a dark track lit in
// the key color up to the value, over a printed scale.
func Slider(label string, value *ui.Signal[float64], p SliderProps) ui.Element {
	if p.Max == p.Min {
		p.Min, p.Max = 0, 100
	}
	if p.Format == "" {
		p.Format = "%.0f"
	}
	var sl ui.Element
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			Label(label)
			Value(func() string { return fmt.Sprintf(p.Format, value.Get()) })
		})
		sl = ui.SliderBase(value, p.Min, p.Max, ui.SliderOptions{Step: p.Step}).
			FocusRing(false).Style(
			s.Width(s.Fill), s.Height(44), s.Padding(14, 0, 22, 0),
			s.Cursor(s.CursorPointer),
		)
		// A tick each time the thumb passes a twentieth of the range.
		watchInt(func() int {
			return int((value.Get() - p.Min) / (p.Max - p.Min) * 20)
		}, tick)

		at := func() float32 {
			return float32((value.Get() - p.Min) / (p.Max - p.Min) * 100)
		}
		sl.Draw(func(pt *ui.Painter, r ui.Rect) {
			tk := theme.TokensFor(pt.Theme())
			// The scale: twenty steps, every fifth printed longer.
			for i := 0; i <= 20; i++ {
				x := r.X + r.W*float32(i)/20
				x = max(r.X+0.5, min(r.X+r.W-0.5, x))
				h := float32(4)
				if i%5 == 0 {
					h = 8
				}
				pt.Line(x, r.Y+r.H-h, x, r.Y+r.H, 1, tk.Gray(s.RGB(27, 27, 25), 0.72))
			}
		})
		sl.Children(func() {
			ui.Box().Style(
				s.Width(s.Fill), s.Height(8), s.Radius(4),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						s.Background(tk.Gray(s.RGB(28, 28, 27), 0.15)),
						s.Shadow(
							inSh(0, 1, 2, 0, s.RGBA(0, 0, 0, 0.54)),
							sh(0, 1, 0, 0, tk.Emboss(1)),
						),
					)
				}),
			).Children(func() {
				ui.Box().Style(
					s.Position(s.Absolute), s.Top(0), s.Left(0), s.Height(8), s.Radius(4),
					s.Width(func() s.Length { return s.Percent(at()) }),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						return s.Of(
							ui.GradientFill(ui.LinearGradient{Angle: 180, From: tk.KeyShade(-0.036), To: tk.KeyFace}),
							s.Shadow(sh(0, 0, 8, -1, tk.KeyFace.Alpha(0.55))),
						)
					}),
				)
				// The cap, centered on the value, with its hairline.
				ui.Box().PassThrough(true).Style(
					s.Position(s.Absolute),
					s.Left(func() s.Length { return s.Percent(at()) }),
					s.Top(-19), s.Width(30), s.Height(46), s.X(-15),
				).Children(func() {
					ui.Box().PassThrough(true).Style(
						s.Position(s.Absolute), s.Left(14.5), s.Top(0),
						s.Width(1), s.Height(46), s.Background(s.RGB(141, 140, 136)),
					)
					ui.Box().PassThrough(true).Style(
						s.Position(s.Absolute), s.Left(0), s.Top(8),
						s.Width(30), s.Height(30), s.Radius(999), s.Y(-1.5),
						s.Dynamic(func() s.Attr {
							tk := theme.TokensOf()
							shadows := []s.BoxShadow{
								inSh(0, 1, 0, 0, tk.Rim(1)),
								inSh(0, -1, 1, 0, tk.Cast(0.06)),
								sh(0, 0, 0, 0.5, tk.Cast(0.145)),
								sh(0, 3, 0, 0, tk.Gray(s.RGB(210, 210, 206), 0.2)),
								sh(0, 3, 0, 0.5, tk.Cast(0.09)),
								sh(0, 4, 2, 0, tk.Cast(0.145)),
								sh(0, 6, 10, -3, tk.Cast(0.145)),
							}
							if sl.FocusVisible() {
								shadows = append(shadows, sh(0, 0, 0, 2, tk.KeyFace))
							}
							return s.Of(
								ui.GradientFill(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.62}, Stops: []ui.GradientStop{
									{Color: tk.Gray(s.RGB(236, 236, 233), 0.40), At: 0},
									{Color: tk.Gray(s.RGB(246, 246, 244), 0.43), At: 0.46},
									{Color: tk.Gray(s.RGB(255, 255, 255), 0.47), At: 0.72},
									{Color: tk.Gray(s.RGB(241, 241, 238), 0.44), At: 1},
								}}),
								s.Shadow(shadows),
							)
						}),
					)
				})
			})
		})
	})
	return sl
}
