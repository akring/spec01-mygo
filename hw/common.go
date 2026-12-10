// Package hw is the SPEC-01 hardware kit for MyGo's native UI: keys standing
// in their holes, latching keys, switches in wells, LCDs, LED meters and
// printed labels, drawn with the tokens of package theme.
//
// Apply the skin at the top of the view, then build with the components:
//
//	cfg := theme.NewConfig(theme.OrangeRed) // once
//
//	func view() {
//		cfg.Apply()
//		hw.Root(func() {
//			hw.Button("Save", hw.ButtonProps{Tone: hw.Primary}).OnClick(save)
//		})
//	}
package hw

import (
	"strings"
	"time"

	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	// detent is for what snaps to a position, as a lever, a latch or an
	// indicator: a moment's resistance, then a quick travel that stops dead.
	detent = ui.CubicBezier(0.45, 0, 0.15, 1)
	// settle is for what doesn't click, as screens and meters.
	settle = ui.CubicBezier(0.2, 0.8, 0.2, 1)
)

func detentIn(d time.Duration) ui.Animation { return ui.Animation{Duration: d, Ease: detent} }

// sh builds an outer box shadow.
func sh(x, y, blur, spread float32, c s.Color) s.BoxShadow {
	return s.BoxShadow{X: x, Y: y, Blur: blur, Spread: spread, Color: c}
}

// inSh builds an inset box shadow.
func inSh(x, y, blur, spread float32, c s.Color) s.BoxShadow {
	return s.BoxShadow{X: x, Y: y, Blur: blur, Spread: spread, Color: c, Inset: true}
}

// upperText creates a ui.Text element showing v in uppercase, following
// signals, memos, and functions reactively.
func upperText[V ui.StringValue](v V) ui.Element {
	switch x := any(v).(type) {
	case string:
		return ui.Text(strings.ToUpper(x))
	case func() string:
		return ui.Text(func() string { return strings.ToUpper(x()) })
	case *ui.Signal[string]:
		return ui.Text(func() string { return strings.ToUpper(x.Get()) })
	case *ui.Memo[string]:
		return ui.Text(func() string { return strings.ToUpper(x.Get()) })
	case *ui.Async[string]:
		return ui.Text(func() string { return strings.ToUpper(x.Get()) })
	default:
		// Named ~string types.
		return ui.Text(v)
	}
}

// readString returns a getter for any ui.StringValue, or nil if it is a
// constant string (in which case val holds it).
func readString[V ui.StringValue](v V) (val string, fn func() string) {
	switch x := any(v).(type) {
	case string:
		return x, nil
	case func() string:
		return "", x
	case *ui.Signal[string]:
		return "", x.Get
	case *ui.Memo[string]:
		return "", x.Get
	case *ui.Async[string]:
		return "", x.Get
	default:
		return "", nil
	}
}

// readBool returns a getter for any ui.BoolValue.
func readBool[V ui.BoolValue](v V) func() bool {
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }
	case func() bool:
		return x
	case *ui.Signal[bool]:
		return x.Get
	case *ui.Memo[bool]:
		return x.Get
	case *ui.Async[bool]:
		return x.Get
	default:
		return func() bool { return false }
	}
}

// readFloat returns a getter for any ui.FloatValue.
func readFloat[V ui.FloatValue](v V) func() float64 {
	switch x := any(v).(type) {
	case float32:
		return func() float64 { return float64(x) }
	case float64:
		return func() float64 { return x }
	case int:
		return func() float64 { return float64(x) }
	case func() float64:
		return x
	case *ui.Signal[float64]:
		return x.Get
	case *ui.Memo[float64]:
		return x.Get
	case *ui.Async[float64]:
		return x.Get
	default:
		return func() float64 { return 0 }
	}
}

// printedAttr styles a printed label: tiny, uppercase, spaced.
func printedAttr(size float32) s.Attr {
	return s.Of(s.FontSize(size), s.FontWeight(s.Medium), s.LetterSpacing(size*0.08), s.SingleLine(true))
}

// Label prints text as the kit prints its labels: 8px, uppercase and spaced,
// in ink.
func Label[V ui.StringValue](text V) ui.Element {
	return upperText(text).Style(printedAttr(8), s.TextColor(s.Palette.Text))
}

// Value prints a reading beside a label: 10px, uppercase, dim, its digits
// of one width.
func Value[V ui.StringValue](text V) ui.Element {
	return upperText(text).Style(printedAttr(10), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"))
}

// Caption prints a section heading: 10px, uppercase, spaced, in ink.
func Caption[V ui.StringValue](text V) ui.Element {
	return upperText(text).Style(printedAttr(10), s.TextColor(s.Palette.Text))
}

// Root fills the window with the paper of the skin and lays out its
// children in a column, as the kit's <Hardware> root.
func Root(children func()) ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background),
		s.TextColor(s.Palette.Text),
		s.Font(theme.Family),
		s.FontSize(12),
	).Children(children)
}

