package hw

import (
	"math"
	"strings"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// legendInk is the gray of printed legends.
func legendInk(tk *theme.Tokens) ui.Color { return tk.Gray(ui.RGB(106, 105, 100), 0.72) }

// bracket draws a printed bracket across r: a rule with a 5 DIP tick down
// at each end along its top (down is true), or up along its bottom, with
// the faint white emboss under it; on the dark body, light print on a black
// one.
func bracket(p *ui.Painter, tk *theme.Tokens, r ui.Rect, down bool) {
	y, dy := r.Y+0.5, float32(5)
	if !down {
		y, dy = r.Y+r.H-0.5, -5
	}
	for _, s := range []struct {
		off float32
		c   ui.Color
	}{
		{1, tk.Pick(ui.RGBA(255, 255, 255, 1), ui.RGBA(0, 0, 0, 0.3))},
		{0, tk.Gray(ui.RGBA(0, 0, 0, 0.28), 0.48)},
	} {
		o := s.off
		p.Line(r.X+0.5+o*0.5, y+o, r.X+r.W-0.5+o*0.5, y+o, 1, s.c)
		p.Line(r.X+0.5+o*0.5, y+o, r.X+0.5+o*0.5, y+dy+o, 1, s.c)
		p.Line(r.X+r.W-0.5+o*0.5, y+o, r.X+r.W-0.5+o*0.5, y+dy+o, 1, s.c)
	}
}

// legend prints a heading in a gap of a printed bracket: the bracket's
// halves at its sides, as the kit labels groups of controls.
func legend(c *ui.Context, children func()) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
		half := func() {
			ui.Box(c).Grow(1).Basis(0).Height(5).Margin(3.5, 0, 0, 0).Draw(func(p *ui.Painter, r ui.Rect) {
				bracket(p, tk, ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}, true)
			})
		}
		half()
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(children)
		half()
	})
}

// framed lays out a legend over body, closed by a bracket underneath, as
// Fieldset and Alert are.
func framed(c *ui.Context, head func(), body func()) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Column(c).FillWidth().Gap(12).Padding(0, 0, 16, 0).Children(func() {
		legend(c, head)
		body()
		ui.Box(c).Absolute().Left(0).Right(0).Bottom(0).Height(5).Draw(func(p *ui.Painter, r ui.Rect) {
			bracket(p, tk, r, false)
		})
	})
}

// textEmboss is the light under printed text, as it were set into the body;
// light print on the dark body has none, which would only blur it.
func textEmboss(tk *theme.Tokens) ui.Color {
	return tk.Pick(ui.RGBA(255, 255, 255, 0.85), ui.RGBA(0, 0, 0, 0.35))
}

func legendText(c *ui.Context, s string, col ui.Color) ui.Element {
	tk := theme.TokensOf(c)
	return printed(ui.Text(c, strings.ToUpper(s)), 8).TextColor(col).
		TextShadow(0, 1, 0, textEmboss(tk))
}

// Fieldset is a labeled group of controls: its legend printed in a
// bracket's gap over body, closed by a bracket underneath.
func Fieldset(c *ui.Context, title string, body func()) ui.Element {
	return framed(c, func() { legendText(c, title, legendInk(theme.TokensOf(c))) }, func() {
		ui.Column(c).FillWidth().Padding(0, 6).Gap(18).AlignItems(ui.Center).Children(body)
	})
}

// Alert is a printed notice: its title in a bracket's gap beside a status
// lamp, its text centered under it.
func Alert(c *ui.Context, tone BadgeTone, title, text string) ui.Element {
	tk := theme.TokensOf(c)
	col := ui.Oklch(0.62, 0.01, 90)
	switch tone {
	case Info:
		col = ui.Oklch(0.6, 0.21, 258)
	case Success:
		col = ui.Oklch(0.68, 0.19, 150)
	case Warning:
		col = ui.Oklch(0.78, 0.16, 80)
	case Alarm:
		col = ui.Oklch(0.62, 0.24, 28)
	}
	e := framed(c, func() {
		ui.Box(c).Size(5, 5).Radius(999).Background(col).Shadow(0, 0, 5, 1, col.Alpha(0.55))
		legendText(c, title, tk.Ink)
	}, func() {
		ui.Text(c, text).FillWidth().Padding(0, 6).TextAlign(ui.Center).TextColor(legendInk(tk)).
			TextShadow(0, 1, 0, textEmboss(tk))
	})
	if tone == Alarm {
		e.Role(ui.RoleAlert)
	} else {
		e.Role(ui.RoleStatus)
	}
	return e
}

