package hw

import (
	"strings"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Size picks one of three sizes of a component.
type Size int

const (
	Medium Size = iota
	Small
	Large
)

// LcdProps style an Lcd.
type LcdProps struct {
	// Tag is printed small on the glass, above the reading.
	Tag  string
	Size Size
}

// Lcd is a gray reflective LCD, as on a calculator or a kitchen timer: a
// recessed window of gray glass with dark print. body builds the reading,
// as LcdDigits.
func Lcd(c *ui.Context, p LcdProps, body func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).FillWidth().
		LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: tk.LCDTop, At: 0}, {Color: tk.LCDMid, At: 0.35}, {Color: tk.LCDFoot, At: 1},
		}}).
		InsetShadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.25)).
		InsetShadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.15)).
		Shadow(0, 1, 0, 0, tk.Emboss(1)).
		TextColor(tk.LCDPrint).LetterSpacing(0.48)
	switch p.Size {
	case Small:
		e.Gap(3).Padding(5, 8, 4, 8).Radius(4)
	case Large:
		e.Gap(8).Padding(14, 20, 12, 20).Radius(10)
	default:
		e.Gap(6).Padding(10, 14, 9, 14).Radius(7)
	}
	return e.Children(func() {
		if p.Tag != "" {
			ui.Text(c, strings.ToUpper(p.Tag)).FontSize(8).LetterSpacing(1.12).
				TextColor(tk.LCDPrint.Alpha(0.6)).SingleLine()
		}
		// The digits take the size of the Lcd they are on. Views build on
		// the main thread, one at a time.
		outer := lcdSize
		lcdSize = p.Size
		ui.Column(c).Children(body)
		lcdSize = outer
	})
}

// lcdSize is the size of the Lcd being built.
var lcdSize Size

// LcdDigits prints value in seven-segment style digits on an Lcd, with the
// unlit segments faintly behind them: ghost, or every digit of value as 8
// when ghost is empty.
func LcdDigits(c *ui.Context, value, ghost string) ui.Element {
	tk := theme.TokensOf(c)
	if ghost == "" {
		ghost = strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return '8'
			}
			return r
		}, value)
	}
	size, weight := float32(26), 400
	switch lcdSize {
	case Small:
		size = 14
	case Large:
		size, weight = 48, 300
	}
	digits := func(s string, col ui.Color) ui.Element {
		return ui.Text(c, s).FontSize(size).FontWeight(weight).LineHeight(1).
			LetterSpacing(size * 0.02).FontFeatures("tnum").TextColor(col).SingleLine()
	}
	return ui.Box(c).Children(func() {
		digits(ghost, tk.LCDPrint.Alpha(0.07))
		digits(value, tk.LCDPrint).Absolute().Top(0).Left(0)
	})
}

// BarGraph is a segmented LED level meter on a small dark screen: a column
// for each value from 0 to 1, lit from the foot up in whole segments of
// segments, the unlit ones showing faintly.
func BarGraph(c *ui.Context, values []float32, segments int) ui.Element {
	tk := theme.TokensOf(c)
	if segments <= 0 {
		segments = 18
	}
	const pitch, seg, gap = 4, 2, 3
	h := float32(pitch * segments)
	return screen(c, ui.Box(c)).FillWidth().Padding(14, 14, 12, 14).Children(func() {
		ui.Box(c).FillWidth().Height(h).Draw(func(p *ui.Painter, r ui.Rect) {
			n := len(values)
			if n == 0 {
				return
			}
			w := (r.W - gap*float32(n-1)) / float32(n)
			ghost := ui.RGBA(242, 242, 238, 0.07)
			for i, v := range values {
				x := r.X + float32(i)*(w+gap)
				lit := int(max(0, min(1, v))*float32(segments) + 0.5)
				for s := range segments {
					y := r.Y + r.H - float32(s*pitch) - seg
					cell := ui.Rect{X: x, Y: y, W: w, H: seg}
					if s < lit {
						p.Shadow(cell, 0, 0, 0, 5, 0, tk.KeyGlow.Alpha(0.45))
						p.Shadow(cell, 0, 0, 0, 1.5, 0, tk.KeyGlow.Alpha(0.8))
						p.Fill(cell, tk.KeyGlow, 0)
					} else {
						p.Fill(cell, ghost, 0)
					}
				}
			}
		})
	})
}

