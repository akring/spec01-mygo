package hw_test

import (
	"testing"
	"time"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/sound"
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// recordVoices records what plays until the returned func stops it.
func recordVoices() (*[]sound.Voice, func()) {
	var got []sound.Voice
	sound.Record(func(v sound.Voice) { got = append(got, v) })
	return &got, func() { sound.Record(nil) }
}

func has(vs []sound.Voice, v sound.Voice) bool {
	for _, x := range vs {
		if x == v {
			return true
		}
	}
	return false
}

// A finger's quick tap goes the key's whole travel: both halves of its
// sound play, the up-stroke only once the key has had its time down.
func TestTapFullStroke(t *testing.T) {
	clicks := 0
	cfg := theme.Default()
	tt := ui.NewTester(func() {
		cfg.Apply()
		hw.Root(func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				hw.Button("Save", hw.ButtonProps{}).OnClick(func() {
					clicks++
				})
			})
		})
	}, 300, 200)
	t.Cleanup(tt.Close)
	r, ok := tt.Find("SAVE")
	if !ok {
		t.Fatal("no SAVE")
	}
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}

	got, stop := recordVoices()
	defer stop()
	tt.UsePointer(ui.PointerTouch, 0.5)
	tt.Press(p, 0)
	tt.Release(p)
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}
	if !has(*got, sound.Down) {
		t.Errorf("tap played %v, want the down-stroke", *got)
	}
	if has(*got, sound.Up) {
		t.Errorf("up-stroke played at once (%v), want it as the key comes up", *got)
	}
	if tt.Timers() == 0 {
		t.Error("no timer scheduled to bring the key up")
	}
	tt.Advance(200 * time.Millisecond)
	if !has(*got, sound.Up) {
		t.Errorf("after the stroke played %v, want the up-stroke", *got)
	}
	checkClean(t, tt)
}

// A tap on a hold-to-repeat key steps it once, however short.
func TestTapRepeatKey(t *testing.T) {
	v := ui.NewSignal(5.0)
	cfg := theme.Default()
	tt := ui.NewTester(func() {
		cfg.Apply()
		hw.Root(func() {
			ui.Column().Style(s.Width(260), s.Padding(16)).Children(func() {
				hw.Stepper("Copies", v, 0, 10, 1)
			})
		})
	}, 300, 200)
	t.Cleanup(tt.Close)
	r, ok := tt.Find("Increase")
	if !ok {
		t.Fatal("no Increase key")
	}
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.UsePointer(ui.PointerTouch, 0.5)
	tt.FingerDown(p)
	tt.FingerUp(p)
	tt.Frame()
	if v.Peek() != 6 {
		t.Errorf("after a tap v = %v, want 6", v.Peek())
	}
	checkClean(t, tt)
}
