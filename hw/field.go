package hw

import (
	"fmt"
	"math"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// TextField is a labeled text input on black glass, its caret in the key
// color's glow. It edits value and reports Changed as a text input does.
func TextField(c *ui.Context, label string, value *string) ui.Element {
	var in ui.Element
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		in = Input(c, value)
	})
	return in
}

// Input is TextField's glass alone, without its label.
func Input(c *ui.Context, value *string) ui.Element {
	tk := theme.TokensOf(c)
	in := typingFeel(ui.TextInputBase(c, value)).FillWidth().Height(42).PaddingX(16).Radius(tk.FieldRadius).
		Background(ui.RGB(9, 9, 8)).
		InsetShadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.05)).
		InsetShadow(0, 0, 10, 2, ui.RGBA(255, 255, 255, 0.07)).
		InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.08)).
		InsetShadow(0, -1, 0, 0, ui.RGBA(0, 0, 0, 0.54)).
		Shadow(0, 1, 0, 0, tk.Emboss(1)).
		Shadow(0, 2, 6, -2, ui.RGBA(0, 0, 0, 0.224)).
		FontSize(14).TextColor(tk.GlassText).CaretColor(tk.KeyGlow).
		SelectionColor(tk.KeyGlow.Alpha(0.3)).PlaceholderColor(tk.Dim).
		FocusRingColor(tk.KeyFace)
	return blockCaret(c, in, *value, 14, 16, ui.RGB(9, 9, 8))
}

// Meter is a labeled level from 0 to 1, as a row of LEDs in a recessed
// track, lit in the key color up to the level.
func Meter(c *ui.Context, label string, value float32) ui.Element {
	tk := theme.TokensOf(c)
	value = max(0, min(1, value))
	return ui.Column(c).FillWidth().Gap(10).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			Caption(c, label)
			Value(c, fmt.Sprintf("%d%%", int(math.Round(float64(value*100)))))
		})
		track := well(ui.Box(c).FillWidth().Height(16).Radius(10), tk)
		lit := track.AnimateTo("level", value, ui.Animation{Duration: 300e6, Ease: settle})
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			const pitch, radius = 10, 2.4
			inner := ui.Rect{X: r.X + 5, Y: r.Y + 3, W: r.W - 10, H: r.H - 6}
			n := int(inner.W / pitch)
			for i := range n {
				cx := inner.X + float32(i)*pitch + pitch/2
				dot := ui.Rect{X: cx - radius, Y: inner.Y + inner.H/2 - radius, W: radius * 2, H: radius * 2}
				if (float32(i)+0.5)/float32(n) <= lit {
					p.Shadow(dot, radius, 0, 0, 2, 0, tk.KeyLamp.Alpha(0.55))
					p.Fill(dot, tk.KeyLamp, radius)
				} else {
					p.Fill(dot, tk.LED, radius)
				}
			}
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
// the key color up to the value, over a printed scale. It sets value and
// reports Changed as a slider does.
func Slider(c *ui.Context, label string, value *float64, p SliderProps) ui.Element {
	tk := theme.TokensOf(c)
	if p.Max == p.Min {
		p.Min, p.Max = 0, 100
	}
	if p.Format == "" {
		p.Format = "%.0f"
	}
	var s ui.Element
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			Label(c, label)
			Value(c, fmt.Sprintf(p.Format, *value))
		})
		s = ui.SliderBase(c, value, p.Min, p.Max).FillWidth().Height(44).Padding(14, 0, 22, 0).
			Cursor(ui.CursorPointer).FocusRing(false)
		if p.Step > 0 {
			s.Step(p.Step)
		}
		// A tick each time the thumb passes a twentieth of the range.
		if watch(s, int((*value-p.Min)/(p.Max-p.Min)*20)) {
			tick()
		}
		at := float32((*value - p.Min) / (p.Max - p.Min) * 100)
		focused := s.FocusVisible()
		s.Draw(func(pt *ui.Painter, r ui.Rect) {
			// The scale: twenty steps, every fifth printed longer.
			for i := 0; i <= 20; i++ {
				x := r.X + r.W*float32(i)/20
				x = max(r.X+0.5, min(r.X+r.W-0.5, x))
				h := float32(4)
				if i%5 == 0 {
					h = 8
				}
				pt.Line(x, r.Y+r.H-h, x, r.Y+r.H, 1, tk.Gray(ui.RGB(27, 27, 25), 0.72))
			}
		})
		s.Children(func() {
			ui.Box(c).FillWidth().Height(8).Radius(4).Background(tk.Gray(ui.RGB(28, 28, 27), 0.15)).
				InsetShadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.54)).
				Shadow(0, 1, 0, 0, tk.Emboss(1)).
				Children(func() {
					ui.Box(c).Absolute().Top(0).Left(0).Height(8).WidthPercent(at).Radius(4).
						LinearGradient(ui.LinearGradient{Angle: 180, From: tk.KeyShade(-0.036), To: tk.KeyFace}).
						Shadow(0, 0, 8, -1, tk.KeyFace.Alpha(0.55))
					// The cap, centered on the value, with its hairline.
					ui.Box(c).Absolute().LeftPercent(at).Top(-19).Size(30, 46).Translate(-15, 0).
						PassThrough().Children(func() {
						ui.Box(c).Absolute().Left(14.5).Top(0).Size(1, 46).Background(ui.RGB(141, 140, 136)).PassThrough()
						knob := ui.Box(c).Absolute().Left(0).Top(8).Size(30, 30).Radius(999).Translate(0, -1.5).PassThrough().
							RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.62}, Stops: []ui.GradientStop{
								{Color: tk.Gray(ui.RGB(236, 236, 233), 0.40), At: 0},
								{Color: tk.Gray(ui.RGB(246, 246, 244), 0.43), At: 0.46},
								{Color: tk.Gray(ui.RGB(255, 255, 255), 0.47), At: 0.72},
								{Color: tk.Gray(ui.RGB(241, 241, 238), 0.44), At: 1},
							}}).
							InsetShadow(0, 1, 0, 0, tk.Rim(1)).
							InsetShadow(0, -1, 1, 0, tk.Cast(0.06)).
							Shadow(0, 0, 0, 0.5, tk.Cast(0.145)).
							Shadow(0, 3, 0, 0, tk.Gray(ui.RGB(210, 210, 206), 0.2)).
							Shadow(0, 3, 0, 0.5, tk.Cast(0.09)).
							Shadow(0, 4, 2, 0, tk.Cast(0.145)).
							Shadow(0, 6, 10, -3, tk.Cast(0.145))
						if focused {
							knob.Shadow(0, 0, 0, 2, tk.KeyFace)
						}
					})
				})
		})
	})
	return s
}
