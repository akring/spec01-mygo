package hw

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/akring/spec01-mygo/sound"
	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Progress is Meter for how far a task has gone.
func Progress(c *ui.Context, label string, value float32) ui.Element {
	return Meter(c, label, value).Role(ui.RoleProgress)
}

// Select is a thumb wheel of options: the chosen one in the middle under
// printed marks, the others above and below, fading. Drag it up and down,
// click an option, or use the arrow keys, to choose into selected.
func Select(c *ui.Context, label string, options []string, selected *int) ui.Element {
	tk := theme.TokensOf(c)
	const row, height = 32, 160
	var w ui.Element
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		w = ui.Box(c).FillWidth().Height(height).Radius(14).Focusable().Role(ui.RoleListBox).Label(label).
			Cursor(ui.CursorResizeNS).FocusRingColor(tk.KeyFace).Clip().
			LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: tk.Gray(ui.RGB(226, 225, 221), 0.17), At: 0}, {Color: tk.Gray(ui.RGB(236, 235, 232), 0.235), At: 0.3},
				{Color: tk.Gray(ui.RGB(236, 235, 232), 0.235), At: 0.7}, {Color: tk.Gray(ui.RGB(226, 225, 221), 0.17), At: 1},
			}}).
			InsetShadow(0, 2, 4, 0, tk.Cast(0.11)).
			InsetShadow(0, 0, 0, 1, tk.Cast(0.043)).
			Shadow(0, 1, 0, 0, tk.Emboss(1))
		// Dragged up and down, by the wheel or by an option on it, the rows
		// follow the pointer, choosing the one between the marks as they
		// pass, and settle on it when let go. An option holds the press, so
		// the wheel asks where the pointer is and the options whether one
		// is held.
		holding := ui.Local(w, "held", func() bool { return false })
		type wheelDrag struct {
			active, moved bool
			y0            float32
			from          int
		}
		d := ui.Local(w, "drag", func() wheelDrag { return wheelDrag{} })
		_, py, _ := w.PointerPosition()
		drag := float32(0)
		dropped := false
		if *holding || held(w) {
			if !d.active {
				*d = wheelDrag{active: true, y0: py, from: *selected}
			}
			if abs(py-d.y0) > 3 {
				d.moved = true
			}
			if d.moved {
				pos := max(0, min(float32(len(options)-1), float32(d.from)+(d.y0-py)/row))
				*selected = int(pos + 0.5)
				drag = pos - float32(*selected)
			}
		} else if d.active {
			dropped = d.moved
			*d = wheelDrag{}
		}
		if w.Shortcut(0, ui.KeyDown) && *selected < len(options)-1 {
			*selected++
		}
		if w.Shortcut(0, ui.KeyUp) && *selected > 0 {
			*selected--
		}
		at := w.AnimateTo("at", float32(*selected), ui.Animation{Duration: 200e6, Ease: settle}) + drag
		w.Draw(func(p *ui.Painter, r ui.Rect) {
			// The marks either side of the chosen row.
			y := r.Y + r.H/2
			p.Fill(ui.Rect{X: r.X + 8, Y: y - 0.5, W: 2, H: 1}, tk.KeyFace, 0)
			p.Fill(ui.Rect{X: r.X + 14, Y: y - 0.5, W: 26, H: 1.5}, tk.KeyFace, 0)
			p.Fill(ui.Rect{X: r.X + r.W - 40, Y: y - 0.5, W: 26, H: 1.5}, tk.KeyFace, 0)
			p.Fill(ui.Rect{X: r.X + r.W - 10, Y: y - 0.5, W: 2, H: 1}, tk.KeyFace, 0)
			// Ridges along the sides.
			for i := 0; i < 12; i++ {
				yy := r.Y + 10 + float32(i)*12.5
				p.Fill(ui.Rect{X: r.X + 1, Y: yy, W: 2, H: 1}, tk.Cast(0.12), 0)
				p.Fill(ui.Rect{X: r.X + r.W - 3, Y: yy, W: 2, H: 1}, tk.Cast(0.12), 0)
			}
		})
		*holding = false
		w.Children(func() {
			for i, o := range options {
				off := float32(i) - at
				if off < -3 || off > 3 {
					continue
				}
				b := ui.ButtonBase(c).Absolute().Left(0).Right(0).Top(height/2 - row/2 + off*row).Height(row).Center().
					FocusRing(false).Role(ui.RoleOption).AccessSelected(i == *selected)
				d := min(1, abs(off)/2.5)
				b.Children(func() { ui.Text(c, o).FontSize(13).SingleLine() })
				if i == *selected {
					b.TextColor(tk.KeyInk).FontWeight(600)
				} else {
					b.TextColor(tk.Gray(ui.RGB(138, 137, 132), 0.68)).FontWeight(500).Opacity(1 - 0.75*d)
				}
				*holding = *holding || held(b)
				// The release that ends a drag is no choice.
				if b.Clicked() && !dropped {
					*selected = i
				}
			}
		})
		if watch(w, *selected) {
			tick()
		}
	})
	return w
}

