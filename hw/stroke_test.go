package hw_test

import (
	"testing"
	"time"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/sound"
	"github.com/akring/spec01-mygo/theme"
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
	tt := ui.NewTester(func(c *ui.Context) {
		cfg.Apply(c)
		hw.Root(c, func() {
			ui.Column(c).Padding(16).Children(func() {
				if hw.Button(c, "Save", hw.ButtonProps{}).Clicked() {
					clicks++
				}
			})
		})
	}, 300, 200)
	r, ok := tt.Find("SAVE")
	if !ok {
		t.Fatal("no SAVE")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2

	got, stop := recordVoices()
	defer stop()
	tt.UsePointer(ui.PointerTouch, 0.5)
	tt.FingerDown(x, y)
	tt.FingerUp(x, y)
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}
	if !has(*got, sound.Down) {
		t.Errorf("tap played %v, want the down-stroke", *got)
	}
	if has(*got, sound.Up) {
		t.Errorf("up-stroke played at once (%v), want it as the key comes up", *got)
	}
	if !tt.FramePending() {
		t.Error("no frame asked for to bring the key up")
	}
	tt.Advance(200 * time.Millisecond)
	if !has(*got, sound.Up) {
		t.Errorf("after the stroke played %v, want the up-stroke", *got)
	}
}

// A tap on a hold-to-repeat key steps it once, however short.
func TestTapRepeatKey(t *testing.T) {
	v := 5.0
	cfg := theme.Default()
	tt := ui.NewTester(func(c *ui.Context) {
		cfg.Apply(c)
		hw.Root(c, func() {
			ui.Column(c).Width(260).Padding(16).Children(func() {
				hw.Stepper(c, "Copies", &v, 0, 10, 1)
			})
		})
	}, 300, 200)
	r, ok := tt.Find("Increase")
	if !ok {
		t.Fatal("no Increase key")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.UsePointer(ui.PointerTouch, 0.5)
	tt.FingerDown(x, y)
	tt.FingerUp(x, y)
	tt.Frame()
	if v != 6 {
		t.Errorf("after a tap v = %v, want 6", v)
	}
}
