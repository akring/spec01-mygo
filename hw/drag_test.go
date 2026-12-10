package hw_test

import (
	"testing"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestMain(m *testing.M) {
	// Tests click and drag a lot; they play nothing.
	sound.SetEnabled(false)
	m.Run()
}

// dragAcross presses at the middle of from, moves to the right by steps,
// and lets go at dx from where it pressed.
func dragAcross(t *testing.T, tt *ui.Tester, from string, dx, dy float32) {
	t.Helper()
	r, ok := tt.Find(from)
	if !ok {
		t.Fatalf("no %q in %q", from, tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for i := float32(1); i <= 8; i++ {
		tt.MoveTo(ui.Point{X: x + dx*i/8, Y: y + dy*i/8})
	}
	tt.Release(ui.Point{X: x + dx, Y: y + dy})
}

func TestSegmentedDrag(t *testing.T) {
	mode := ui.NewSignal(0)
	tt := ui.NewTester(skin(func() {
		hw.Segmented("Mode", []string{"Auto", "Manual", "Off"}, mode)
	}), 420, 200)
	t.Cleanup(tt.Close)
	dragAcross(t, tt, "AUTO", 240, 0)
	if mode.Peek() != 2 {
		t.Errorf("dragged to the end: mode %d", mode.Peek())
	}
	dragAcross(t, tt, "OFF", -120, 0)
	if mode.Peek() != 1 {
		t.Errorf("dragged back one: mode %d", mode.Peek())
	}
	checkClean(t, tt)
}

func TestSlideSwitchDrag(t *testing.T) {
	look, speed := ui.NewSignal(0), ui.NewSignal(0)
	tt := ui.NewTester(skin(func() {
		hw.SlideSwitch("Look", []string{"Warm", "Neutral", "Cool"}, look, false)
		hw.SlideSwitch("Speed", []string{"Fast", "Mid", "Slow"}, speed, true)
	}), 420, 400)
	t.Cleanup(tt.Close)
	dragAcross(t, tt, "WARM", 128, 0)
	if look.Peek() != 2 {
		t.Errorf("look %d", look.Peek())
	}
	dragAcross(t, tt, "FAST", 0, 34)
	if speed.Peek() != 1 {
		t.Errorf("speed %d", speed.Peek())
	}
	checkClean(t, tt)
}

func TestSwitchDrag(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(skin(func() {
		hw.SwitchControl(on).Label("Power")
	}), 420, 200)
	t.Cleanup(tt.Close)
	r, _ := tt.Find("Power")
	x, y := r.X+8, r.Y+r.H/2
	// A short drag that doesn't pass the middle leaves it off, though it
	// ends on the switch, where a click would turn it on.
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 6, Y: y})
	tt.Release(ui.Point{X: x + 6, Y: y})
	if on.Peek() {
		t.Error("a short drag turned it on")
	}
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for i := float32(1); i <= 4; i++ {
		tt.MoveTo(ui.Point{X: x + i*8, Y: y})
	}
	tt.Release(ui.Point{X: x + 32, Y: y})
	if !on.Peek() {
		t.Error("a drag across did not turn it on")
	}
	tt.Click("Power")
	if on.Peek() {
		t.Error("a click did not turn it off")
	}
	checkClean(t, tt)
}

func TestDrawerDragDown(t *testing.T) {
	open := ui.NewSignal(true)
	answer := 0
	tt := ui.NewTester(skin(func() {
		hw.Drawer(open, hw.DrawerProps{
			Title:     "Filters",
			OnConfirm: func() { answer = 1 },
			OnCancel:  func() { answer = -1 },
		})
	}), 420, 500)
	t.Cleanup(tt.Close)
	dragAcross(t, tt, "FILTERS", 0, 200)
	if open.Peek() || answer != -1 {
		t.Errorf("open %v, answer %d", open.Peek(), answer)
	}
	checkClean(t, tt)
}

func TestCarouselSwipe(t *testing.T) {
	slide := ui.NewSignal(0)
	tt := ui.NewTester(skin(func() {
		hw.Carousel(3, slide, func(i int) { hw.SlideText([]string{"Slide A", "Slide B", "Slide C"}[i]) })
	}), 420, 300)
	t.Cleanup(tt.Close)
	dragAcross(t, tt, "SLIDE A", -200, 0)
	if slide.Peek() != 1 {
		t.Errorf("slide %d", slide.Peek())
	}
	checkClean(t, tt)
}

func TestModeDialDrag(t *testing.T) {
	mode := ui.NewSignal(1)
	tt := ui.NewTester(skin(func() {
		hw.ModeDial("Effort", []string{"Low", "Med", "High"}, mode, 0)
	}), 420, 300)
	t.Cleanup(tt.Close)
	// From Med at the top round to High at the lower right.
	r, _ := tt.Find("MED")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for i := float32(1); i <= 8; i++ {
		tt.MoveTo(ui.Point{X: x + i*9, Y: y + i*13})
	}
	tt.Release(ui.Point{X: x + 72, Y: y + 104})
	if mode.Peek() != 2 {
		t.Errorf("mode %d", mode.Peek())
	}
	checkClean(t, tt)
}
