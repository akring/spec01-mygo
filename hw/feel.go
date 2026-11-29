package hw

import (
	"time"

	"github.com/akring/spec01-mygo/sound"
	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Feedback: the kit's sounds, played where its haptics fire. See package
// sound for the voices.

// minStroke is the shortest a key takes to go down and come back up. A
// finger's tap can begin and end within a frame or two, or reach the key
// all at once as it lifts, which would show only the start of the travel
// and run the two halves of its sound together; a tap shorter than this
// holds the key down until it has, and sounds its up-stroke then.
const minStroke = 130 * time.Millisecond

// strokeState follows one key's press across frames.
type strokeState struct {
	pressed bool      // pressed last frame
	touch   bool      // the press was a finger's
	at      time.Time // when the key went down
	upAt    time.Time // when a short tap's key comes back up; zero when none is pending
	clicked bool      // the pending tap clicked, to sound as it comes up
}

// stroke follows e's press as a key's travel. down is whether the key
// shows down: while pressed, and for a finger's short tap until minStroke
// has passed. began is whether it went down in this frame, as a press
// starts or a tap that never showed its press clicks. up is whether a
// click's up-stroke sounds in this frame: as it clicks, or for a short tap
// as the key comes back up.
func stroke(c *ui.Context, e ui.Element) (down, began, up bool) {
	st := ui.Local(e, "feel.stroke", func() strokeState { return strokeState{} })
	now := c.Now()
	pressed := e.Pressed()
	clicked := e.Clicked()
	if pressed && !st.pressed {
		began = true
		st.at, st.upAt, st.clicked = now, time.Time{}, false
		ptr, _, ok := e.PressedPointer()
		st.touch = ok && ptr == ui.PointerTouch
	}
	// A tap whose press no frame saw: only a finger's is so short.
	if clicked && !pressed && !st.pressed {
		began = true
		st.at, st.touch, st.clicked = now, true, false
	}
	if (st.pressed || began) && !pressed && st.touch && now.Sub(st.at) < minStroke {
		st.upAt = st.at.Add(minStroke)
	}
	st.pressed = pressed
	pending := !st.upAt.IsZero()
	if clicked {
		if pending {
			st.clicked = true
		} else {
			up = true
		}
	}
	if pending {
		if now.Before(st.upAt) {
			c.After(st.upAt.Sub(now))
		} else {
			up = up || st.clicked
			st.upAt, st.clicked, pending = time.Time{}, false, false
		}
	}
	return pressed || pending, began, up
}

// keyDown is whether key e shows down, as stroke has it, for a key that
// sounds by other means.
func keyDown(c *ui.Context, e ui.Element) bool {
	down, _, _ := stroke(c, e)
	return down
}

// keyFeel sounds a key: its down-stroke as the press starts and the lighter
// up-stroke as it clicks, or as a tap's key comes back up. It returns
// whether the key shows down.
func keyFeel(c *ui.Context, e ui.Element, primary bool) bool {
	down, began, up := stroke(c, e)
	if began {
		if primary {
			sound.Play(sound.DownPrimary)
		} else {
			sound.Play(sound.Down)
		}
	}
	if up {
		sound.Feel(sound.Up)
	}
	return down
}

// latchFeel sounds a latching key: going down it catches; coming up, the
// press is a light push and its spring lets go as it releases. checked is
// the key's state after this frame's click. It returns whether the key
// shows pressed.
func latchFeel(c *ui.Context, e ui.Element, checked bool) bool {
	down, began, up := stroke(c, e)
	if began {
		// Pressing a key that is down, or one this tap just latched.
		if checked != e.Changed() {
			sound.Play(sound.Up)
		} else {
			sound.Play(sound.LatchDown)
		}
	}
	if up && !checked {
		sound.Feel(sound.LatchUp)
	}
	return down
}

// tick sounds a detent, a row or a position passed.
func tick() { sound.Feel(sound.Tick) }

// blip sounds a choice on a screen.
func blip() { sound.Feel(sound.Blip) }

// openFeel sounds a popup flipping open, once as it opens, unless the press
// that opened it just clicked.
func openFeel(e ui.Element, open bool) {
	was := ui.Local(e, "feel.open", func() bool { return false })
	if open && !*was && !sound.PlayedWithin(150*time.Millisecond) {
		sound.Play(sound.Open)
	}
	*was = open
}

// opened remembers which popups, by their open flags, were open last frame.
var opened = map[*bool]bool{}

// openFlagFeel is openFeel for a popup whose open flag is the caller's.
func openFlagFeel(open *bool) {
	if *open && !opened[open] && !sound.PlayedWithin(150*time.Millisecond) {
		sound.Play(sound.Open)
	}
	if *open {
		opened[open] = true
	} else {
		delete(opened, open)
	}
}

// typingFeel makes a text input sound like a keyboard as it is typed in: a
// switch's click as each key goes down, deeper for the space bar and
// heavier for Enter and Backspace, a tick for a held key's repeats, and a
// lighter return as each comes up.
// The keys that sounded going down, to sound coming up; the key last
// pressed, whose text sounds it; and whether a held key's repeat just
// ticked, so its text adds no click. One field has the focus at a time, and
// its input comes on the main thread.
var (
	typedDown = map[ui.Key]bool{}
	typedLast ui.Key
	repeated  bool
)

func typingFeel(e ui.Element) ui.Element {
	down := typedDown
	return e.ObserveInput(func(ev ui.InputEvent) {
		if ev.Mods&(ui.Cmd|ui.Ctrl|ui.Alt) != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputKeyDown:
			big := ev.Key == ui.KeyEnter || ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete || ev.Key == ui.KeyTab
			switch {
			case ev.Repeat && (big || ev.Key == ui.KeySpace || down[ev.Key]):
				sound.Play(sound.Tick)
				repeated = true
			case ev.Key == ui.KeySpace:
				sound.Play(sound.TypeSpace)
				down[ev.Key] = true
			case big:
				sound.Play(sound.TypeBig)
				down[ev.Key] = true
			default:
				// A character key sounds with its text, which comes next.
				typedLast = ev.Key
			}
		case ui.InputText:
			if repeated {
				repeated = false
				return
			}
			if ev.Text != " " && ev.Text != "\n" && ev.Text != "\t" {
				sound.Play(sound.Type)
				down[typedLast] = true
			}
		case ui.InputKeyUp:
			if down[ev.Key] {
				delete(down, ev.Key)
				sound.Play(sound.TypeUp)
			}
		}
	})
}

