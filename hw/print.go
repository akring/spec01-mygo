package hw

import (
	"math"

	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// legendInk is the gray of printed legends.
func legendInk(tk *theme.Tokens) s.Color { return tk.Gray(s.RGB(106, 105, 100), 0.72) }

// bracket draws a printed bracket across r: a rule with a 5 DIP tick down
// at each end along its top (down is true), or up along its bottom, with
// the faint white emboss under it; on the dark body, light print on a black
// one.
func bracket(p *ui.Painter, tk *theme.Tokens, r ui.Rect, down bool) {
	y, dy := r.Y+0.5, float32(5)
	if !down {
		y, dy = r.Y+r.H-0.5, -5
	}
	for _, st := range []struct {
		off float32
		c   s.Color
	}{
		{1, tk.Pick(s.RGBA(255, 255, 255, 1), s.RGBA(0, 0, 0, 0.3))},
		{0, tk.Gray(s.RGBA(0, 0, 0, 0.28), 0.48)},
	} {
		o := st.off
		p.Line(r.X+0.5+o*0.5, y+o, r.X+r.W-0.5+o*0.5, y+o, 1, st.c)
		p.Line(r.X+0.5+o*0.5, y+o, r.X+0.5+o*0.5, y+dy+o, 1, st.c)
		p.Line(r.X+r.W-0.5+o*0.5, y+o, r.X+r.W-0.5+o*0.5, y+dy+o, 1, st.c)
	}
}

// legend prints a heading in a gap of a printed bracket: the bracket's
// halves at its sides, as the kit labels groups of controls.
func legend(children func()) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
		half := func() {
			ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(5), s.Margin(3.5, 0, 0, 0)).Draw(func(p *ui.Painter, r ui.Rect) {
				bracket(p, theme.TokensFor(p.Theme()), r, true)
			})
		}
		half()
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(children)
		half()
	})
}

// framed lays out a legend over body, closed by a bracket underneath, as
// Fieldset and Alert are.
func framed(head func(), body func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(0, 0, 16, 0)).Children(func() {
		legend(head)
		body()
		ui.Box().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(5),
		).Draw(func(p *ui.Painter, r ui.Rect) {
			bracket(p, theme.TokensFor(p.Theme()), r, false)
		})
	})
}

// textEmboss is the light under printed text, as it were set into the body;
// light print on the dark body has none, which would only blur it.
func textEmboss(tk *theme.Tokens) s.Color {
	return tk.Pick(s.RGBA(255, 255, 255, 0.85), s.RGBA(0, 0, 0, 0.35))
}

func legendText(str string, colorFn func(*theme.Tokens) s.Color) ui.Element {
	return upperText(str).Style(
		printedAttr(8),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(s.TextColor(colorFn(tk)), ui.TextShadow(0, 1, 0, textEmboss(tk)))
		}),
	)
}

// Fieldset is a labeled group of controls: its legend printed in a
// bracket's gap over body, closed by a bracket underneath.
func Fieldset(title string, body func()) ui.Element {
	return framed(func() { legendText(title, legendInk) }, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, 6), s.Gap(18), s.Align(s.Center)).Children(body)
	})
}

