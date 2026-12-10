package hw

import (
	"time"

	"github.com/akring/spec01-mygo/sound"
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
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

// stroke follows e's press as a key's travel, returning a signal that is
// true while the key shows down (while pressed, and for a finger's short
// tap until minStroke has passed). onDown runs when the press begins; onUp
// runs when a click's up-stroke sounds (on release inside e, or for a short
// finger tap as the key comes back up).
func stroke(e ui.Element, onDown, onUp func()) *ui.Signal[bool] {
	c := ui.Current()
	down := ui.NewSignal(false)
	var (
		pressed        bool
		touch          bool
		at             time.Time
		cancelTimer    func()
		pendingUp      bool
		clickedPending bool
	)
	ui.OnCleanup(func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
	})
	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			if cancelTimer != nil {
				cancelTimer()
				cancelTimer = nil
			}
			pressed = true
			touch = ev.Pointer == ui.PointerTouch
			at = c.Now()
			pendingUp = false
			clickedPending = false
			down.Set(true)
			if onDown != nil {
				onDown()
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPressed := pressed
			pressed = false
			b := e.Bounds()
			inside := ev.X >= 0 && ev.Y >= 0 && ev.X <= b.W && ev.Y <= b.H
			elapsed := c.Now().Sub(at)
			if wasPressed && touch && elapsed < minStroke {
				pendingUp = true
				clickedPending = inside
				if cancelTimer != nil {
					cancelTimer()
				}
				cancelTimer = c.After(minStroke-elapsed, func() {
					cancelTimer = nil
					pendingUp = false
					down.Set(false)
					if clickedPending {
						clickedPending = false
						if onUp != nil {
							onUp()
						}
					}
				})
				return
			}
			down.Set(false)
			if wasPressed && inside && onUp != nil {
				onUp()
			}
		case ui.PointerCancel:
			pressed = false
			if !pendingUp {
				down.Set(false)
			}
		}
	})
	return down
}

// keyDown returns a signal reporting whether key e shows down, as stroke has
// it, for a key that sounds by other means.
func keyDown(e ui.Element) *ui.Signal[bool] {
	return stroke(e, nil, nil)
}

// keyFeel sounds a key: its down-stroke as the press starts and the lighter
// up-stroke as it clicks, or as a tap's key comes back up. It returns a
// signal reporting whether the key shows down.
func keyFeel(e ui.Element, primary bool) *ui.Signal[bool] {
	return stroke(e, func() {
		if primary {
			sound.Play(sound.DownPrimary)
		} else {
			sound.Play(sound.Down)
		}
	}, func() {
		sound.Feel(sound.Up)
	})
}

// latchFeel sounds a latching key: going down it catches; coming up, the
// press is a light push and its spring lets go as it releases. It returns a
// signal reporting whether the key shows pressed.
func latchFeel(e ui.Element, checked *ui.Signal[bool]) *ui.Signal[bool] {
	var wasChecked bool
	return stroke(e, func() {
		wasChecked = checked.Peek()
		if wasChecked {
			sound.Play(sound.Up)
		} else {
			sound.Play(sound.LatchDown)
		}
	}, func() {
		if wasChecked {
			sound.Feel(sound.LatchUp)
		}
	})
}

// tick sounds a detent, a row or a position passed.
func tick() { sound.Feel(sound.Tick) }

// blip sounds a choice on a screen.
func blip() { sound.Feel(sound.Blip) }

// openFeel sounds a popup flipping open, once as open turns true, unless
// the press that opened it just clicked.
func openFeel(open *ui.Signal[bool]) {
	openFeelFunc(open.Get)
}

func openFeelFunc(open func() bool) {
	first := true
	ui.Watch(open, func(now, prev bool) {
		if first {
			first = false
			return
		}
		if now && !prev && !sound.PlayedWithin(150*time.Millisecond) {
			sound.Play(sound.Open)
		}
	})
}

// typingFeel makes a text input sound like a keyboard as it is typed in: a
// switch's click as each key goes down, deeper for the space bar and
// heavier for Enter and Backspace, a tick for a held key's repeats, and a
// lighter return as each comes up.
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

