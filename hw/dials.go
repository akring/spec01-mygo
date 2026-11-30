package hw

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// RockerPart is a part of a ButtonGroup: its legend or icon, and a name for
// assistive technology.
type RockerPart struct {
	Label string
	Icon  *ui.SVG
	// Text, when set, is printed on the part in place of the icon.
	Text string
	// Repeat steps the part once as it is pressed and, held, again and
	// again, as for volume or seeking; otherwise it acts as it clicks.
	Repeat bool
}

// ButtonGroup is a rocker: one long key cap split into parts, tilting toward
// the part pressed, across or (Vertical) down. Primary makes it a dark key.
// It returns the index of the part clicked this frame, or -1.
func ButtonGroup(c *ui.Context, parts []RockerPart, vertical, primary bool) int {
	tk := theme.TokensOf(c)
	clicked := -1
	r := float32(11)
	baseTop, baseBottom := tk.Gray(ui.RGB(218, 218, 214), 0.21), tk.Gray(ui.RGB(203, 203, 198), 0.16)
	ink, rule, emboss := tk.Gray(ui.RGB(42, 42, 40), 0.93), tk.Cast(0.13), tk.Emboss(0.95)
	if primary {
		baseTop, baseBottom = tk.Gray(ui.RGB(22, 22, 21), 0.12), tk.Gray(ui.RGB(10, 10, 10), 0.08)
		ink, rule, emboss = ui.RGB(241, 241, 238), ui.RGBA(0, 0, 0, 0.6), ui.RGBA(255, 255, 255, 0.09)
	}
	ui.Box(c).Padding(4, 0, 0, 0).AlignSelf(ui.Start).Role(ui.RoleGroup).Children(func() {
		// The base the cap rocks on.
		ui.Box(c).Absolute().Top(4).Left(0).Right(0).Bottom(0).Radius(r).ZIndex(-1).
			LinearGradient(ui.LinearGradient{Angle: 180, From: baseTop, To: baseBottom}).
			Shadow(0, 0, 0.5, 0, shade(tk, 0.404)).
			Shadow(0, 1, 0.5, 0, shade(tk, 0.145)).
			Shadow(0.5, 2, 3, 0, shade(tk, 0.125))
		cap := ui.Box(c).Radius(r).Translate(0, -3).Clip()
		if vertical {
			cap.Column()
		} else {
			cap.Row()
		}
		if primary {
			cap.LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: ui.RGB(65, 65, 61), At: 0}, {Color: ui.RGB(42, 42, 40), At: 0.55}, {Color: ui.RGB(34, 34, 32), At: 1},
			}}).InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.18)).InsetShadow(0, -1, 1, 0, ui.RGBA(0, 0, 0, 0.4))
		} else {
			cap.Background(tk.Gray(ui.RGB(246, 246, 244), 0.39)).
				InsetShadow(0, 1, 0, 0, tk.Rim(1)).InsetShadow(0, -1, 0, 0, tk.Cast(0.04))
		}
		cap.Children(func() {
			for i, p := range parts {
				b := ui.ButtonBase(c).Label(p.Label).Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace).
					FocusRingOffset(-3).Center().TextColor(ink)
				if vertical {
					b.Size(56, 42)
				} else {
					b.Height(40).PaddingX(12).MinWidth(48)
				}
				if keyFeel(c, b, false) {
					// The cap tilts down under the part pressed.
					b.Background(tk.Cast(0.06)).InsetShadow(0, 2, 4, 0, tk.Cast(0.12))
				}
				b.Children(func() {
					if i > 0 {
						if vertical {
							ui.Box(c).Absolute().Top(0).Left(14.5).Right(14.5).Height(1).Background(rule).
								Shadow(0, 1, 0, 0, emboss)
						} else {
							ui.Box(c).Absolute().Left(0).Top(10.4).Bottom(10.4).Width(1).Background(rule).
								Shadow(1, 0, 0, 0, emboss)
						}
					}
					switch {
					case p.Text != "":
						printed(ui.Text(c, strings.ToUpper(p.Text)), 9)
					case p.Icon != nil:
						ui.Icon(c, p.Icon).Size(14, 14)
					default:
						printed(ui.Text(c, strings.ToUpper(p.Label)), 9)
					}
				})
				if p.Repeat && repeating(c, b) || !p.Repeat && b.Clicked() {
					clicked = i
				}
			}
		})
	})
	return clicked
}

