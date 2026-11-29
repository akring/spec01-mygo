package hw

import (
	"strings"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Segmented chooses one of options into selected: a light key slides along
// a recessed track to the chosen segment, and under the track each option
// has its LED, lit for the chosen one, and its printed name. A label, when
// given, is printed above.
func Segmented(c *ui.Context, label string, options []string, selected *int) ui.Element {
	tk := theme.TokensOf(c)
	n := len(options)
	var track ui.Element
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		parts := ui.SegmentedBase(c, selected, n)
		track = parts.Track
		share := 100 / float32(max(n, 1))

		// Dragging: the key follows the pointer across the track, the
		// segment under it is chosen as it passes, and it snaps into place
		// on release. A segment holds the press, so the track asks where the
		// pointer is and the segments whether one is pressed.
		holding := ui.Local(track, "held", func() bool { return false })
		d := ui.Local(track, "drag", func() drag { return drag{} })
		x, _, _ := track.PointerPosition()
		w := track.Bounds().W
		switch {
		case *holding && !d.active:
			*d = drag{active: true, x0: x, x: x}
		case *holding:
			d.x = x
			if abs(x-d.x0) > 4 {
				d.moved = true
			}
		case d.active:
			d.active, d.ended = false, true
		default:
			d.ended = false
		}
		under := func() int {
			if w <= 0 {
				return *selected
			}
			return max(0, min(n-1, int(d.x/w*float32(n))))
		}
		if d.moved && (d.active || d.ended) {
			*selected = under()
			if d.ended {
				d.moved = false
			}
		}
		at := track.AnimateTo("at", float32(*selected)*share, detentIn(200e6))
		if d.active && d.moved && w > 0 {
			// The key centered on the pointer, held within the track.
			at = max(0, min(100-share, (d.x/w*100)-share/2))
		}
		if watch(track, *selected) {
			tick()
		}

		track.Row().FillWidth().Height(78).Children(func() {
			// The track, recessed into the panel.
			well(ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(48).Radius(tk.FieldRadius), tk).ZIndex(-1).PassThrough()

			// Printed rules between segments, but beside the chosen one.
			for i := 1; i < n; i++ {
				if i == *selected || i == *selected+1 {
					continue
				}
				ui.Box(c).Absolute().LeftPercent(float32(i)*share).Top(15.2).Size(1, 17.6).
					Background(ui.RGBA(0, 0, 0, 0.12)).Shadow(1, 0, 0, 0, ui.RGBA(255, 255, 255, 0.85)).PassThrough()
			}

			// The key that slides to the chosen segment.
			ui.Box(c).Absolute().LeftPercent(at).WidthPercent(share).Top(0).Height(48).Padding(4).
				PassThrough().Children(func() {
				// PassThrough is the element's own: the key's face passes the
				// press to the segment under it too.
				key := ui.Box(c).Fill().Radius(9).Translate(0, -1).PassThrough()
				key.LinearGradient(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
					{Color: ui.RGB(255, 255, 255), At: 0},
					{Color: ui.RGB(243, 243, 241), At: 0.7},
					{Color: ui.RGB(239, 239, 237), At: 1},
				}}).
					InsetShadow(0, 1, 0, 0, ui.RGB(255, 255, 255)).
					Shadow(0, 2, 0, 0, tk.LightEdge).
					Shadow(0, 2.5, 1, 0, ui.RGBA(0, 0, 0, 0.063)).
					Shadow(0, 4, 7, -3, ui.RGBA(0, 0, 0, 0.09))
			})

			pressed := false
			for i, opt := range options {
				chosen := i == *selected
				seg := parts.Segment(i)
				pressed = pressed || held(seg)
				seg.Column().Grow(1).Basis(0).Height(78).AlignItems(ui.Center).
					Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace).FocusRingOffset(-4)
				seg.Children(func() {
					ui.Box(c).Height(57)
					lamp(c, tk, chosen, tk.KeyLamp)
					ui.Box(c).Height(4)
					t := printed(ui.Text(c, strings.ToUpper(opt)), 10)
					if chosen {
						t.TextColor(tk.Ink)
					} else {
						t.TextColor(tk.Dim)
					}
				})
			}
			*holding = pressed
		})
	})
	return track
}
