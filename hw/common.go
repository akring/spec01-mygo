// Package hw is the SPEC-01 hardware kit for MyGo's native UI: keys standing
// in their holes, latching keys, switches in wells, LCDs, LED meters and
// printed labels, drawn with the tokens of package theme.
//
// Apply the skin at the top of the view, then build with the components:
//
//	cfg := theme.NewConfig(theme.OrangeRed) // once
//
//	func view(c *ui.Context) {
//		cfg.Apply(c)
//		hw.Button(c, "Save", hw.ButtonProps{Tone: hw.Primary})
//	}
package hw

import (
	"strings"
	"time"

	"github.com/akring/spec01-mygo/theme"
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

// printed makes e a printed label: tiny, uppercase, spaced.
func printed(e ui.Element, size float32) ui.Element {
	return e.FontSize(size).FontWeight(500).LetterSpacing(size * 0.08).SingleLine()
}

// Label prints s as the kit prints its labels: 8px, uppercase and spaced,
// in ink.
func Label(c *ui.Context, s string) ui.Element {
	tk := theme.TokensOf(c)
	return printed(ui.Text(c, strings.ToUpper(s)), 8).TextColor(tk.Ink)
}

// Value prints a reading beside a label: 10px, uppercase, dim, its digits
// of one width.
func Value(c *ui.Context, s string) ui.Element {
	tk := theme.TokensOf(c)
	return printed(ui.Text(c, strings.ToUpper(s)), 10).TextColor(tk.Dim).FontFeatures("tnum")
}

// Caption prints a section heading: 10px, uppercase, spaced, in ink.
func Caption(c *ui.Context, s string) ui.Element {
	tk := theme.TokensOf(c)
	return printed(ui.Text(c, strings.ToUpper(s)), 10).TextColor(tk.Ink)
}

// Root fills the window with the paper of the skin and lays out its
// children in a column, as the kit's <Hardware> root.
func Root(c *ui.Context, children func()) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Column(c).Fill().Background(tk.Paper).TextColor(tk.Ink).
		Font(theme.Family).FontSize(tk.FontSize).Children(children)
}

// well gives e the recessed look of a track set into the panel.
func well(e ui.Element, tk *theme.Tokens) ui.Element {
	return e.Background(tk.Well).
		InsetShadow(0, 1, 3, 0, tk.Cast(0.1)).
		InsetShadow(0, 0, 0, 1, tk.Cast(0.03))
}

// shade is the warm shadow the panel casts, at alpha a.
func shade(tk *theme.Tokens, a float32) ui.Color { return tk.ShadeAt(a) }

// lightKey gives e the face and height of a light key: a gradient from its
// lit foot up, a white top edge, and its wall underneath, which sinks into
// the hole while pressed.
func lightKey(e ui.Element, tk *theme.Tokens, down bool) ui.Element {
	e.LinearGradient(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
		{Color: tk.LightKeyFoot, At: 0},
		{Color: tk.LightKeyTop, At: 0.7},
		{Color: tk.LightKey, At: 1},
	}})
	e.InsetShadow(0, 1, 0, 0, tk.Rim(0.95)).
		InsetShadow(0, -1, 1, 0, tk.Cast(0.035)).
		Shadow(0, 0, 0, 1, shade(tk, 0.07))
	if down {
		return e.Translate(0, 2).
			Shadow(0, 1, 0, 0, tk.LightEdge).
			Shadow(0, 2, 3, -1, shade(tk, 0.1))
	}
	return e.Shadow(0, 3, 0, 0, tk.LightEdge).
		Shadow(0, 3.5, 1, 0, shade(tk, 0.118)).
		Shadow(0, 4.5, 3, 0, shade(tk, 0.063)).
		Shadow(0.5, 6, 9, -3, shade(tk, 0.082))
}

// colorKey gives e the face and height of a key in face, with edge as its
// wall: the key color's, or the danger key's.
func colorKey(e ui.Element, tk *theme.Tokens, face, top, bottom, edge ui.Color, down bool) ui.Element {
	e.LinearGradient(ui.LinearGradient{Angle: 0, Oklab: true, Stops: []ui.GradientStop{
		{Color: bottom, At: 0},
		{Color: face, At: 0.7},
		{Color: top, At: 1},
	}})
	e.InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.28))
	if down {
		return e.Translate(0, 2).
			Shadow(0, 1, 0, 0, edge).
			Shadow(0, 2, 4, -1, face.Alpha(0.4))
	}
	if tk.Dark {
		// On the dark body a key throws a shadow, with little of its color.
		return e.Shadow(0, 3, 0, 0, edge).
			Shadow(0, 4, 2, 0, tk.Cast(0.2)).
			Shadow(0, 6, 10, -3, tk.Cast(0.2)).
			Shadow(0, 8, 18, -6, face.Alpha(0.16))
	}
	return e.Shadow(0, 3, 0, 0, edge).
		Shadow(0, 3.5, 1, 0, ui.RGBA(0, 0, 0, 0.11)).
		Shadow(0, 6, 10, -3, face.Alpha(0.468)).
		Shadow(0, 11, 20, -8, face.Alpha(0.342))
}

// lamp is a small LED: unlit in the panel's gray, or lit in color with a
// glow.
func lamp(c *ui.Context, tk *theme.Tokens, lit bool, color ui.Color) ui.Element {
	d := ui.Box(c).Size(5, 5).Radius(999)
	if lit {
		return d.Background(color).Shadow(0, 0, 4, 1, color.Alpha(0.5))
	}
	return d.Background(tk.LED)
}

// keyLamp is a lamp set in a light key, lit in the key color.
func keyLamp(c *ui.Context, tk *theme.Tokens, lit bool) ui.Element {
	l := lamp(c, tk, lit, tk.KeyLamp)
	if !lit {
		l.Background(tk.KeyLED)
	}
	return l
}