// DateSetter sets a date as a watch does: a black screen shows the year,
// month and day, the field being set lit, and the month as a grid of dots;
// a jog wheel beside it turns the field by dragging around it or with the
// arrow keys, and its center key moves to the next field. It returns
// whether the date changed.
func DateSetter(c *ui.Context, label string, date *time.Time) bool {
	tk := theme.TokensOf(c)
	old := *date
	var root ui.Element
	root = ui.Row(c).FillWidth().Gap(18).AlignItems(ui.Center).Role(ui.RoleGroup).Label(label)
	field := ui.Local(root, "field", func() int { return 0 })
	step := func(d int) {
		y, m, day := date.Date()
		switch *field {
		case 0:
			y += d
		case 1:
			m = time.Month((int(m)-1+d+12)%12 + 1)
		default:
			n := daysIn(y, m)
			day = (day-1+d+n)%n + 1
		}
		day = min(day, daysIn(y, m))
		*date = time.Date(y, m, day, 0, 0, 0, 0, date.Location())
		tick()
	}
	root.Children(func() {
		lcd := ui.Column(c).Grow(1).Padding(12, 14).Gap(8).Radius(10).Border(2, tk.Gray(ui.RGB(26, 25, 24), 0.11)).
			RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0}, Stops: []ui.GradientStop{
				{Color: tk.Gray(ui.RGB(18, 18, 17), 0.14), At: 0.5}, {Color: tk.Gray(ui.RGB(28, 28, 27), 0.165), At: 0.8}, {Color: tk.Gray(ui.RGB(38, 38, 36), 0.195), At: 1},
			}}).
			InsetShadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.04)).
			InsetShadow(0, 0, 12, 2, ui.RGBA(255, 255, 255, 0.05)).
			InsetShadow(0, -1, 0, 0, ui.RGBA(0, 0, 0, 0.54)).
			Shadow(0, 1, 0, 0, tk.Emboss(1)).
			Shadow(0, 2, 6, -2, ui.RGBA(0, 0, 0, 0.224)).
			TextColor(ui.RGB(242, 242, 238)).TextShadow(0, 0, 6, ui.RGBA(255, 255, 255, 0.3))
		lcd.Children(func() {
			tag := func(s string) {
				ui.Text(c, strings.ToUpper(s)).FontSize(9).LetterSpacing(1.2).TextColor(ui.RGBA(242, 242, 238, 0.55))
			}
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
				tag("Set date")
				tag(date.Weekday().String()[:3])
			})
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				texts := []string{fmt.Sprintf("%04d", date.Year()), fmt.Sprintf("%02d", int(date.Month())), fmt.Sprintf("%02d", date.Day())}
				names := []string{"Year", "Month", "Day"}
				for i, s := range texts {
					if i > 0 {
						ui.Text(c, "·").FontSize(23.9).FontWeight(300).TextColor(ui.RGBA(242, 242, 238, 0.4))
					}
					f := ui.ButtonBase(c).Padding(2, 3).Radius(2).Role(ui.RoleSlider).Label(names[i]).
						FocusRing(false).Cursor(ui.CursorPointer)
					if f.Clicked() {
						*field = i
					}
					if i == *field {
						f.Background(tk.KeyGlow).Shadow(0, 0, 8, 0, tk.KeyGlow.Alpha(0.45)).TextColor(ui.Oklch(0.18, 0, 0))
					}
					f.Children(func() {
						ui.Text(c, s).FontSize(23.9).FontWeight(300).FontFeatures("tnum").SingleLine()
					})
				}
			})
			// The month: a dot for each day, the date lit.
			y, m, d := date.Date()
			first := int(time.Date(y, m, 1, 0, 0, 0, 0, time.UTC).Weekday())
			n := daysIn(y, m)
			ui.Box(c).Size(7*6+6*3, 6*6+5*3).Draw(func(p *ui.Painter, r ui.Rect) {
				for i := 0; i < n; i++ {
					cell := first + i
					x := r.X + float32(cell%7)*9
					yy := r.Y + float32(cell/7)*9
					rc := ui.Rect{X: x, Y: yy, W: 6, H: 6}
					if i+1 == d {
						p.Shadow(rc, 1, 0, 0, 6, 0, tk.KeyGlow.Alpha(0.7))
						p.Fill(rc, tk.KeyGlow, 1)
					} else {
						p.Fill(rc, ui.RGBA(242, 242, 238, 0.18), 1)
					}
				}
			})
		})

		// The jog wheel.
		jog := ui.Box(c).Size(112, 112).Radius(999).Center().Focusable().Role(ui.RoleSlider).
			Label(label).FocusRingColor(tk.KeyFace).Cursor(ui.CursorGrab).
			RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.3}, Stops: []ui.GradientStop{
				{Color: tk.Gray(ui.RGB(255, 255, 255), 0.46), At: 0}, {Color: tk.Gray(ui.RGB(239, 239, 236), 0.40), At: 0.65}, {Color: tk.Gray(ui.RGB(226, 226, 222), 0.35), At: 1},
			}}).
			InsetShadow(0, 1, 0, 0, tk.Rim(1)).
			InsetShadow(0, -2, 4, 0, tk.Cast(0.07)).
			Shadow(0, 0, 0, 1, tk.Cast(0.055)).
			Shadow(0, 3, 0, 0, tk.LightEdge).
			Shadow(0, 4, 2, 0, tk.Cast(0.07)).
			Shadow(0, 16, 22, -8, tk.Cast(0.27))
		turn := ui.Local(jog, "turn", func() float32 { return 0 })
		rest := ui.Local(jog, "rest", func() float32 { return 0 })
		if dx, dy, ok := jog.Dragged(); ok {
			// Around the wheel: up on the right or down on the left turns it on.
			x, y, _ := jog.PointerPosition()
			delta := (dx*(56-y) + dy*(x-56)) / 56 * 1.2
			*turn += delta
			*rest += delta
			for *rest >= 15 {
				step(1)
				*rest -= 15
			}
			for *rest <= -15 {
				step(-1)
				*rest += 15
			}
		}
		if jog.Shortcut(0, ui.KeyUp) || jog.Shortcut(0, ui.KeyRight) {
			step(1)
			*turn += 15
		}
		if jog.Shortcut(0, ui.KeyDown) || jog.Shortcut(0, ui.KeyLeft) {
			step(-1)
			*turn -= 15
		}
		spin := *turn
		jog.Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			for a := float32(0); a < 360; a += 6 {
				ray(p, cx, cy, 36, 49, a+spin, 1.2, tk.Cast(0.1))
			}
		})
		jog.Children(func() {
			b := ui.ButtonBase(c).Size(48, 48).Radius(999).Center().Label("Next field").
				Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace).TextColor(ui.RGB(241, 241, 238)).
				RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0.3}, Stops: []ui.GradientStop{
					{Color: ui.RGB(74, 74, 69), At: 0}, {Color: ui.RGB(42, 42, 40), At: 0.7},
				}}).
				InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.2)).
				InsetShadow(0, -2, 3, 0, ui.RGBA(0, 0, 0, 0.36))
			if keyFeel(c, b, true) {
				b.Translate(0, 1.5).Shadow(0, 0.5, 0, 0, ui.RGB(18, 18, 17))
			} else {
				b.Shadow(0, 2, 0, 0, ui.RGB(18, 18, 17)).Shadow(0, 4, 6, 0, ui.RGBA(0, 0, 0, 0.314))
			}
			b.Children(func() { printed(ui.Text(c, "SET"), 10) })
			if b.Clicked() {
				*field = (*field + 1) % 3
			}
		})
	})
	return !date.Equal(old)
}