// Breadcrumb is a path of pages printed as a menu trail: the pages before
// the last are links, slashes between them, and the last is lit by a lamp.
// It returns the index of the link clicked this frame, or -1.
func Breadcrumb(c *ui.Context, items []string) int {
	tk := theme.TokensOf(c)
	clicked := -1
	ui.Row(c).Gap(7).AlignItems(ui.Center).Role(ui.RoleNavigation).Label("Breadcrumb").Children(func() {
		for i, it := range items {
			if i > 0 {
				ui.Box(c).Size(1, 11).Margin(0, 1, 0, 0).Rotate(20).Background(tk.Gray(ui.RGB(180, 179, 173), 0.45)).
					Shadow(1, 0, 0, 0, tk.Emboss(0.9))
			}
			if i == len(items)-1 {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					lamp(c, tk, true, tk.KeyLamp)
					printed(ui.Text(c, strings.ToUpper(it)), 10).TextColor(tk.Ink)
				})
				continue
			}
			b := ui.ButtonBase(c).Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace)
			col := tk.Dim
			if b.Hovered() {
				col = tk.Ink
			}
			b.Children(func() { printed(ui.Text(c, strings.ToUpper(it)), 10).TextColor(col) })
			if b.Clicked() {
				clicked = i
			}
		}
	})
	return clicked
}

// Skeleton is a placeholder for content that is loading: a square and
// lines of decreasing length.
func Skeleton(c *ui.Context, lines int) ui.Element {
	tk := theme.TokensOf(c)
	if lines <= 0 {
		lines = 3
	}
	block := func(e ui.Element) ui.Element {
		return e.Radius(3).LinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{Color: tk.Gray(ui.RGB(214, 214, 208), 0.32), At: 0.3}, {Color: tk.Gray(ui.RGB(228, 228, 223), 0.38), At: 0.5}, {Color: tk.Gray(ui.RGB(214, 214, 208), 0.32), At: 0.7},
		}})
	}
	return ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Start).Label("Loading").Busy(true).Children(func() {
		block(ui.Box(c).Size(44, 44))
		ui.Column(c).Grow(1).Gap(10).Children(func() {
			for i := range lines {
				block(ui.Box(c).Height(12).WidthPercent(float32(90 - i*18)))
			}
		})
	})
}

// avatarGlyph is the kit's dot-matrix glyph of a name: a 7×7 grid in a
// round lens, mirrored, lit by the bits of the name's FNV-1a hash.
func avatarGlyph(name string) (lit, lens [49]bool) {
	h := uint32(2166136261)
	for _, r := range name {
		for _, u := range utf16(r) {
			h = (h ^ uint32(u)) * 16777619
		}
	}
	for row := range 7 {
		for col := range 7 {
			half := col
			if col >= 4 {
				half = 6 - col
			}
			bit := (h >> uint((row*4+half)%31)) & 1
			inside := math.Hypot(float64(row-3), float64(col-3)) <= 3.2
			lens[row*7+col] = inside
			lit[row*7+col] = inside && (bit == 1 || (row == 3 && half == 3))
		}
	}
	return
}

func utf16(r rune) []uint16 {
	if r < 0x10000 {
		return []uint16{uint16(r)}
	}
	r -= 0x10000
	return []uint16{uint16(0xd800 + (r >> 10)), uint16(0xdc00 + (r & 0x3ff))}
}

