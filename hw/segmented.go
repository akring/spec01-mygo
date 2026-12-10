package hw

import (
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Segmented chooses one of options into selected: a light key slides along
// a recessed track to the chosen segment, and under the track each option
// has its LED, lit for the chosen one, and its printed name. A label, when
// given, is printed above.
func Segmented(label string, options []string, selected *ui.Signal[int]) ui.Element {
	n := len(options)
	var track ui.Element
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		parts := ui.SegmentedBase(selected)
		track = parts.Group
		share := 100 / float32(max(n, 1))

		// Dragging: the key follows the pointer across the track, the
		// segment under it is chosen as it passes, and it snaps into place
		// on release.
		dragging := ui.NewSignal(false)
		dragAt := ui.NewSignal(float32(0))
		var (
			active, moved bool
			x0            float32
		)
		updateDrag := func(winX float32) {
			b := track.Bounds()
			if b.W <= 0 {
				return
			}
			px := winX - b.X
			idx := max(0, min(n-1, int(px/b.W*float32(n))))
			selected.Set(idx)
			dragAt.Set(max(0, min(100-share, (px/b.W*100)-share/2)))
		}
		onSegPointer := func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				active, moved = true, false
				x0 = ev.Window.X
			case ui.PointerMove:
				if !active {
					return
				}
				if abs(ev.Window.X-x0) > 4 {
					moved = true
					dragging.Set(true)
				}
				if moved {
					updateDrag(ev.Window.X)
				}
			case ui.PointerRelease:
				if !active {
					return
				}
				if moved {
					updateDrag(ev.Window.X)
				}
				active, moved = false, false
				dragging.Set(false)
			case ui.PointerCancel:
				active, moved = false, false
				dragging.Set(false)
			}
		}

		animAt := ui.AnimateTo(func() float32 {
			return float32(selected.Get()) * share
		}, detentIn(200e6))

		watchInt(selected.Get, tick)

		track.Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(78)).Children(func() {
			// The track, recessed into the panel.
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
				s.Height(48), s.Radius(12), s.ZIndex(-1),
				s.Dynamic(func() s.Attr { return wellAttr(theme.TokensOf()) }),
			)

			// Printed rules between segments, but beside the chosen one.
			for i := 1; i < n; i++ {
				i := i
				ui.Box().PassThrough(true).Style(
					s.Position(s.Absolute), s.Left(s.Percent(float32(i)*share)),
					s.Top(15.2), s.Width(1), s.Height(17.6),
					s.Opacity(func() float32 {
						sel := selected.Get()
						if i == sel || i == sel+1 {
							return 0
						}
						return 1
					}),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						return s.Of(
							s.Background(tk.Cast(0.12)),
							s.Shadow(sh(1, 0, 0, 0, tk.Emboss(0.85))),
						)
					}),
				)
			}

			// The key that slides to the chosen segment.
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute),
				s.Left(func() s.Length {
					if dragging.Get() {
						return s.Percent(dragAt.Get())
					}
					return s.Percent(animAt.Get())
				}),
				s.Width(s.Percent(share)), s.Top(0), s.Height(48), s.Padding(4),
			).Children(func() {
				// PassThrough is the element's own: the key's face passes the
				// press to the segment under it too.
				ui.Box().PassThrough(true).Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Radius(9), s.Y(-1),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						return s.Of(
							ui.GradientFill(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
								{Color: tk.Gray(s.RGB(255, 255, 255), 0.36), At: 0},
								{Color: tk.Gray(s.RGB(243, 243, 241), 0.375), At: 0.7},
								{Color: tk.Gray(s.RGB(239, 239, 237), 0.40), At: 1},
							}}),
							s.Shadow(
								inSh(0, 1, 0, 0, tk.Rim(1)),
								sh(0, 2, 0, 0, tk.LightEdge),
								sh(0, 2.5, 1, 0, tk.Cast(0.063)),
								sh(0, 4, 7, -3, tk.Cast(0.09)),
							),
						)
					}),
				)
			})

			for i, opt := range options {
				i, opt := i, opt
				chosen := func() bool { return selected.Get() == i }
				seg := parts.Segment()
				seg.OnPointer(onSegPointer)
				seg.FocusRingColor(s.Palette.Focus).FocusRingOffset(-4).Style(
					s.Direction(s.Vertical), s.Grow(1), s.Basis(0), s.Height(78),
					s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorPointer),
				).Children(func() {
					ui.Box().Style(s.Height(57))
					lamp(chosen, func(tk *theme.Tokens) s.Color { return tk.KeyLamp })
					ui.Box().Style(s.Height(4))
					upperText(opt).Style(
						printedAttr(10),
						s.TextColor(func() s.Color {
							tk := theme.TokensOf()
							if chosen() {
								return tk.Ink
							}
							return tk.Dim
						}),
					)
				})
			}
		})
	})
	return track
}