func daysIn(y int, m time.Month) int {
	return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// ListColumn is a column of an ItemList.
type ListColumn struct {
	Label string
	// Width is the column's width; 0 makes it take the room left.
	Width float32
	// End aligns the column to its end, as for numbers.
	End bool
}

// ItemList is rows in columns on a gray LCD, with one chosen row marked by
// dashes at its ends and printed bold. cell returns the text of a row's
// column. progress, when 0 to 1, shades the chosen row that far, as a
// track playing; a negative progress shows none.
func ItemList(c *ui.Context, label string, columns []ListColumn, rows int, cell func(row, col int) string, selected *int, progress float32) ui.Element {
	tk := theme.TokensOf(c)
	line := func(e ui.Element, children func(col int)) {
		e.FillWidth().Padding(0, 24).Gap(12).AlignItems(ui.Center).Children(func() {
			for i, col := range columns {
				s := ui.Row(c)
				if col.Width > 0 {
					s.Width(col.Width)
				} else {
					s.Grow(1).Basis(0)
				}
				if col.End {
					s.Justify(ui.End)
				}
				s.Children(func() { children(i) })
			}
		})
	}
	return ui.Column(c).FillWidth().Padding(6, 10, 8, 10).Radius(10).
		LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: tk.LCDTop, At: 0}, {Color: tk.LCDMid, At: 0.35}, {Color: tk.LCDFoot, At: 1},
		}}).
		InsetShadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.22)).
		InsetShadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.15)).
		Shadow(0, 0, 0, 4, tk.Gray(ui.RGB(242, 242, 240), 0.36)).
		Shadow(0, 0, 0, 4.5, tk.Cast(0.055)).
		TextColor(tk.LCDPrint).
		Children(func() {
			line(ui.Row(c).Height(24).BorderWidth(0, 0, 1, 0).BorderColor(tk.LCDPrint.Alpha(0.22)).BorderStyle(ui.BorderDashed), func(i int) {
				ui.Text(c, strings.ToUpper(columns[i].Label)).FontSize(7.5).FontWeight(500).LetterSpacing(1).
					TextColor(tk.LCDPrint.Alpha(0.6)).SingleLine()
			})
			ui.Column(c).FillWidth().Role(ui.RoleListBox).Label(label).Children(func() {
				for r := 0; r < rows; r++ {
					chosen := r == *selected
					b := ui.ButtonBase(c).Height(32).Radius(3).Role(ui.RoleOption).AccessSelected(chosen).
						FocusRingOffset(-2).FocusRingColor(tk.KeyFace).Cursor(ui.CursorPointer)
					if chosen {
						b.TextColor(tk.LCDInk).FontWeight(600).Children(func() {
							ui.Box(c).Absolute().Left(4).Top(15.25).Size(12, 1.5).Background(tk.LCDInk)
							ui.Box(c).Absolute().Right(4).Top(15.25).Size(12, 1.5).Background(tk.LCDInk)
							if progress >= 0 {
								ui.Box(c).Absolute().Left(20).Top(3).Bottom(3).Radius(1.5).
									WidthPercent(max(0, min(1, progress)) * 90).Background(tk.LCDPrint.Alpha(0.07))
							}
						})
					} else {
						b.TextColor(tk.LCDPrint.Alpha(0.55))
					}
					line(b, func(i int) {
						ui.Text(c, cell(r, i)).FontSize(11.5).SingleLine().Ellipsis("").
							TextShadow(0.25, 1, 0, tk.LCDPrint.Alpha(0.14))
					})
					if b.Clicked() {
						if *selected != r {
							blip()
						}
						*selected = r
					}
				}
			})
		})
}

