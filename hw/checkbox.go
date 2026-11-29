package hw

import (
	"strings"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// wallSteps are the colors of a latching key's wall, from the cap down, a
// step for each DIP of its height.
var wallSteps = []ui.Color{
	ui.RGB(27, 27, 26), ui.RGB(25, 25, 24), ui.RGB(23, 23, 22), ui.RGB(21, 21, 20),
	ui.RGB(19, 19, 18), ui.RGB(17, 17, 16), ui.RGB(15, 15, 14), ui.RGB(13, 13, 12),
	ui.RGB(11, 11, 10), ui.RGB(10, 10, 9), ui.RGB(9, 9, 8),
}

const latchTravel = 11

// Checkbox is a latching key: a dark cap standing 11 DIPs out of its well,
// its legend printed on it, that stays down in the well while checked. It
// toggles checked and reports Changed as a check box does.
func Checkbox(c *ui.Context, label string, checked *bool) ui.Element {
	tk := theme.TokensOf(c)
	var key ui.Element

	// The well the key stands in.
	ui.Box(c).FillWidth().Padding(6).Radius(tk.KeyRadius).
		LinearGradient(ui.LinearGradient{Angle: 180, From: ui.RGB(11, 11, 10), To: ui.RGB(26, 26, 25)}).
		InsetShadow(0, 3, 6, 0, ui.RGBA(0, 0, 0, 0.765)).
		InsetShadow(0, -1, 0, 0, ui.RGBA(255, 255, 255, 0.06)).
		Shadow(0, 1, 0, 0, ui.RGB(255, 255, 255)).
		Shadow(0, -1, 0, 0, ui.RGBA(0, 0, 0, 0.07)).
		Children(func() {
			key = ui.CheckboxBase(c, checked)
			pressed := latchFeel(c, key, *checked)
			lift := float32(latchTravel)
			switch {
			case pressed:
				lift = -1
			case *checked:
				lift = 0
			}
			lift = key.AnimateTo("lift", lift, detentIn(140e6))
			key.FillWidth().Height(40).Radius(tk.KeyRadius).Center().Cursor(ui.CursorPointer).
				FocusRingColor(tk.KeyFace).Translate(0, -lift)
			if *checked || pressed {
				key.LinearGradient(ui.LinearGradient{Angle: 180, From: ui.RGB(44, 44, 42), To: ui.RGB(28, 28, 27)}).
					InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.07)).
					InsetShadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, 0.45))
			} else {
				key.LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: ui.RGB(68, 68, 63), At: 0},
					{Color: ui.RGB(42, 42, 40), At: 0.55},
					{Color: ui.RGB(33, 33, 31), At: 1},
				}}).
					InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.18)).
					InsetShadow(0, -2, 2, 0, ui.RGBA(0, 0, 0, 0.404))
			}
			// The wall: one step for each DIP the cap stands out.
			h := max(0, lift)
			for i, col := range wallSteps {
				key.Shadow(0, h*float32(i+1)/latchTravel, 0, 0, col)
			}
			key.Shadow(0, h+2, h*0.9+1, 0, ui.RGBA(0, 0, 0, 0.63))

			key.Children(func() {
				t := printed(ui.Text(c, strings.ToUpper(label)), 8).
					TextColor(ui.RGB(241, 241, 238)).LetterSpacing(0.8).
					TextShadow(0, 1, 1, ui.RGBA(0, 0, 0, 0.6))
				if *checked {
					t.Opacity(0.75)
				}
			})
		})
	return key
}
