package hw

import (
	"strings"

	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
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
	Tag string
	// TagFunc, when set, dynamically provides the tag text.
	TagFunc func() string
	Size    Size
}

// Lcd is a gray reflective LCD, as on a calculator or a kitchen timer: a
// recessed window of gray glass with dark print. body builds the reading,
// as LcdDigits.
func Lcd(p LcdProps, body func()) ui.Element {
	var sizeAttr s.Attr
	switch p.Size {
	case Small:
		sizeAttr = s.Of(s.Gap(3), s.Padding(5, 8, 4, 8), s.Radius(4))
	case Large:
		sizeAttr = s.Of(s.Gap(8), s.Padding(14, 20, 12, 20), s.Radius(10))
	default:
		sizeAttr = s.Of(s.Gap(6), s.Padding(10, 14, 9, 14), s.Radius(7))
	}
	return ui.Column().Style(
		s.Width(s.Fill),
		s.LetterSpacing(0.48),
		sizeAttr,
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: tk.LCDTop, At: 0}, {Color: tk.LCDMid, At: 0.35}, {Color: tk.LCDFoot, At: 1},
				}}),
				s.Shadow(
					inSh(0, 1, 3, 0, s.RGBA(0, 0, 0, 0.25)),
					inSh(0, 0, 0, 0.5, s.RGBA(0, 0, 0, 0.15)),
					sh(0, 1, 0, 0, tk.Emboss(1)),
				),
				s.TextColor(tk.LCDPrint),
			)
		}),
	).Children(func() {
		if p.TagFunc != nil {
			upperText(p.TagFunc).Style(
				s.FontSize(8), s.LetterSpacing(1.12), s.SingleLine(true),
				s.TextColor(func() s.Color { return theme.TokensOf().LCDPrint.Alpha(0.6) }),
			)
		} else if p.Tag != "" {
			upperText(p.Tag).Style(
				s.FontSize(8), s.LetterSpacing(1.12), s.SingleLine(true),
				s.TextColor(func() s.Color { return theme.TokensOf().LCDPrint.Alpha(0.6) }),
			)
		}
		// The digits take the size of the Lcd they are on. Views build on
		// the main thread, one at a time.
		outer := lcdSize
		lcdSize = p.Size
		ui.Column().Children(body)
		lcdSize = outer
	})
}

// lcdSize is the size of the Lcd being built.
var lcdSize Size

func ghostOf(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '8'
		}
		return r
	}, value)
}

// LcdDigits prints value in seven-segment style digits on an Lcd, with the
// unlit segments faintly behind them: ghost, or every digit of value as 8
// when ghost is empty.
func LcdDigits[V ui.StringValue](value V, ghost string) ui.Element {
	size, weight := float32(26), s.Regular
	switch lcdSize {
	case Small:
		size = 14
	case Large:
		size, weight = 48, s.Light
	}
	baseAttr := s.Of(
		s.FontSize(size), s.FontWeight(weight), s.LineHeight(1),
		s.LetterSpacing(size*0.02), s.FontFeatures("tnum"), s.SingleLine(true),
	)
	staticVal, dynVal := readString(value)
	return ui.Box().Children(func() {
		if ghost != "" {
			ui.Text(ghost).Style(baseAttr, s.TextColor(func() s.Color { return theme.TokensOf().LCDPrint.Alpha(0.07) }))
		} else if dynVal != nil {
			ui.Text(func() string { return ghostOf(dynVal()) }).Style(
				baseAttr, s.TextColor(func() s.Color { return theme.TokensOf().LCDPrint.Alpha(0.07) }),
			)
		} else {
			ui.Text(ghostOf(staticVal)).Style(
				baseAttr, s.TextColor(func() s.Color { return theme.TokensOf().LCDPrint.Alpha(0.07) }),
			)
		}
		ui.Text(value).Style(
			baseAttr,
			s.Position(s.Absolute), s.Top(0), s.Left(0),
			s.TextColor(func() s.Color { return theme.TokensOf().LCDPrint }),
		)
	})
}

// Float32SliceValue is what BarGraph takes: a slice of float32s, a function
// returning one, or a signal or memo of one.
type Float32SliceValue interface {
	[]float32 | func() []float32 | *ui.Signal[[]float32] | *ui.Memo[[]float32]
}

// BarGraph is a segmented LED level meter on a small dark screen: a column
// for each value from 0 to 1, lit from the foot up in whole segments of
// segments, the unlit ones showing faintly.
func BarGraph[V Float32SliceValue](values V, segments int) ui.Element {
	if segments <= 0 {
		segments = 18
	}
	var (
		staticVals []float32
		dynVals    func() []float32
		peekVals   func() []float32
	)
	switch x := any(values).(type) {
	case []float32:
		staticVals = x
		peekVals = func() []float32 { return staticVals }
	case func() []float32:
		dynVals = x
		peekVals = func() []float32 { return ui.Untrack(x) }
	case *ui.Signal[[]float32]:
		dynVals = x.Get
		peekVals = x.Peek
	case *ui.Memo[[]float32]:
		dynVals = x.Get
		peekVals = x.Peek
	}
	const pitch, seg, gap = 4, 2, 3
	h := float32(pitch * segments)
	return screen(ui.Box()).Style(s.Width(s.Fill), s.Padding(14, 14, 12, 14)).Children(func() {
		canvas := ui.Box().Style(s.Width(s.Fill), s.Height(h))
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			tk := theme.TokensFor(p.Theme())
			vals := peekVals()
			n := len(vals)
			if n == 0 {
				return
			}
			w := (r.W - gap*float32(n-1)) / float32(n)
			ghost := s.RGBA(242, 242, 238, 0.07)
			for i, v := range vals {
				x := r.X + float32(i)*(w+gap)
				lit := int(max(0, min(1, v))*float32(segments) + 0.5)
				for k := range segments {
					y := r.Y + r.H - float32(k*pitch) - seg
					cell := ui.Rect{X: x, Y: y, W: w, H: seg}
					if k < lit {
						p.Shadow(cell, 0, 0, 0, 5, 0, tk.KeyGlow.Alpha(0.45))
						p.Shadow(cell, 0, 0, 0, 1.5, 0, tk.KeyGlow.Alpha(0.8))
						p.Fill(cell, tk.KeyGlow, 0)
					} else {
						p.Fill(cell, ghost, 0)
					}
				}
			}
		})
		if dynVals != nil {
			ui.Effect(func() {
				dynVals()
				canvas.Repaint()
			})
		}
	})
}

