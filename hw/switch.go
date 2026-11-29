package hw

import (
	"github.com/akring/spec01-mygo/sound"
	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Switch is a toggle: a white thumb in a recessed pill, the pill filling
// with the key color when on, between printed OFF and ON, under its label.
// It toggles on and reports Changed as a switch does.
func Switch(c *ui.Context, label string, on *bool) ui.Element {
	tk := theme.TokensOf(c)
	var sw ui.Element
	ui.Column(c).AlignItems(ui.Center).Gap(10).Children(func() {
		if label != "" {
			Label(c, label)
		}
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			printed(ui.Text(c, "OFF"), 8.5).TextColor(tk.Dim)
			sw = SwitchControl(c, on)
			printed(ui.Text(c, "ON"), 8.5).TextColor(tk.Dim)
		})
	})
	return sw
}

// SwitchControl is Switch's pill and thumb alone, without its label and
// printing.
func SwitchControl(c *ui.Context, on *bool) ui.Element {
	tk := theme.TokensOf(c)
	sw := ui.SwitchBase(c, on).Size(52, 28).Padding(3).Radius(999).
		Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace).
		Transition(ui.ElementTransition{Duration: 120e6, Colors: true})
	if *on {
		sw.Background(tk.KeyFace).
			InsetShadow(0, 1, 3, 0, tk.KeyShade(-0.084)).
			InsetShadow(0, 0, 0, 1, ui.RGBA(0, 0, 0, 0.035))
	} else {
		sw.Background(tk.WellDark).
			InsetShadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.1)).
			InsetShadow(0, 0, 0, 1, ui.RGBA(0, 0, 0, 0.03))
	}
	// Dragged, the thumb follows the pointer and settles on whichever side
	// is nearer when let go, over the toggle the release would make.
	const travel = 24
	d := ui.Local(sw, "drag", func() drag { return drag{} })
	from := ui.Local(sw, "from", func() bool { return *on })
	was := d.active
	d.track(sw)
	if d.active && !was {
		*from = *on
	}
	start := float32(0)
	if *from {
		start = travel
	}
	pos := max(0, min(travel, start+d.x-d.x0))
	if d.dropped() {
		*on = pos > travel/2
	}
	x := float32(0)
	if *on {
		x = travel
	}
	x = sw.AnimateTo("thumb", x, detentIn(120e6))
	if d.dragging() {
		x = pos
	}
	if watch(sw, boolInt(*on)) {
		sound.Feel(sound.DownPrimary)
	}
	sw.Children(func() {
		ui.Box(c).Size(22, 22).Radius(999).Translate(x, 0).
			LinearGradient(ui.LinearGradient{Angle: 180, From: ui.RGB(255, 255, 255), To: ui.RGB(242, 242, 241)}).
			Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.07)).
			Shadow(0, 1, 1.5, 0, ui.RGBA(0, 0, 0, 0.16)).
			Shadow(0, 2, 4, -1, ui.RGBA(0, 0, 0, 0.11)).
			Shadow(0, 4, 8, -4, ui.RGBA(0, 0, 0, 0.125))
	})
	return sw
}