// screen gives e the kit's black screen glass.
func screen(c *ui.Context, e ui.Element) ui.Element {
	tk := theme.TokensOf(c)
	return e.Radius(8).
		RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0}, Stops: []ui.GradientStop{
			{Color: tk.Gray(ui.Hex("#121211"), 0.14), At: 0.5},
			{Color: tk.Gray(ui.Hex("#1c1c1b"), 0.165), At: 0.8},
			{Color: tk.Gray(ui.Hex("#262624"), 0.195), At: 1},
		}}).
		InsetShadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.04)).
		Shadow(0, 1, 0, 0, tk.Emboss(1))
}

// Tone of a badge or an alert.
type BadgeTone int

const (
	Neutral BadgeTone = iota
	Info
	Success
	Warning
	Alarm
)

// Badge is a small status label: a raised plate with a colored lamp and its
// text printed in capitals.
func Badge(c *ui.Context, text string, tone BadgeTone) ui.Element {
	tk := theme.TokensOf(c)
	var col ui.Color
	lit := true
	switch tone {
	case Info:
		col = tk.Info
	case Success:
		col = tk.Success
	case Warning:
		col = ui.Oklch(0.8, 0.16, 85)
	case Alarm:
		col = tk.Danger
	default:
		col, lit = tk.Gray(ui.RGB(201, 200, 195), 0.55), false
	}
	return ui.Row(c).Height(22).Padding(0, 10, 0, 7).Gap(8).AlignItems(ui.Center).Radius(4).
		LinearGradient(ui.LinearGradient{Angle: 180, From: tk.Gray(ui.RGB(252, 252, 251), 0.36), To: tk.Gray(ui.RGB(242, 242, 240), 0.33)}).
		InsetShadow(0, 1, 0, 0, tk.Rim(1)).
		Shadow(0, 0, 0, 0.5, tk.Cast(0.14)).
		Shadow(0, 1, 0, 0, tk.Gray(ui.RGB(225, 225, 221), 0.19)).
		Shadow(0, 1.5, 2, 0, tk.Cast(0.07)).
		Children(func() {
			l := ui.Box(c).Size(3, 11).Radius(1).Background(col).Shadow(0, 0, 0, 1, tk.Emboss(0.5))
			if lit {
				l.Shadow(0, 0, 6, 1, col.Alpha(0.55))
			}
			ui.Text(c, strings.ToUpper(text)).FontSize(8).FontWeight(600).LetterSpacing(1.04).
				TextColor(tk.Label).SingleLine()
		})
}

// Separator is a printed rule between groups.
func Separator(c *ui.Context) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Box(c).FillWidth().Height(1).Background(tk.Hair).Role(ui.RoleSeparator)
}

// CardProps fill in a Card's header and footer.
type CardProps struct {
	Title       string
	Description string
	// Action is built at the right of the header, as a key.
	Action func()
	// Footer is built under a rule at the foot of the card.
	Footer func()
}

// Card is a raised panel with a printed title and a rule under it, for
// grouping content, which body builds.
func Card(c *ui.Context, p CardProps, body func()) ui.Element {
	tk := theme.TokensOf(c)
	card := ui.Column(c).FillWidth().Padding(18, 20).Gap(14).Radius(tk.CardRadius).
		Background(tk.Card).
		LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: tk.Gray(ui.RGB(253, 253, 253), 0.31), At: 0}, {Color: tk.Card, At: 0.45}, {Color: tk.Gray(ui.RGB(248, 248, 247), 0.29), At: 1},
		}}).
		InsetShadow(0, 1, 0, 0, tk.Rim(1)).
		Shadow(0, 0, 0, 1, shade(tk, 0.055))
	for _, s := range []float32{1, 2, 4, 8} {
		card.Shadow(s/2, s, s, 0, shade(tk, 0.07))
	}
	card.Shadow(8, 16, 16, 0, shade(tk, 0.063))
	return card.Children(func() {
		if p.Title != "" || p.Description != "" || p.Action != nil {
			ui.Row(c).FillWidth().Gap(12).Padding(0, 0, 10, 0).AlignItems(ui.Start).
				BorderWidth(0, 0, 1, 0).BorderColor(tk.Line).Children(func() {
				ui.Column(c).Grow(1).Gap(4).Children(func() {
					if p.Title != "" {
						Caption(c, p.Title)
					}
					if p.Description != "" {
						ui.Text(c, p.Description).TextColor(tk.Dim)
					}
				})
				if p.Action != nil {
					p.Action()
				}
			})
		}
		ui.Column(c).FillWidth().Gap(8).Children(body)
		if p.Footer != nil {
			ui.Row(c).FillWidth().Gap(10).Padding(12, 0, 0, 0).AlignItems(ui.Center).
				BorderWidth(1, 0, 0, 0).BorderColor(tk.Line).Children(p.Footer)
		}
	})
}
