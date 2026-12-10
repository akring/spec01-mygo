package hw

import (
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tone picks a key's face.
type Tone int

const (
	// Secondary is a light key, the default.
	Secondary Tone = iota
	// Primary is the one key that acts, in the key color.
	Primary
	// Danger is a red key, for what can't be undone.
	Danger
)

// ButtonProps style a Button.
type ButtonProps struct {
	Tone Tone
	// Round makes a 48×48 round key, for an icon, in place of a legend.
	Round bool
	// Icon, for a round key, is drawn on its cap.
	Icon *ui.SVG
}

var buttonTransition = &ui.Transition{
	Animation: ui.Animation{Duration: 60e6},
	Pose:      true,
	Colors:    true,
	Shadow:    true,
}

// Button is a key standing in its hole, 44 DIPs tall, with its legend
// printed on the cap in capitals. Attach OnClick on the returned Element.
func Button[V ui.StringValue](label V, p ButtonProps) ui.Element {
	return StyleButton(ui.ButtonBase(), label, p)
}

// StyleButton gives b, a button of any kind, as a menu's trigger, the look
// of Button.
func StyleButton[V ui.StringValue](b ui.Element, label V, p ButtonProps) ui.Element {
	down := keyFeel(b, p.Tone == Primary)

	var shape s.Attr
	if p.Round {
		shape = s.Of(s.Width(48), s.Height(48), s.Radius(999))
	} else {
		shape = s.Of(s.Height(44), s.MinWidth(72), s.Padding(0, 14), s.Radius(10))
	}

	fgOf := func(tk *theme.Tokens) s.Color {
		switch p.Tone {
		case Primary:
			return tk.OnKey
		case Danger:
			return s.RGB(255, 255, 255)
		default:
			return tk.Ink
		}
	}

	// A key keeps its own width in a column; s.AlignSelf(s.Stretch) widens it.
	b.FocusRingColor(s.Palette.Focus).Style(
		s.Cursor(s.CursorPointer),
		s.Align(s.Center), s.Justify(s.Center),
		s.AlignSelf(s.Start),
		ui.Animate(buttonTransition),
		shape,
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			d := down.Get()
			var face s.Attr
			switch p.Tone {
			case Primary:
				face = colorKeyAttr(tk, tk.KeyFace, tk.KeyShade(-0.03), tk.KeyShade(0.06), tk.KeyEdge, d)
			case Danger:
				red := s.Hex("#ff3b30")
				face = colorKeyAttr(tk, red, red, s.Hex("#ff5b50"), s.Hex("#b8251c"), d)
			default:
				face = lightKeyAttr(tk, d)
			}
			return s.Of(face, s.TextColor(fgOf(tk)))
		}),
	)

	staticLabel, dynamicLabel := readString(label)
	b.Children(func() {
		switch {
		case p.Icon != nil:
			ui.Icon(p.Icon).Style(s.Width(18), s.Height(18), s.TextColor(func() s.Color { return fgOf(theme.TokensOf()) }))
		case p.Round && dynamicLabel == nil && staticLabel == "":
			moreDots(fgOf)
		case dynamicLabel != nil || staticLabel != "":
			w := s.Medium
			if p.Tone != Secondary {
				w = s.Regular
			}
			upperText(label).Style(printedAttr(10), s.FontWeight(w))
		}
	})
	return b
}

// moreDots is the kit's "more" glyph: three dots in a row.
func moreDots(colorFn func(*theme.Tokens) s.Color) {
	ui.Row().Style(s.Gap(2)).Children(func() {
		for range 3 {
			ui.Box().Style(
				s.Width(3.4), s.Height(3.4), s.Radius(999),
				s.Background(func() s.Color { return colorFn(theme.TokensOf()) }),
			)
		}
	})
}