var (
	codeTokens  = regexp.MustCompile(`(//.*$)|("(?:\\.|[^"])*"|'(?:\\.|[^'])*'|` + "`[^`]*`" + `)|\b(import|from|export|const|let|var|func|function|return|if|else|for|range|while|await|async|new|type|interface|struct|package|extends|class|default|true|false|nil|null)\b|\b(\d+(?:\.\d+)?)\b`)
	codeComment = ui.RGBA(242, 242, 238, 0.4)
	codeString  = ui.Oklch(0.8, 0.13, 70)
	codeKeyword = ui.Oklch(0.78, 0.11, 235)
	codeNumber  = ui.Oklch(0.8, 0.12, 150)
)

// CodeBlock shows code on a black screen, with line numbers, its language
// printed above, and a copy tab at its side that copies it.
func CodeBlock(c *ui.Context, label, code string) ui.Element {
	tk := theme.TokensOf(c)
	copied := false
	var e ui.Element
	e = ui.Column(c).FillWidth().Gap(8).Padding(0, 8, 0, 0).Children(func() {
		if label != "" {
			printed(ui.Text(c, strings.ToUpper(label)), 10).TextColor(tk.Dim)
		}
		ui.Box(c).FillWidth().Children(func() {
			ui.Column(c).FillWidth().Padding(14, 16, 16, 16).
				RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0}, Stops: []ui.GradientStop{
					{Color: ui.RGB(22, 22, 21), At: 0}, {Color: ui.RGB(5, 5, 5), At: 0.7},
				}}).
				TextColor(ui.RGB(242, 242, 238)).TextShadow(0, 0, 6, ui.RGBA(255, 255, 255, 0.35)).
				LineHeight(1.65).Selectable().
				Children(func() {
					for i, l := range strings.Split(strings.TrimRight(code, "\n"), "\n") {
						spans := []ui.Span{{Text: fmt.Sprintf("%-4d", i+1), Color: ui.RGBA(242, 242, 238, 0.35)}}
						spans = append(spans, highlight(l)...)
						ui.RichText(c, spans...).FontSize(12)
					}
				})
			b := ui.ButtonBase(c).Absolute().Top(30).Right(-9).Size(9, 44).Radius(0, 4, 4, 0).Label("Copy code").
				Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace).
				LinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
					{Color: ui.RGB(18, 18, 17), At: 0}, {Color: ui.RGB(58, 58, 56), At: 0.55}, {Color: ui.RGB(35, 35, 34), At: 1},
				}}).
				InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.12)).
				Shadow(1, 0, 0, 0, ui.RGB(12, 12, 11)).
				Shadow(2, 2, 3, 0, shade(tk, 0.35))
			if keyFeel(c, b, false) {
				b.Translate(-2, 0)
			}
			if b.Clicked() {
				c.Services().WriteClipboard(code)
				copied = true
				sound.Play(sound.Success)
			}
		})
	})
	if copied {
		e.SetChanged()
	}
	return e
}