// Alert is a printed notice: its title in a bracket's gap beside a status
// lamp, its text centered under it.
func Alert(tone BadgeTone, title, text string) ui.Element {
	col := s.Oklch(0.62, 0.01, 90)
	switch tone {
	case Info:
		col = s.Oklch(0.6, 0.21, 258)
	case Success:
		col = s.Oklch(0.68, 0.19, 150)
	case Warning:
		col = s.Oklch(0.78, 0.16, 80)
	case Alarm:
		col = s.Oklch(0.62, 0.24, 28)
	}
	e := framed(func() {
		ui.Box().Style(
			s.Width(5), s.Height(5), s.Radius(999),
			s.Background(col), s.Shadow(sh(0, 0, 5, 1, col.Alpha(0.55))),
		)
		legendText(title, func(tk *theme.Tokens) s.Color { return tk.Ink })
	}, func() {
		ui.Text(text).Style(
			s.Width(s.Fill), s.Padding(0, 6), s.TextAlign(s.Center),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(s.TextColor(legendInk(tk)), ui.TextShadow(0, 1, 0, textEmboss(tk)))
			}),
		)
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
// onClick, when non-nil, is called with the index of the clicked link.
func Breadcrumb(items []string, onClick func(i int)) ui.Element {
	return ui.Row().Role(ui.RoleNavigation).Label("Breadcrumb").Style(s.Gap(7), s.Align(s.Center)).Children(func() {
		for i, it := range items {
			i, it := i, it
			if i > 0 {
				ui.Box().Style(
					s.Width(1), s.Height(11), s.Margin(0, 1, 0, 0), s.Rotate(20),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						return s.Of(
							s.Background(tk.Gray(s.RGB(180, 179, 173), 0.45)),
							s.Shadow(sh(1, 0, 0, 0, tk.Emboss(0.9))),
						)
					}),
				)
			}
			if i == len(items)-1 {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					lamp(func() bool { return true }, func(tk *theme.Tokens) s.Color { return tk.KeyLamp })
					upperText(it).Style(printedAttr(10), s.TextColor(s.Palette.Text))
				})
				continue
			}
			b := ui.ButtonBase().FocusRingColor(s.Palette.Focus).Style(
				s.Cursor(s.CursorPointer),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.TextColor(s.Palette.Text)),
			).Children(func() {
				upperText(it).Style(printedAttr(10))
			})
			if onClick != nil {
				b.OnClick(func() { onClick(i) })
			}
		}
	})
}

// Skeleton is a placeholder for content that is loading: a square and
// lines of decreasing length.
func Skeleton(lines int) ui.Element {
	if lines <= 0 {
		lines = 3
	}
	blockAttr := s.Of(
		s.Radius(3),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
				{Color: tk.Gray(s.RGB(214, 214, 208), 0.32), At: 0.3},
				{Color: tk.Gray(s.RGB(228, 228, 223), 0.38), At: 0.5},
				{Color: tk.Gray(s.RGB(214, 214, 208), 0.32), At: 0.7},
			}})
		}),
	)
	return ui.Row().Label("Loading").Busy(true).Style(
		s.Width(s.Fill), s.Gap(14), s.Align(s.Start),
	).Children(func() {
		ui.Box().Style(s.Width(44), s.Height(44), blockAttr)
		ui.Column().Style(s.Grow(1), s.Gap(10)).Children(func() {
			for i := range lines {
				ui.Box().Style(s.Height(12), s.Width(s.Percent(float32(90-i*18))), blockAttr)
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
func Avatar[V ui.StringValue](name V, size Size) ui.Element {
	outer, inner, dot, gap := float32(44), float32(38), float32(3), float32(2)
	switch size {
	case Small:
		outer, inner, dot, gap = 32, 26, 2, 1
	case Large:
		outer, inner, dot, gap = 64, 58, 4, 3
	}
	staticName, dynName := readString(name)
	peekName := func() string {
		if dynName != nil {
			return ui.Untrack(dynName)
		}
		return staticName
	}
	return ui.Box().Label(name).Role(ui.RoleImage).Style(
		s.Width(outer), s.Height(outer), s.Radius(999),
		s.Align(s.Center), s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				ui.GradientFill(ui.LinearGradient{
					Angle: 180,
					From:  tk.Gray(s.RGB(255, 255, 255), 0.46),
					To:    tk.Gray(s.RGB(230, 230, 227), 0.36),
				}),
				s.Shadow(
					inSh(0, 1, 0, 0, tk.Rim(1)),
					sh(0, 0, 0, 0.5, tk.Cast(0.14)),
					sh(0, 1, 1.5, 0, shade(tk, 0.196)),
					sh(0, 3, 6, -2, shade(tk, 0.16)),
				),
			)
		}),
	).Children(func() {
		disc := ui.Box().Style(
			s.Width(inner), s.Height(inner), s.Radius(999),
			ui.GradientFill(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.35}, Stops: []ui.GradientStop{
				{Color: s.RGB(29, 29, 28), At: 0}, {Color: s.RGB(10, 10, 10), At: 0.75},
			}}),
			s.Shadow(
				inSh(0, 1, 2, 0, s.RGBA(0, 0, 0, 0.6)),
				inSh(0, 0, 0, 1, s.RGBA(255, 255, 255, 0.04)),
			),
		)
		disc.Draw(func(p *ui.Painter, r ui.Rect) {
			lit, lens := avatarGlyph(peekName())
			span := dot*7 + gap*6
			x0, y0 := r.X+(r.W-span)/2, r.Y+(r.H-span)/2
			for i := range 49 {
				if !lens[i] {
					continue
				}
				d := ui.Rect{X: x0 + float32(i%7)*(dot+gap), Y: y0 + float32(i/7)*(dot+gap), W: dot, H: dot}
				if lit[i] {
					p.Shadow(d, dot/2, 0, 0, 2, 0, s.RGBA(255, 255, 255, 0.4))
					p.Fill(d, s.RGB(244, 244, 240), dot/2)
				} else {
					p.Fill(d, s.RGBA(255, 255, 255, 0.08), dot/2)
				}
			}
		})
		if dynName != nil {
			ui.Effect(func() {
				dynName()
				disc.Repaint()
			})
		}
	})
}

