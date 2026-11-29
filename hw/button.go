package hw

import (
	"strings"

	"github.com/akring/spec01-mygo/theme"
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

// Button is a key standing in its hole, 44 DIPs tall, with its legend
// printed on the cap in capitals. It reports Clicked as any button does.
func Button(c *ui.Context, label string, p ButtonProps) ui.Element {
	return StyleButton(c, ui.ButtonBase(c), label, p)
}

// StyleButton gives b, a button of any kind, as a menu's trigger, the look
// of Button.
func StyleButton(c *ui.Context, b ui.Element, label string, p ButtonProps) ui.Element {
	tk := theme.TokensOf(c)
	down := b.Pressed()
	keyFeel(b, p.Tone == Primary)
	// A key keeps its own width in a column; .AlignSelf(ui.Stretch) widens it.
	b.Cursor(ui.CursorPointer).Center().AlignSelf(ui.Start).FocusRingColor(tk.KeyFace).
		Transition(ui.ElementTransition{Duration: 60e6})

	if p.Round {
		b.Size(48, 48).Radius(999)
	} else {
		b.Height(44).MinWidth(72).PaddingX(14).Radius(tk.KeyRadius)
	}

	fg := tk.Ink
	switch p.Tone {
	case Primary:
		colorKey(b, tk.KeyFace, tk.KeyShade(-0.03), tk.KeyShade(0.06), tk.KeyEdge, down)
		fg = tk.OnKey
	case Danger:
		red := ui.Hex("#ff3b30")
		colorKey(b, red, red, ui.Hex("#ff5b50"), ui.Hex("#b8251c"), down)
		fg = ui.RGB(255, 255, 255)
	default:
		lightKey(b, tk, down)
	}
	b.TextColor(fg)

	b.Children(func() {
		switch {
		case p.Icon != nil:
			ui.Icon(c, p.Icon).Size(18, 18).TextColor(fg)
		case p.Round && label == "":
			moreDots(c, fg)
		case label != "":
			w := 500
			if p.Tone != Secondary {
				w = 400
			}
			printed(ui.Text(c, strings.ToUpper(label)), 10).FontWeight(w)
		}
	})
	return b
}

// moreDots is the kit's "more" glyph: three dots in a row.
func moreDots(c *ui.Context, color ui.Color) {
	ui.Row(c).Gap(2).Children(func() {
		for range 3 {
			ui.Box(c).Size(3.4, 3.4).Radius(999).Background(color)
		}
	})
}