func highlight(line string) []ui.Span {
	var out []ui.Span
	last := 0
	for _, m := range codeTokens.FindAllStringSubmatchIndex(line, -1) {
		if m[0] > last {
			out = append(out, ui.Span{Text: line[last:m[0]]})
		}
		col := codeNumber
		switch {
		case m[2] >= 0:
			col = codeComment
		case m[4] >= 0:
			col = codeString
		case m[6] >= 0:
			col = codeKeyword
		}
		out = append(out, ui.Span{Text: line[m[0]:m[1]], Color: col})
		last = m[1]
	}
	if last < len(line) {
		out = append(out, ui.Span{Text: line[last:]})
	}
	if len(out) == 0 {
		out = append(out, ui.Span{Text: " "})
	}
	return out
}

// ScrollArea is a scrolling panel with its own slim scrollbar in the key
// color, height tall, which body fills.
func ScrollArea(c *ui.Context, height float32, body func()) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Scroll(c).FillWidth().Height(height).Radius(4).Background(tk.Gray(ui.RGB(247, 246, 243), 0.22)).
		InsetShadow(0, 0, 0, 1, tk.Gray(ui.RGB(201, 201, 197), 0.36)).Scrollbars(true).
		ScrollbarStyle(ui.ScrollbarStyle{TrackWidth: 10, ThumbWidth: 4, MinLength: 24}).
		Children(body)
}