// drag follows a press across an element: where it started, whether it has
// moved past the few DIPs that make it a drag rather than a click, and
// whether it just ended.
type drag struct {
	active, moved bool
	x0, y0        float32
	x, y          float32
	ended         bool
}

// held reports whether the pointer is pressing e, wherever it has moved
// since: Pressed goes false as the pointer leaves e, as CSS's :active,
// while Dragged goes on reporting the press.
func held(e ui.Element) bool {
	_, _, ok := e.Dragged()
	return ok || e.Pressed()
}

// track updates d from e's press this frame, with the pointer where e last
// saw it.
func (d *drag) track(e ui.Element) {
	x, y, _ := e.PointerPosition()
	d.ended = false
	on := held(e)
	switch {
	case on && !d.active:
		*d = drag{active: true, x0: x, y0: y, x: x, y: y}
	case on:
		d.x, d.y = x, y
		if abs(x-d.x0) > 3 || abs(y-d.y0) > 3 {
			d.moved = true
		}
	case d.active:
		d.active, d.ended = false, true
		d.x, d.y = x, y
	}
}

// dragging reports whether the press has become a drag that goes on.
func (d *drag) dragging() bool { return d.active && d.moved }

// dropped reports whether a drag ended in this frame.
func (d *drag) dropped() bool { return d.ended && d.moved }