// screen gives e the kit's black screen glass.
func screen(e ui.Element) ui.Element {
	return e.Style(
		s.Radius(8),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				ui.GradientFill(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0}, Stops: []ui.GradientStop{
					{Color: tk.Gray(s.Hex("#121211"), 0.14), At: 0.5},
					{Color: tk.Gray(s.Hex("#1c1c1b"), 0.165), At: 0.8},
					{Color: tk.Gray(s.Hex("#262624"), 0.195), At: 1},
				}}),
				s.Shadow(
					inSh(0, 0, 0, 1, s.RGBA(255, 255, 255, 0.04)),
					sh(0, 1, 0, 0, tk.Emboss(1)),
				),
			)
		}),
	)
}

// BadgeTone is the tone of a badge or an alert.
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
func Badge[V ui.StringValue](text V, tone BadgeTone) ui.Element {
	return ui.Row().Style(
		s.Height(22), s.Padding(0, 10, 0, 7), s.Gap(8), s.Align(s.Center), s.Radius(4),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				ui.GradientFill(ui.LinearGradient{
					Angle: 180,
					From:  tk.Gray(s.RGB(252, 252, 251), 0.36),
					To:    tk.Gray(s.RGB(242, 242, 240), 0.33),
				}),
				s.Shadow(
					inSh(0, 1, 0, 0, tk.Rim(1)),
					sh(0, 0, 0, 0.5, tk.Cast(0.14)),
					sh(0, 1, 0, 0, tk.Gray(s.RGB(225, 225, 221), 0.19)),
					sh(0, 1.5, 2, 0, tk.Cast(0.07)),
				),
			)
		}),
	).Children(func() {
		ui.Box().Style(
			s.Width(3), s.Height(11), s.Radius(1),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				var col s.Color
				lit := true
				switch tone {
				case Info:
					col = tk.Info
				case Success:
					col = tk.Success
				case Warning:
					col = s.Oklch(0.8, 0.16, 85)
				case Alarm:
					col = tk.Danger
				default:
					col, lit = tk.Gray(s.RGB(201, 200, 195), 0.55), false
				}
				shadows := []s.BoxShadow{sh(0, 0, 0, 1, tk.Emboss(0.5))}
				if lit {
					shadows = append(shadows, sh(0, 0, 6, 1, col.Alpha(0.55)))
				}
				return s.Of(s.Background(col), s.Shadow(shadows))
			}),
		)
		upperText(text).Style(
			s.FontSize(8), s.FontWeight(s.Semibold), s.LetterSpacing(1.04), s.SingleLine(true),
			s.TextColor(func() s.Color { return theme.TokensOf().Label }),
		)
	})
}

// Separator is a printed rule between groups.
func Separator() ui.Element {
	return ui.Box().Role(ui.RoleSeparator).Style(
		s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border),
	)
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
func Card(p CardProps, body func()) ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill), s.Padding(18, 20), s.Gap(14), s.Radius(18),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			shadows := []s.BoxShadow{
				inSh(0, 1, 0, 0, tk.Rim(1)),
				sh(0, 0, 0, 1, shade(tk, 0.055)),
			}
			for _, sz := range []float32{1, 2, 4, 8} {
				shadows = append(shadows, sh(sz/2, sz, sz, 0, shade(tk, 0.07)))
			}
			shadows = append(shadows, sh(8, 16, 16, 0, shade(tk, 0.063)))
			return s.Of(
				s.Background(tk.Card),
				ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: tk.Gray(s.RGB(253, 253, 253), 0.31), At: 0},
					{Color: tk.Card, At: 0.45},
					{Color: tk.Gray(s.RGB(248, 248, 247), 0.29), At: 1},
				}}),
				s.Shadow(shadows),
			)
		}),
	).Children(func() {
		if p.Title != "" || p.Description != "" || p.Action != nil {
			ui.Row().Style(
				s.Width(s.Fill), s.Gap(12), s.Padding(0, 0, 10, 0), s.Align(s.Start),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(func() s.Color { return theme.TokensOf().Line }),
			).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
					if p.Title != "" {
						Caption(p.Title)
					}
					if p.Description != "" {
						ui.Text(p.Description).Style(s.TextColor(s.Palette.TextMuted))
					}
				})
				if p.Action != nil {
					p.Action()
				}
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(body)
		if p.Footer != nil {
			ui.Row().Style(
				s.Width(s.Fill), s.Gap(10), s.Padding(12, 0, 0, 0), s.Align(s.Center),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(func() s.Color { return theme.TokensOf().Line }),
			).Children(p.Footer)
		}
	})
}