// SlideSwitch is a lever sliding in a slot between printed positions,
// across or (Vertical) down, choosing one of options into selected.
func SlideSwitch(c *ui.Context, label string, options []string, selected *int, vertical bool) ui.Element {
	tk := theme.TokensOf(c)
	n := len(options)
	var e ui.Element
	ui.Column(c).Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		e = ui.Box(c).Role(ui.RoleRadioGroup)
		// Pressed anywhere along it, the lever follows the pointer, choosing
		// the position nearest as it passes, and snaps there on release. A
		// stop holds the press, so the switch asks where the pointer is and
		// the stops whether one is pressed.
		holding := ui.Local(e, "held", func() bool { return false })
		px, py, _ := e.PointerPosition()
		b := e.Bounds()
		follow := float32(-1)
		if *holding && b.W > 0 {
			share := px / b.W
			if vertical {
				share = py / b.H
			}
			follow = max(0, min(float32(n-1), share*float32(n)-0.5))
			*selected = int(follow + 0.5)
		}
		at := e.AnimateTo("at", float32(*selected), detentIn(140e6))
		if follow >= 0 {
			at = follow
		}
		if watch(e, *selected) {
			tick()
		}
		pressed := false
		slot := func(s ui.Element) ui.Element {
			return s.ZIndex(-1).Radius(3).
				LinearGradient(ui.LinearGradient{Angle: 90, From: tk.Gray(ui.RGB(27, 27, 26), 0.13), To: tk.Gray(ui.RGB(44, 44, 42), 0.17)}).
				InsetShadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.5)).
				Shadow(0, 0, 0, 1, ui.RGBA(0, 0, 0, 0.06)).
				Shadow(0, 1, 0, 1, tk.Emboss(0.8))
		}
		lever := func(l ui.Element, stripes float32) ui.Element {
			l.ZIndex(1).Radius(4).PassThrough().
				LinearGradient(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
					{Color: tk.Gray(ui.RGB(255, 255, 255), 0.42), At: 0}, {Color: tk.Gray(ui.RGB(239, 239, 236), 0.44), At: 0.7}, {Color: tk.Gray(ui.RGB(233, 233, 230), 0.47), At: 1},
				}}).
				InsetShadow(0, 1, 0, 0, tk.Rim(1)).
				Shadow(0, 0, 0, 0.5, tk.Cast(0.18)).
				Shadow(0, 2, 0, 0, tk.Gray(ui.RGB(210, 210, 206), 0.2)).
				Shadow(0, 2.5, 1, 0, tk.Cast(0.125)).
				Shadow(0, 4, 8, -3, tk.Cast(0.16))
			return l.Draw(func(p *ui.Painter, r ui.Rect) {
				// The grip: fine ridges across the lever.
				for i := float32(0); i < 4; i++ {
					if stripes > 0 {
						x := r.X + r.W/2 - 4.5 + i*3
						p.Line(x, r.Y+5, x, r.Y+r.H-5, 1, tk.Cast(0.12))
					} else {
						y := r.Y + r.H/2 - 4.5 + i*3
						p.Line(r.X+5, y, r.X+r.W-5, y, 1, tk.Cast(0.12))
					}
				}
			})
		}
		stop := func(i int, s ui.Element) {
			chosen := i == *selected
			col, tick := tk.Gray(ui.RGB(138, 137, 132), 0.70), tk.Gray(ui.RGB(181, 180, 175), 0.50)
			if chosen {
				col, tick = tk.Ink, tk.KeyInk
			}
			s.Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace).Children(func() {
				if vertical {
					ui.Box(c).Absolute().Left(30).Top(16.5).Size(7, 1).Background(tick)
				} else {
					ui.Box(c).Absolute().Top(27).Left(31.5).Size(1, 6).Background(tick)
				}
				printed(ui.Text(c, strings.ToUpper(options[i])), 8.5).TextColor(col)
			})
		}
		if vertical {
			e.Column().Size(70, float32(n*34)).Children(func() {
				slot(ui.Box(c).Absolute().Left(11).Top(11).Bottom(11).Width(6))
				lever(ui.Box(c).Absolute().Left(1).Top(8+at*34).Size(26, 16), 0)
				for i := range options {
					r := ui.RadioBase(c, selected, i)
					pressed = pressed || held(r)
					stop(i, r.FillWidth().Height(34).Padding(0, 0, 0, 44).AlignItems(ui.Center))
				}
			})
		} else {
			e.Row().Size(float32(n*64), 50).Children(func() {
				slot(ui.Box(c).Absolute().Top(9).Left(26).Right(26).Height(6))
				lever(ui.Box(c).Absolute().Top(-2).Left(24+at*64).Size(16, 26), 1)
				for i := range options {
					r := ui.RadioBase(c, selected, i)
					pressed = pressed || held(r)
					stop(i, r.Size(64, 50).Padding(0, 0, 4, 0).Justify(ui.End).AlignItems(ui.Center).Column())
				}
			})
		}
		*holding = pressed
	})
	return e
}