// watch reports whether v changed since e's last frame: a value moved by a
// click, a drag or a key, to sound.
func watch(e ui.Element, v int) bool {
	prev := ui.Local(e, "feel.value", func() int { return v })
	changed := *prev != v
	*prev = v
	return changed
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

type repeatState struct {
	start, last time.Time
	count       int
}

// repeating reports whether key e steps in this frame, as the kit's
// hold-to-repeat keys do: once as the press starts, then, held past 380 ms,
// every 80 ms, each repeat ticking. The click that ends the press adds no
// step of its own.
func repeating(c *ui.Context, e ui.Element) bool {
	st := ui.Local(e, "repeat", func() repeatState { return repeatState{} })
	now := c.Now()
	if !e.Pressed() {
		// A tap too short for any frame to see its press steps once.
		step := st.count == 0 && e.Clicked()
		*st = repeatState{}
		return step
	}
	if st.count == 0 {
		st.start, st.last, st.count = now, now, 1
		c.After(380 * time.Millisecond)
		return true
	}
	if now.Sub(st.start) >= 380*time.Millisecond && now.Sub(st.last) >= 80*time.Millisecond {
		st.last = now
		st.count++
		tick()
		c.After(80 * time.Millisecond)
		return true
	}
	wait := 80*time.Millisecond - now.Sub(st.last)
	if now.Sub(st.start) < 380*time.Millisecond {
		wait = 380*time.Millisecond - now.Sub(st.start)
	}
	c.After(wait)
	return false
}

// caretColor is the color of the kit's block caret: the key color, or
// white where a black key would vanish on the black glass.
func caretColor(tk *theme.Tokens) ui.Color {
	if tk.Key.L < 0.3 && tk.Key.C < 0.05 {
		return tk.GlassText
	}
	return tk.KeyFace
}

type caretState struct {
	at    int
	moved time.Time
}

// blockCaret gives a single-line text input on glass the kit's block caret
// in place of its thin one: as wide as the character under it, 1.25 times
// the text tall, in the caret color, that character showing through in the
// glass's color, blinking every 1.06 s and starting each blink afresh as
// the caret moves. The text starts inset DIPs into the input; where it runs
// past the input's end, the input keeps a thin caret, as its text scrolls.
func blockCaret(c *ui.Context, in ui.Element, text string, size, inset float32, glass ui.Color) ui.Element {
	tk := theme.TokensOf(c)
	col := caretColor(tk)
	in.CaretColor(col)
	start, end := in.TextSelection()
	if !in.Focused() || start != end {
		return in
	}
	runes := []rune(text)
	st := ui.Local(in, "caret", func() caretState { return caretState{at: -1} })
	now := c.Now()
	if st.at != start {
		st.at, st.moved = start, now
	}
	const period = 1060 * time.Millisecond
	phase := now.Sub(st.moved) % period
	lit := phase < period/2
	if lit {
		c.After(period/2 - phase)
	} else {
		c.After(period - phase)
	}
	in.CaretWidth(0)
	in.DrawOver(func(p *ui.Painter, r ui.Rect) {
		adv, _ := p.MeasureText(0, ui.Span{Text: "0000000000", Size: size})
		adv /= 10
		x := r.X + inset + float32(start)*adv
		if x+adv > r.X+r.W-inset/2 {
			return // past the end: the text has scrolled
		}
		if !lit {
			return
		}
		h := size * 1.25
		block := ui.Rect{X: x, Y: r.Y + (r.H-h)/2, W: adv, H: h}
		p.Fill(block, col, 0)
		if start < len(runes) {
			ch := ui.Span{Text: string(runes[start]), Size: size, Color: glass}
			_, th := p.MeasureText(0, ch)
			p.RichText(x, r.Y+(r.H-th)/2, 0, ch)
		}
	})
	if x := inset + float32(len(runes))*size*0.6; x+size > in.Bounds().W && in.Bounds().W > 0 {
		in.CaretWidth(2) // scrolled: a thicker native caret
	}
	return in
}
