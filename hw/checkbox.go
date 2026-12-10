package hw

import (
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// wallSteps are the colors of a latching key's wall, from the cap down, a
// step for each DIP of its height.
var wallSteps = []s.Color{
	s.RGB(27, 27, 26), s.RGB(25, 25, 24), s.RGB(23, 23, 22), s.RGB(21, 21, 20),
	s.RGB(19, 19, 18), s.RGB(17, 17, 16), s.RGB(15, 15, 14), s.RGB(13, 13, 12),
	s.RGB(11, 11, 10), s.RGB(10, 10, 9), s.RGB(9, 9, 8),
}

const latchTravel = 11

var (
	checkboxWellGrad = ui.LinearGradient{Angle: 180, From: s.RGB(11, 11, 10), To: s.RGB(26, 26, 25)}
	checkboxDownGrad = ui.LinearGradient{Angle: 180, From: s.RGB(44, 44, 42), To: s.RGB(28, 28, 27)}
	checkboxUpGrad   = ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: s.RGB(68, 68, 63), At: 0},
		{Color: s.RGB(42, 42, 40), At: 0.55},
		{Color: s.RGB(33, 33, 31), At: 1},
	}}
)

// Checkbox is a latching key: a dark cap standing 11 DIPs out of its well,
// its legend printed on it, that stays down in the well while checked. It
// toggles checked.
func Checkbox[V ui.StringValue](label V, checked *ui.Signal[bool]) ui.Element {
	var key ui.Element

	// The well the key stands in.
	ui.Box().Style(
		s.Width(s.Fill), s.Padding(6), s.Radius(10),
		ui.GradientFill(checkboxWellGrad),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Shadow(
				inSh(0, 3, 6, 0, s.RGBA(0, 0, 0, 0.765)),
				inSh(0, -1, 0, 0, s.RGBA(255, 255, 255, 0.06)),
				sh(0, 1, 0, 0, tk.Emboss(1)),
				sh(0, -1, 0, 0, tk.Cast(0.07)),
			)
		}),
	).Children(func() {
		key = ui.CheckboxBase(checked)
		pressed := latchFeel(key, checked)
		lift := ui.AnimateTo(func() float32 {
			switch {
			case pressed.Get():
				return -1
			case checked.Get():
				return 0
			default:
				return latchTravel
			}
		}, detentIn(140e6))

		key.FocusRingColor(s.Palette.Focus).Style(
			s.Width(s.Fill), s.Height(40), s.Radius(10),
			s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				l := lift.Get()
				down := checked.Get() || pressed.Get()
				var grad ui.Gradient
				var shadows []s.BoxShadow
				if down {
					grad = checkboxDownGrad
					shadows = append(shadows,
						inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.07)),
						inSh(0, 2, 6, 0, s.RGBA(0, 0, 0, 0.45)),
					)
				} else {
					grad = checkboxUpGrad
					shadows = append(shadows,
						inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.18)),
						inSh(0, -2, 2, 0, s.RGBA(0, 0, 0, 0.404)),
					)
				}
				// The wall: one step for each DIP the cap stands out.
				h := max(0, l)
				for i, col := range wallSteps {
					shadows = append(shadows, sh(0, h*float32(i+1)/latchTravel, 0, 0, col))
				}
				shadows = append(shadows, sh(0, h+2, h*0.9+1, 0, s.RGBA(0, 0, 0, 0.63)))
				return s.Of(s.Y(-l), ui.GradientFill(grad), s.Shadow(shadows))
			}),
		).Children(func() {
			upperText(label).Style(
				printedAttr(8),
				s.TextColor(s.RGB(241, 241, 238)),
				s.LetterSpacing(0.8),
				ui.TextShadow(0, 1, 1, s.RGBA(0, 0, 0, 0.6)),
				s.Opacity(func() float32 {
					if checked.Get() {
						return 0.75
					}
					return 1
				}),
			)
		})
	})
	return key
}