// polar returns the point r from (cx, cy) at deg degrees clockwise from up.
func polar(cx, cy, r, deg float32) (float32, float32) {
	a := float64(deg-90) * math.Pi / 180
	return cx + r*float32(math.Cos(a)), cy + r*float32(math.Sin(a))
}

func ray(p *ui.Painter, cx, cy, r0, r1, deg, width float32, col ui.Color) {
	x0, y0 := polar(cx, cy, r0, deg)
	x1, y1 := polar(cx, cy, r1, deg)
	path := (&ui.Path{}).MoveTo(x0, y0).LineTo(x1, y1)
	p.StrokePath(path.Cap(ui.ButtCap), width, col)
}

// Knob is a flat knob turned by dragging up and down, or with the arrow
// keys: a white cap with a dark rim and a dot at its angle, a printed scale
// lit up to the value, the value read out under it, and its label. value
// goes from 0 to 100. It reports Changed.
func Knob(c *ui.Context, label string, value *float64) ui.Element {
	tk := theme.TokensOf(c)
	const ticks = 27
	var dial ui.Element
	ui.Column(c).Width(72).Gap(6).AlignItems(ui.Center).Children(func() {
		dial = ui.Box(c).Size(72, 72).Radius(999).Focusable().Cursor(ui.CursorResizeNS).
			Role(ui.RoleSlider).Label(label).FocusRingColor(tk.KeyFace).FocusRingOffset(-6)
		old := *value
		if _, dy, ok := dial.Dragged(); ok {
			*value -= float64(dy) / 2
		}
		if dial.Shortcut(0, ui.KeyUp) || dial.Shortcut(0, ui.KeyRight) {
			*value++
		}
		if dial.Shortcut(0, ui.KeyDown) || dial.Shortcut(0, ui.KeyLeft) {
			*value--
		}
		*value = max(0, min(100, *value))
		// A tick as each tick of the scale lights or goes out.
		if watch(dial, int(*value*ticks/100)) {
			tick()
		}
		if math.Round(*value) != math.Round(old) {
			dial.SetChanged()
		}
		share := float32(*value / 100)
		lit := int(share * ticks)
		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for i := 0; i <= ticks; i++ {
				deg := -135 + float32(i)/ticks*270
				w := float32(1)
				if i%9 == 0 {
					w = 2
				}
				col := tk.Gray(ui.RGB(154, 154, 150), 0.46)
				if i <= lit {
					col = tk.KeyLamp
				}
				ray(p, cx, cy, r.W/2*0.8, r.W/2, deg, w, col)
			}
		})
		dial.Children(func() {
			ui.Box(c).Absolute().Top(12).Left(12).Size(48, 48).Radius(999).
				RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.3}, Stops: []ui.GradientStop{
					{Color: tk.Gray(ui.RGB(255, 255, 255), 0.45), At: 0}, {Color: tk.Gray(ui.RGB(243, 243, 242), 0.37), At: 0.7},
				}}).
				Shadow(0, 0, 0, 2, tk.Gray(ui.RGB(44, 44, 43), 0.12)).
				Shadow(0.5, 1.5, 1.5, 0, shade(tk, 0.18)).
				Shadow(1, 3, 5, 0, shade(tk, 0.11)).
				Shadow(2, 5, 9, -3, shade(tk, 0.11)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					x, y := polar(r.X+r.W/2, r.Y+r.H/2, 15.5, share*270-135)
					dot := ui.Rect{X: x - 2.1, Y: y - 2.1, W: 4.2, H: 4.2}
					p.Shadow(dot, 2.1, 0, 0, 2, 0, tk.KeyFace.Alpha(0.55))
					p.Fill(dot, tk.Pick(tk.KeyFace, tk.KeyInk), 2.1)
				})
		})
		ui.Text(c, fmt.Sprintf("%.0f", *value)).FontSize(15).FontWeight(300).FontFeatures("tnum").
			Padding(2, 0).TextShadow(0, 1, 0, tk.Emboss(1))
		Label(c, label)
	})
	return dial
}