// watchInt calls play whenever the integer value returned by fn changes
// after its initial evaluation.
func watchInt(fn func() int, play func()) {
	first := true
	ui.Watch(fn, func(now, prev int) {
		if first {
			first = false
			return
		}
		if now != prev {
			play()
		}
	})
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// repeating wires key e to call step once as the press starts, then, held
// past 380 ms, every 80 ms, each repeat ticking. The click that ends the
// press adds no step of its own; keyboard activation still steps once.
func repeating(e ui.Element, step func()) {
	c := ui.Current()
	var (
		cancel         func()
		pointerStepped bool
		held           bool
	)
	stop := func() {
		held = false
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stop)
	var schedule func(d time.Duration)
	schedule = func(d time.Duration) {
		cancel = c.After(d, func() {
			if !held {
				return
			}
			tick()
			step()
			if held {
				schedule(80 * time.Millisecond)
			}
		})
	}
	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			stop()
			held = true
			pointerStepped = true
			step()
			schedule(380 * time.Millisecond)
		case ui.PointerRelease, ui.PointerCancel:
			stop()
		}
	})
	e.OnClick(func() {
		if pointerStepped {
			pointerStepped = false
			return
		}
		step()
	})
}

// caretColor is the color of the kit's block caret: the key color, or
// white where a black key would vanish on the black glass.
func caretColor(tk *theme.Tokens) s.Color {
	if tk.Key.L < 0.3 && tk.Key.C < 0.05 {
		return tk.GlassText
	}
	return tk.KeyFace
}

// blockCaret gives a single-line text input on glass the kit's block caret
// in place of its thin one: as wide as the character under it, 1.25 times
// the text tall, in the caret color, that character showing through in the
// glass's color, blinking every 1.06 s and starting each blink afresh as
// the caret moves. The text starts inset DIPs into the input; where it runs
// past the input's end, the input keeps a thin caret, as its text scrolls.
func blockCaret(in *ui.TextInputElement, text *ui.Signal[string], size, inset float32, glassFn func(*theme.Tokens) s.Color) *ui.TextInputElement {
	c := ui.Current()
	lastAt := -1
	var moved time.Time
	in.Style(s.Dynamic(func() s.Attr {
		tk := theme.TokensOf()
		col := caretColor(tk)
		start, end := in.TextSelection()
		focused := in.Focused()
		runes := []rune(text.Get())
		w := in.Size().Get().Width
		cw := float32(-1) // hidden: DrawOver draws the block caret
		if !focused || start != end {
			cw = 1
		} else if x := inset + float32(len(runes))*size*0.6; x+size > w && w > 0 {
			cw = 2 // scrolled: a thicker native caret
		}
		return s.Of(s.CaretColor(col), s.CaretWidth(cw))
	}))
	in.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !in.Focused() {
			return
		}
		start, end := in.TextSelection()
		if start != end {
			return
		}
		now := p.Now()
		if lastAt != start {
			lastAt, moved = start, now
		}
		const period = 1060 * time.Millisecond
		phase := now.Sub(moved) % period
		lit := phase < period/2
		if lit {
			p.RepaintAfter(period/2 - phase)
		} else {
			p.RepaintAfter(period - phase)
		}
		if !lit {
			return
		}
		adv := p.ShapeText("0000000000", s.FontSize(size), 0).Width / 10
		x := r.X + inset + float32(start)*adv
		if x+adv > r.X+r.W-inset/2 {
			return // past the end: the text has scrolled
		}
		tk := theme.TokensFor(p.Theme())
		col := caretColor(tk)
		h := size * 1.25
		block := ui.Rect{X: x, Y: r.Y + (r.H-h)/2, W: adv, H: h}
		p.Fill(block, col, 0)
		runes := []rune(text.Peek())
		if start < len(runes) {
			ch := p.ShapeText(string(runes[start]), s.FontSize(size), 0)
			p.Text(ch, x, r.Y+(r.H-ch.Height)/2, glassFn(tk))
		}
	})
	// Repaint when text or focus changes so the block caret moves promptly.
	ui.Effect(func() {
		text.Get()
		if in.Focused() {
			lastAt = -1
		}
		_ = c
		in.Repaint()
	})
	return in
}
