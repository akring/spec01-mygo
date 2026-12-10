package hw

import (
	"github.com/akring/spec01-mygo/sound"
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var switchTransition = &ui.Transition{
	Animation: ui.Animation{Duration: 120e6},
	Colors:    true,
}

// Switch is a toggle: a white thumb in a recessed pill, the pill filling
// with the key color when on, between printed OFF and ON, under its label.
func Switch[V ui.StringValue](label V, on *ui.Signal[bool]) ui.Element {
	var sw ui.Element
	staticLabel, dynamicLabel := readString(label)
	ui.Column().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
		if dynamicLabel != nil || staticLabel != "" {
			Label(label)
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text("OFF").Style(printedAttr(8.5), s.TextColor(s.Palette.TextMuted))
			sw = SwitchControl(on)
			ui.Text("ON").Style(printedAttr(8.5), s.TextColor(s.Palette.TextMuted))
		})
	})
	return sw
}

// SwitchControl is Switch's pill and thumb alone, without its label and
// printing.
func SwitchControl(on *ui.Signal[bool]) ui.Element {
	const travel = float32(24)

	sw := ui.SwitchBase(on)

	// Dragged, the thumb follows the pointer and settles on whichever side
	// is nearer when let go, over the toggle the release would make.
	dragging := ui.NewSignal(false)
	dragX := ui.NewSignal(float32(0))
	var (
		active, moved bool
		x0            float32
		from          bool
		justDropped   bool
	)
	sw.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			active, moved, justDropped = true, false, false
			x0 = ev.X
			from = on.Peek()
		case ui.PointerMove:
			if !active {
				return
			}
			if abs(ev.X-x0) > 3 {
				moved = true
				dragging.Set(true)
			}
			if moved {
				start := float32(0)
				if from {
					start = travel
				}
				dragX.Set(max(0, min(travel, start+ev.X-x0)))
			}
		case ui.PointerRelease:
			if !active {
				return
			}
			wasMoved := moved
			active, moved = false, false
			dragging.Set(false)
			if wasMoved {
				start := float32(0)
				if from {
					start = travel
				}
				pos := max(0, min(travel, start+ev.X-x0))
				justDropped = true
				next := pos > travel/2
				if on.Peek() != next {
					on.Set(next)
					sw.SetChanged()
				}
			}
		case ui.PointerCancel:
			active, moved = false, false
			dragging.Set(false)
		}
	})
	sw.OnClick(func() {
		if justDropped {
			justDropped = false
			return
		}
		on.Set(!on.Peek())
		sw.SetChanged()
	})

	animX := ui.AnimateTo(func() float32 {
		if on.Get() {
			return travel
		}
		return 0
	}, detentIn(120e6))

	watchInt(func() int { return boolInt(on.Get()) }, func() {
		sound.Feel(sound.DownPrimary)
	})

	sw.FocusRingColor(s.Palette.Focus).Style(
		s.Width(52), s.Height(28), s.Padding(3), s.Radius(999),
		s.Cursor(s.CursorPointer),
		ui.Animate(switchTransition),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			if on.Get() {
				return s.Of(
					s.Background(tk.KeyFace),
					s.Shadow(
						inSh(0, 1, 3, 0, tk.KeyShade(-0.084)),
						inSh(0, 0, 0, 1, s.RGBA(0, 0, 0, 0.035)),
					),
				)
			}
			return s.Of(
				s.Background(tk.WellDark),
				s.Shadow(
					inSh(0, 1, 3, 0, tk.Cast(0.1)),
					inSh(0, 0, 0, 1, tk.Cast(0.03)),
				),
			)
		}),
	).Children(func() {
		ui.Box().Style(
			s.Width(22), s.Height(22), s.Radius(999),
			s.X(func() float32 {
				if dragging.Get() {
					return dragX.Get()
				}
				return animX.Get()
			}),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(
					ui.GradientFill(ui.LinearGradient{
						Angle: 180,
						From:  tk.Gray(s.RGB(255, 255, 255), 0.58),
						To:    tk.Gray(s.RGB(242, 242, 241), 0.48),
					}),
					s.Shadow(
						sh(0, 0, 0, 0.5, s.RGBA(0, 0, 0, 0.07)),
						sh(0, 1, 1.5, 0, tk.Cast(0.16)),
						sh(0, 2, 4, -1, tk.Cast(0.11)),
						sh(0, 4, 8, -4, tk.Cast(0.125)),
					),
				)
			}),
		)
	})
	return sw
}