// Avatar is a name's initials-free glyph printed on a dot-matrix disc in a
// white ring, 44 DIPs across; Small is 32 and Large 64.
func Avatar(c *ui.Context, name string, size Size) ui.Element {
	tk := theme.TokensOf(c)
	outer, inner, dot, gap := float32(44), float32(38), float32(3), float32(2)
	switch size {
	case Small:
		outer, inner, dot, gap = 32, 26, 2, 1
	case Large:
		outer, inner, dot, gap = 64, 58, 4, 3
	}
	lit, lens := avatarGlyph(name)
	return ui.Box(c).Size(outer, outer).Radius(999).Center().Label(name).Role(ui.RoleImage).
		LinearGradient(ui.LinearGradient{Angle: 180, From: tk.Gray(ui.RGB(255, 255, 255), 0.46), To: tk.Gray(ui.RGB(230, 230, 227), 0.36)}).
		InsetShadow(0, 1, 0, 0, tk.Rim(1)).
		Shadow(0, 0, 0, 0.5, tk.Cast(0.14)).
		Shadow(0, 1, 1.5, 0, shade(tk, 0.196)).
		Shadow(0, 3, 6, -2, shade(tk, 0.16)).
		Children(func() {
			ui.Box(c).Size(inner, inner).Radius(999).
				RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.35}, Stops: []ui.GradientStop{
					{Color: ui.RGB(29, 29, 28), At: 0}, {Color: ui.RGB(10, 10, 10), At: 0.75},
				}}).
				InsetShadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.6)).
				InsetShadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.04)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					span := dot*7 + gap*6
					x0, y0 := r.X+(r.W-span)/2, r.Y+(r.H-span)/2
					for i := range 49 {
						if !lens[i] {
							continue
						}
						d := ui.Rect{X: x0 + float32(i%7)*(dot+gap), Y: y0 + float32(i/7)*(dot+gap), W: dot, H: dot}
						if lit[i] {
							p.Shadow(d, dot/2, 0, 0, 2, 0, ui.RGBA(255, 255, 255, 0.4))
							p.Fill(d, ui.RGB(244, 244, 240), dot/2)
						} else {
							p.Fill(d, ui.RGBA(255, 255, 255, 0.08), dot/2)
						}
					}
				})
		})
}

// FeedItem is a line of a Feed: who did what, and when.
type FeedItem struct{ Who, What, When string }

// Feed is a list of activity, each line led by its author's avatar.
func Feed(c *ui.Context, items []FeedItem) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Column(c).FillWidth().Gap(14).Role(ui.RoleList).Children(func() {
		for _, it := range items {
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Role(ui.RoleListItem).Children(func() {
				Avatar(c, it.Who, Small)
				ui.RichText(c, ui.Span{Text: it.Who, Weight: 700}, ui.Span{Text: " " + it.What}).Grow(1)
				ui.Text(c, it.When).TextColor(tk.Dim).SingleLine()
			})
		}
	})
}

// Display is a screen in a thick black bezel, for pictures or any content
// body builds, at aspect width over height (16/10 when 0), with an optional
// label printed under it.
func Display(c *ui.Context, label string, aspect float32, body func()) ui.Element {
	tk := theme.TokensOf(c)
	if aspect <= 0 {
		aspect = 16.0 / 10
	}
	return ui.Column(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Box(c).FillWidth().Padding(11).Radius(14).
			LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: ui.RGB(29, 29, 28), At: 0}, {Color: ui.RGB(13, 13, 12), At: 0.4}, {Color: ui.RGB(9, 9, 8), At: 1},
			}}).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.12)).
			InsetShadow(0, -1, 0, 0, ui.RGBA(0, 0, 0, 0.72)).
			Shadow(0, 0, 0, 1, ui.RGBA(0, 0, 0, 0.494)).
			Shadow(0, 1, 0, 1, tk.Emboss(0.9)).
			Shadow(0, 4, 3, 0, ui.RGBA(0, 0, 0, 0.16)).
			Shadow(0, 22, 36, -14, ui.RGBA(0, 0, 0, 0.45)).
			Children(func() {
				ui.Box(c).FillWidth().AspectRatio(aspect).Radius(8.5).Background(ui.RGB(0, 0, 0)).Clip().
					TextColor(tk.GlassText).
					Children(func() {
						if body != nil {
							body()
						}
						// The glass: a sheen from the top left and its shaded edges.
						ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(8.5).PassThrough().
							LinearGradient(ui.LinearGradient{Angle: 162, Stops: []ui.GradientStop{
								{Color: ui.RGBA(255, 255, 255, 0.14), At: 0},
								{Color: ui.RGBA(255, 255, 255, 0.03), At: 0.32},
								{Color: ui.Transparent, At: 0.46},
							}}).
							InsetShadow(0, 0, 0, 1, ui.RGBA(0, 0, 0, 0.81)).
							InsetShadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, 0.63)).
							InsetShadow(0, 0, 22, 4, ui.RGBA(0, 0, 0, 0.404))
					})
			})
		if label != "" {
			printed(ui.Text(c, strings.ToUpper(label)), 10).TextColor(tk.Dim)
		}
	})
}