// ScrollRow is a line of a ScrollArea, ruled under.
func ScrollRow(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FillWidth().Padding(8, 12).BorderWidth(0, 0, 1, 0).BorderColor(theme.TokensOf(c).Gray(ui.RGB(207, 207, 203), 0.33))
}

// Resizable splits two panels by a handle dragged across, or stepped with
// the arrow keys, under a printed ruler. split is the first panel's share,
// from 0.2 to 0.8.
func Resizable(c *ui.Context, split *float32, first, second func()) ui.Element {
	tk := theme.TokensOf(c)
	*split = max(0.2, min(0.8, *split))
	panel := func(share float32, body func()) {
		well(ui.Column(c).Grow(share).Basis(0).Height(82).Radius(10).Center(), tk).
			TextColor(tk.Gray(ui.RGB(95, 94, 89), 0.78)).Children(body)
	}
	var row ui.Element
	ui.Column(c).FillWidth().Padding(14, 0, 0, 0).Children(func() {
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(8).Draw(func(p *ui.Painter, r ui.Rect) {
			for i := 0; i <= 26; i++ {
				x := r.X + r.W*float32(i)/26
				x = max(r.X+0.5, min(r.X+r.W-0.5, x))
				h, col := float32(4), tk.Gray(ui.RGB(169, 167, 161), 0.46)
				if i%5 == 0 {
					h, col = 8, tk.Gray(ui.RGB(29, 29, 28), 0.78)
				}
				p.Line(x, r.Y+r.H-h, x, r.Y+r.H, 1, col)
			}
		})
		row = ui.Row(c).FillWidth().Children(func() {
			panel(*split, first)
			h := ui.Box(c).Size(12, 82).Margin(0, 1).Focusable().Role(ui.RoleSeparator).Label("Resize").
				Cursor(ui.CursorResizeEW).FocusRingColor(tk.KeyFace)
			if dx, _, ok := h.Dragged(); ok {
				w := float32(360)
				if b := row.Bounds(); b.W > 0 {
					w = b.W
				}
				*split = max(0.2, min(0.8, *split+dx/w))
			}
			if watch(h, int(*split*20)) {
				tick()
			}
			if h.Shortcut(0, ui.KeyLeft) {
				*split = max(0.2, *split-0.05)
			}
			if h.Shortcut(0, ui.KeyRight) {
				*split = min(0.8, *split+0.05)
			}
			h.Children(func() {
				ui.Box(c).Absolute().Left(5).Top(6).Bottom(6).Width(2).Radius(2).Background(tk.Gray(ui.RGB(28, 28, 27), 0.13)).
					InsetShadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.54))
				ui.Box(c).Absolute().Left(3).Top(24).Size(6, 34).Radius(1.5).
					LinearGradient(ui.LinearGradient{Angle: 0, From: tk.Gray(ui.RGB(255, 255, 255), 0.46), To: tk.Gray(ui.RGB(240, 240, 238), 0.52)}).
					Shadow(0, 0, 0, 0.5, tk.Cast(0.16)).
					Shadow(0, 1, 1.5, 0, tk.Cast(0.145)).
					Shadow(0, 3, 6, -2, tk.Cast(0.16)).
					Draw(func(p *ui.Painter, r ui.Rect) {
						for y := r.Y + 4; y < r.Y+r.H-4; y += 5 {
							p.Fill(ui.Rect{X: r.X + 1, Y: y, W: r.W - 2, H: 1}, tk.Cast(0.14), 0)
						}
					})
			})
			panel(1-*split, second)
		})
	})
	return row
}

// PanelLabel prints a short name in a Resizable's panel.
func PanelLabel(c *ui.Context, s string) ui.Element {
	return printed(ui.Text(c, strings.ToUpper(s)), 8.5)
}