// ModeDial is a rotary selector: a knurled knob whose pointer turns to one
// of the stops printed around it on a scale, chosen into selected by
// clicking a stop or the knob's side, or with the arrow keys. sweep is the
// angle the stops span, 240 when 0.
func ModeDial(c *ui.Context, label string, stops []string, selected *int, sweep float32) ui.Element {
	tk := theme.TokensOf(c)
	if sweep <= 0 {
		sweep = 240
	}
	n := len(stops)
	step := float32(0)
	if n > 1 {
		step = sweep / float32(n-1)
	}
	angle := func(i int) float32 { return -sweep/2 + float32(i)*step }
	var dial ui.Element
	ui.Column(c).Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		const size, cx, cy = 214, 107, 107
		dial = ui.Box(c).Size(size, 184).Role(ui.RoleRadioGroup).Label(label)
		turn := dial.AnimateTo("turn", angle(*selected), detentIn(220e6))
		// Held on the knob or a stop, the pointer turns the dial to the stop
		// nearest its angle, wherever it goes.
		grip := ui.Local(dial, "held", func() bool { return false })
		stopHeld := false
		if x, y, _ := dial.PointerPosition(); *grip || held(dial) {
			a := float32(math.Atan2(float64(x-cx), float64(-(y-cy)))) * 180 / math.Pi
			best := 0
			for i := range stops {
				if abs(angle(i)-a) < abs(angle(best)-a) {
					best = i
				}
			}
			*selected = best
		}
		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			// The printed scale: a tick every 6 degrees across the sweep.
			ink := tk.Gray(ui.RGB(106, 105, 100), 0.70)
			for d := -sweep/2 - 3; d <= sweep/2+3; d += 6 {
				ray(p, r.X+cx, r.Y+cy, 99, 105, d, 1.1, ink)
			}
		})
		dial.Children(func() {
			// The knob: knurled edge, a white cap and its pointer. The body, its
			// shadow and the light on its cap stay put, as on a real knob
			// under a lamp; only the knurling and the pointer turn.
			ui.Box(c).Absolute().Left(cx-40).Top(cy-43).Size(80, 80).Radius(999).PassThrough().
				Shadow(0, 3, 0, 0, tk.Gray(ui.RGB(196, 195, 190), 0.17)).
				Shadow(0, 3, 0, 0.5, tk.Cast(0.1)).
				Shadow(0.5, 4, 2, 0, shade(tk, 0.18)).
				Shadow(1, 8, 14, -3, shade(tk, 0.16)).
				Background(tk.Gray(ui.RGB(217, 216, 211), 0.33)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					kx, ky := r.X+r.W/2, r.Y+r.H/2
					for d := float32(0); d < 360; d += 4 {
						ray(p, kx, ky, 36, 40, d+turn, 1.2, tk.Gray(ui.RGB(200, 199, 194), 0.24))
					}
				}).
				Children(func() {
					ui.Box(c).Absolute().Left(4).Top(4).Size(72, 72).Radius(999).PassThrough().
						RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.35, Y: 0.25}, Stops: []ui.GradientStop{
							{Color: tk.Gray(ui.RGB(255, 255, 255), 0.47), At: 0}, {Color: tk.Gray(ui.RGB(233, 232, 228), 0.39), At: 0.6}, {Color: tk.Gray(ui.RGB(220, 219, 214), 0.35), At: 1},
						}}).
						InsetShadow(0, 1, 0, 0, tk.Rim(1)).
						Draw(func(p *ui.Painter, r ui.Rect) {
							// The pointer, from 13 to 29 DIPs out, at the dial's angle.
							x0, y0 := polar(r.X+r.W/2, r.Y+r.H/2, 13.5, turn)
							x1, y1 := polar(r.X+r.W/2, r.Y+r.H/2, 27.5, turn)
							p.StrokePath((&ui.Path{}).MoveTo(x0, y0).LineTo(x1, y1), 3, tk.Pick(tk.KeyFace, tk.KeyInk))
						})
				})
			for i, s := range stops {
				x, y := polar(cx, cy, 74, angle(i))
				chosen := i == *selected
				st := ui.RadioBase(c, selected, i)
				stopHeld = stopHeld || held(st)
				st.Absolute().Left(x).Top(y).Height(20).PaddingX(5).Radius(10).
					TranslatePercent(-50, -50).Center().Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace)
				if chosen {
					st.Background(tk.KeyFace).Shadow(0, 1, 0, 0, tk.Emboss(0.6))
				}
				st.Children(func() {
					t := printed(ui.Text(c, strings.ToUpper(s)), 8)
					if chosen {
						t.TextColor(tk.OnKey)
					} else {
						t.TextColor(legendInk(tk))
					}
				})
			}
		})
		*grip = stopHeld
		if watch(dial, *selected) {
			tick()
		}
	})
	return dial
}