// wellAttr returns the recessed look of a track set into the panel.
func wellAttr(tk *theme.Tokens) s.Attr {
	return s.Of(
		s.Background(tk.Well),
		s.Shadow(
			inSh(0, 1, 3, 0, tk.Cast(0.1)),
			inSh(0, 0, 0, 1, tk.Cast(0.03)),
		),
	)
}

// shade is the warm shadow the panel casts, at alpha a.
func shade(tk *theme.Tokens, a float32) s.Color { return tk.ShadeAt(a) }

// lightKeyAttr returns the face and height of a light key: a gradient from its
// lit foot up, a white top edge, and its wall underneath, which sinks into
// the hole while pressed.
func lightKeyAttr(tk *theme.Tokens, down bool) s.Attr {
	grad := ui.GradientFill(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
		{Color: tk.LightKeyFoot, At: 0},
		{Color: tk.LightKeyTop, At: 0.7},
		{Color: tk.LightKey, At: 1},
	}})
	if down {
		return s.Of(
			grad,
			s.Y(2),
			s.Shadow(
				inSh(0, 1, 0, 0, tk.Rim(0.95)),
				inSh(0, -1, 1, 0, tk.Cast(0.035)),
				sh(0, 0, 0, 1, shade(tk, 0.07)),
				sh(0, 1, 0, 0, tk.LightEdge),
				sh(0, 2, 3, -1, shade(tk, 0.1)),
			),
		)
	}
	return s.Of(
		grad,
		s.Y(0),
		s.Shadow(
			inSh(0, 1, 0, 0, tk.Rim(0.95)),
			inSh(0, -1, 1, 0, tk.Cast(0.035)),
			sh(0, 0, 0, 1, shade(tk, 0.07)),
			sh(0, 3, 0, 0, tk.LightEdge),
			sh(0, 3.5, 1, 0, shade(tk, 0.118)),
			sh(0, 4.5, 3, 0, shade(tk, 0.063)),
			sh(0.5, 6, 9, -3, shade(tk, 0.082)),
		),
	)
}

// colorKeyAttr returns the face and height of a key in face, with edge as its
// wall: the key color's, or the danger key's.
func colorKeyAttr(tk *theme.Tokens, face, top, bottom, edge s.Color, down bool) s.Attr {
	grad := ui.GradientFill(ui.LinearGradient{Angle: 0, Oklab: true, Stops: []ui.GradientStop{
		{Color: bottom, At: 0},
		{Color: face, At: 0.7},
		{Color: top, At: 1},
	}})
	if down {
		return s.Of(
			grad,
			s.Y(2),
			s.Shadow(
				inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.28)),
				sh(0, 1, 0, 0, edge),
				sh(0, 2, 4, -1, face.Alpha(0.4)),
			),
		)
	}
	if tk.Dark {
		// On the dark body a key throws a shadow, with little of its color.
		return s.Of(
			grad,
			s.Y(0),
			s.Shadow(
				inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.28)),
				sh(0, 3, 0, 0, edge),
				sh(0, 4, 2, 0, tk.Cast(0.2)),
				sh(0, 6, 10, -3, tk.Cast(0.2)),
				sh(0, 8, 18, -6, face.Alpha(0.16)),
			),
		)
	}
	return s.Of(
		grad,
		s.Y(0),
		s.Shadow(
			inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.28)),
			sh(0, 3, 0, 0, edge),
			sh(0, 3.5, 1, 0, s.RGBA(0, 0, 0, 0.11)),
			sh(0, 6, 10, -3, face.Alpha(0.468)),
			sh(0, 11, 20, -8, face.Alpha(0.342)),
		),
	)
}

// lamp is a small LED: unlit in the panel's gray, or lit in color with a
// glow.
func lamp(lit func() bool, colorFn func(*theme.Tokens) s.Color) ui.Element {
	return ui.Box().Style(
		s.Width(5), s.Height(5), s.Radius(999),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			if lit() {
				col := colorFn(tk)
				return s.Of(s.Background(col), s.Shadow(sh(0, 0, 4, 1, col.Alpha(0.5))))
			}
			return s.Of(s.Background(tk.LED), s.Shadow(s.BoxShadow{}))
		}),
	)
}

// keyLamp is a lamp set in a light key, lit in the key color.
func keyLamp(lit func() bool) ui.Element {
	return ui.Box().Style(
		s.Width(5), s.Height(5), s.Radius(999),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			if lit() {
				col := tk.KeyLamp
				return s.Of(s.Background(col), s.Shadow(sh(0, 0, 4, 1, col.Alpha(0.5))))
			}
			return s.Of(s.Background(tk.KeyLED), s.Shadow(s.BoxShadow{}))
		}),
	)
}