// FeedItem is a line of a Feed: who did what, and when.
type FeedItem struct{ Who, What, When string }

// Feed is a list of activity, each line led by its author's avatar.
func Feed(items []FeedItem) ui.Element {
	return ui.Column().Role(ui.RoleList).Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		for _, it := range items {
			it := it
			ui.Row().Role(ui.RoleListItem).Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
				Avatar(it.Who, Small)
				ui.RichText(func() {
					ui.Text(it.Who).Style(s.FontWeight(s.Bold))
					ui.Text(" " + it.What)
				}).Style(s.Grow(1))
				ui.Text(it.When).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
		}
	})
}

var (
	displayBezelGrad = ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: s.RGB(29, 29, 28), At: 0}, {Color: s.RGB(13, 13, 12), At: 0.4}, {Color: s.RGB(9, 9, 8), At: 1},
	}}
	displaySheenGrad = ui.LinearGradient{Angle: 162, Stops: []ui.GradientStop{
		{Color: s.RGBA(255, 255, 255, 0.14), At: 0},
		{Color: s.RGBA(255, 255, 255, 0.03), At: 0.32},
		{Color: s.Transparent, At: 0.46},
	}}
)

// Display is a screen in a thick black bezel, for pictures or any content
// body builds, at aspect width over height (16/10 when 0), with an optional
// label printed under it.
func Display(label string, aspect float32, body func()) ui.Element {
	if aspect <= 0 {
		aspect = 16.0 / 10
	}
	return ui.Column().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Box().Style(
			s.Width(s.Fill), s.Padding(11), s.Radius(14),
			ui.GradientFill(displayBezelGrad),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Shadow(
					inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.12)),
					inSh(0, -1, 0, 0, s.RGBA(0, 0, 0, 0.72)),
					sh(0, 0, 0, 1, s.RGBA(0, 0, 0, 0.494)),
					sh(0, 1, 0, 1, tk.Emboss(0.9)),
					sh(0, 4, 3, 0, s.RGBA(0, 0, 0, 0.16)),
					sh(0, 22, 36, -14, s.RGBA(0, 0, 0, 0.45)),
				)
			}),
		).Children(func() {
			ui.Box().Style(
				s.Width(s.Fill), s.AspectRatio(aspect), s.Radius(8.5),
				s.Background(s.RGB(0, 0, 0)), s.Overflow(s.Clip),
				s.TextColor(s.Palette.InverseText),
			).Children(func() {
				if body != nil {
					body()
				}
				// The glass: a sheen from the top left and its shaded edges.
				ui.Box().PassThrough(true).Style(
					s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
					s.Radius(8.5),
					ui.GradientFill(displaySheenGrad),
					s.Shadow(
						inSh(0, 0, 0, 1, s.RGBA(0, 0, 0, 0.81)),
						inSh(0, 2, 6, 0, s.RGBA(0, 0, 0, 0.63)),
						inSh(0, 0, 22, 4, s.RGBA(0, 0, 0, 0.404)),
					),
				)
			})
		})
		if label != "" {
			upperText(label).Style(printedAttr(10), s.TextColor(s.Palette.TextMuted))
		}
	})
}