func abs(x float32) float32 { return float32(math.Abs(float64(x))) }

// crossPath is the D-pad's cap: one outline, its outer corners rounded at
// 9 and its inner ones filleted at 4, as the kit's SVG draws it on a 108
// grid, here scaled to span DIPs from (x, y).
func crossPath(x, y, span float32) *ui.Path {
	k := span / 108
	pt := func(px, py float32) (float32, float32) { return x + px*k, y + py*k }
	p := &ui.Path{}
	p.MoveTo(pt(45, 0))
	// Each step is a line to a point, then a quarter circle round the
	// corner where the two straight edges would meet, to its end.
	steps := [][6]float32{
		{63, 0, 72, 0, 72, 9}, {72, 32, 72, 36, 76, 36}, {99, 36, 108, 36, 108, 45},
		{108, 63, 108, 72, 99, 72}, {76, 72, 72, 72, 72, 76}, {72, 99, 72, 108, 63, 108},
		{45, 108, 36, 108, 36, 99}, {36, 76, 36, 72, 32, 72}, {9, 72, 0, 72, 0, 63},
		{0, 45, 0, 36, 9, 36}, {32, 36, 36, 36, 36, 32}, {36, 9, 36, 0, 45, 0},
	}
	const c = 0.5523 // a cubic's handles for a quarter circle
	for _, st := range steps {
		x0, y0 := pt(st[0], st[1])
		cx, cy := pt(st[2], st[3])
		x1, y1 := pt(st[4], st[5])
		p.LineTo(x0, y0)
		p.CubeTo(x0+c*(cx-x0), y0+c*(cy-y0), x1+c*(cx-x1), y1+c*(cy-y1), x1, y1)
	}
	return p.Close()
}

// DPad is a four-way directional pad: one matte cross-shaped cap standing
// in a round well, rocking on its middle toward the arm pressed, as the
// kit's does: the middle sinks, the pressed end tips down to the well and
// turns from the light, the opposite end rises. Held, an arm presses again
// and again. It returns the direction pressed this frame, 'U', 'D', 'L' or
// 'R', or 0; the arrow keys press it too while it has the focus.
func DPad(c *ui.Context, label string) rune {
	tk := theme.TokensOf(c)
	const arm, span = 34, 102
	var pressed, down rune
	focused := rune(0)
	ui.Box(c).Size(122, 122).Radius(999).Padding(10).
		LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: tk.Gray(ui.RGB(230, 230, 226), 0.16), At: 0}, {Color: tk.Gray(ui.RGB(241, 241, 238), 0.19), At: 0.6}, {Color: tk.Gray(ui.RGB(245, 245, 243), 0.205), At: 1},
		}}).
		InsetShadow(0, 1.5, 3, 0, tk.Cast(0.18)).
		InsetShadow(0, 0, 0, 0.5, tk.Cast(0.11)).
		Shadow(0, 1, 0, 0, tk.Emboss(1)).
		Shadow(0, -0.5, 0, 0, tk.Cast(0.055)).
		Role(ui.RoleGroup).Label(label).
		Children(func() {
			grid := ui.Grid(c).Columns(3).Size(span, span)
			zones := map[rune][2]int{'U': {0, 1}, 'L': {1, 0}, 'R': {1, 2}, 'D': {2, 1}}
			grid.Children(func() {
				for _, d := range []rune{'U', 'L', 'R', 'D'} {
					pos := zones[d]
					z := ui.ButtonBase(c).Size(arm, arm).RowStart(pos[0] + 1).ColumnStart(pos[1] + 1).
						Label(map[rune]string{'U': "Up", 'D': "Down", 'L': "Left", 'R': "Right"}[d]).
						Cursor(ui.CursorPointer).FocusRing(false)
					if keyFeel(c, z, false) {
						down = d
					}
					if z.FocusVisible() {
						focused = d
					}
					if repeating(c, z) {
						pressed = d
					}
				}
			})
			for _, k := range []struct {
				key ui.Key
				d   rune
			}{{ui.KeyUp, 'U'}, {ui.KeyDown, 'D'}, {ui.KeyLeft, 'L'}, {ui.KeyRight, 'R'}} {
				if grid.Shortcut(0, k.key) {
					pressed = k.d
				}
			}
			// The rock: the middle stands 2 DIPs above the well, 1.5 while
			// pressed, and each end moves 1.25 DIPs about it, 51 DIPs out: a
			// squash or stretch of 2.45% up and down, a shear of 1.4 degrees
			// left and right.
			lift, shear, stretch := float32(2), float32(0), float32(1)
			shadeDir := float32(-1)
			switch down {
			case 'U':
				lift, stretch, shadeDir = 1.5, 0.9755, 0
			case 'D':
				lift, stretch, shadeDir = 1.5, 1.0245, 180
			case 'L':
				lift, shear, shadeDir = 1.5, -1.4, 270
			case 'R':
				lift, shear, shadeDir = 1.5, 1.4, 90
			}
			rock := ui.Animation{Duration: 80 * time.Millisecond, Ease: ui.CubicBezier(0.3, 0, 0.4, 1)}
			lift = grid.AnimateTo("lift", lift, rock)
			shear = grid.AnimateTo("shear", shear, rock)
			stretch = grid.AnimateTo("stretch", stretch, rock)
			grid.Draw(func(p *ui.Painter, r ui.Rect) {
				cx, cy := r.X+span/2, r.Y+span/2
				// The shadow the cap casts on the well, down and to the right
				// of the light, then its black side wall.
				for _, sh := range []struct{ dx, dy, a float32 }{{1.5, 4, 0.08}, {1, 3, 0.1}, {0.5, 2, 0.14}, {0, 0.5, 0.4}} {
					p.FillPath(crossPath(r.X+sh.dx, r.Y+sh.dy, span), shade(tk, sh.a))
				}
				p.FillPath(crossPath(r.X, r.Y, span), ui.RGB(10, 10, 10))
				p.Transform(ui.Translation(0, -lift), 0, 0, func() {
					p.Transform(ui.Skewing(0, shear), cx, cy, func() {
						p.Transform(ui.Scaling(1, stretch), cx, cy, func() {
							cap := crossPath(r.X, r.Y, span)
							p.FillPathGradient(cap, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
								{Color: tk.Gray(ui.RGB(58, 58, 56), 0.42), At: 0}, {Color: tk.Gray(ui.RGB(38, 38, 37), 0.36), At: 0.5}, {Color: tk.Gray(ui.RGB(28, 28, 27), 0.32), At: 1},
							}})
							// The pressed end in shade.
							if shadeDir >= 0 {
								p.FillPathGradient(cap, ui.LinearGradient{Angle: shadeDir, Stops: []ui.GradientStop{
									{Color: ui.Transparent, At: 0.35}, {Color: ui.RGBA(0, 0, 0, 0.3), At: 1},
								}})
							}
							// The chamfer round its edge: bright toward the light,
							// gone by the middle, a faint bounce at the foot.
							p.ClipPath(cap, func() {
								p.StrokePathGradient(crossPath(r.X, r.Y, span), 2.5, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
									{Color: ui.RGBA(255, 255, 255, 0.34), At: 0}, {Color: ui.RGBA(255, 255, 255, 0.05), At: 0.45},
									{Color: ui.RGBA(255, 255, 255, 0), At: 0.7}, {Color: ui.RGBA(255, 255, 255, 0.07), At: 1},
								}})
							})
							// The dish at the pivot.
							rad := float32(arm) * 0.27
							dish := (&ui.Path{}).Circle(cx, cy, rad)
							p.FillPath((&ui.Path{}).Circle(cx, cy+0.5, rad), ui.RGBA(255, 255, 255, 0.12))
							p.FillPathGradient(dish, ui.LinearGradient{Angle: 180, From: tk.Gray(ui.RGB(20, 20, 19), 0.25), To: tk.Gray(ui.RGB(43, 43, 41), 0.36)})
							p.ClipPath(dish, func() {
								p.StrokePath((&ui.Path{}).Circle(cx, cy+1, rad+0.8), 2.2, ui.RGBA(0, 0, 0, 0.5))
							})
							// An arrow engraved near the end of each arm.
							arrow := func(d rune, tx, ty, deg float32) {
								col := tk.Gray(ui.RGB(14, 14, 13), 0.17)
								if focused == d {
									col = tk.KeyGlow
								}
								x0, y0 := polar(tx, ty, 2.5, deg)
								x1, y1 := polar(tx, ty, 3.1, deg+126)
								x2, y2 := polar(tx, ty, 3.1, deg-126)
								p.FillPath((&ui.Path{}).MoveTo(x0, y0).LineTo(x1, y1).LineTo(x2, y2).Close(), col)
							}
							arrow('U', cx, r.Y+11.5, 0)
							arrow('D', cx, r.Y+span-11.5, 180)
							arrow('L', r.X+11.5, cy, 270)
							arrow('R', r.X+span-11.5, cy, 90)
						})
					})
				})
			})
		})
	return pressed
}

func boolf(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
