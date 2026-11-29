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
	tt.Press(x, y)
	for i := float32(1); i <= 8; i++ {
		tt.Move(x+dx*i/8, y+dy*i/8)
	}
	tt.Release(x+dx, y+dy)
}

func TestSegmentedDrag(t *testing.T) {
	mode := 0
	tt := ui.NewTester(skin(func(c *ui.Context) {
		hw.Segmented(c, "Mode", []string{"Auto", "Manual", "Off"}, &mode)
	}), 420, 200)
	dragAcross(t, tt, "AUTO", 240, 0)
	if mode != 2 {
		t.Errorf("dragged to the end: mode %d", mode)
	}
	dragAcross(t, tt, "OFF", -120, 0)
	if mode != 1 {
		t.Errorf("dragged back one: mode %d", mode)
	}
}

func TestSlideSwitchDrag(t *testing.T) {
	look, speed := 0, 0
	tt := ui.NewTester(skin(func(c *ui.Context) {
		hw.SlideSwitch(c, "Look", []string{"Warm", "Neutral", "Cool"}, &look, false)
		hw.SlideSwitch(c, "Speed", []string{"Fast", "Mid", "Slow"}, &speed, true)
	}), 420, 400)
	dragAcross(t, tt, "WARM", 128, 0)
	if look != 2 {
		t.Errorf("look %d", look)
	}
	dragAcross(t, tt, "FAST", 0, 34)
	if speed != 1 {
		t.Errorf("speed %d", speed)
	}
}

func TestSwitchDrag(t *testing.T) {
	on := false
	tt := ui.NewTester(skin(func(c *ui.Context) {
		hw.SwitchControl(c, &on).Label("Power")
	}), 420, 200)
	r, _ := tt.Find("Power")
	x, y := r.X+8, r.Y+r.H/2
	// A short drag that doesn't pass the middle leaves it off, though it
	// ends on the switch, where a click would turn it on.
	tt.Press(x, y)
	tt.Move(x+6, y)
	tt.Release(x+6, y)
	if on {
		t.Error("a short drag turned it on")
	}
	tt.Press(x, y)
	for i := float32(1); i <= 4; i++ {
		tt.Move(x+i*8, y)
	}
	tt.Release(x+32, y)
	if !on {
		t.Error("a drag across did not turn it on")
	}
	tt.Click("Power")
	if on {
		t.Error("a click did not turn it off")
	}
}

func TestDrawerDragDown(t *testing.T) {
	open := true
	answer := 0
	tt := ui.NewTester(skin(func(c *ui.Context) {
		if a := hw.Drawer(c, &open, hw.DrawerProps{Title: "Filters"}); a != 0 {
			answer = a
		}
	}), 420, 500)
	dragAcross(t, tt, "FILTERS", 0, 200)
	if open || answer != -1 {
		t.Errorf("open %v, answer %d", open, answer)
	}
}

func TestCarouselSwipe(t *testing.T) {
	slide := 0
	tt := ui.NewTester(skin(func(c *ui.Context) {
		hw.Carousel(c, 3, &slide, func(i int) { hw.SlideText(c, []string{"Slide A", "Slide B", "Slide C"}[i]) })
	}), 420, 300)
	dragAcross(t, tt, "SLIDE A", -200, 0)
	if slide != 1 {
		t.Errorf("slide %d", slide)
	}
}

func TestModeDialDrag(t *testing.T) {
	mode := 1
	tt := ui.NewTester(skin(func(c *ui.Context) {
		hw.ModeDial(c, "Effort", []string{"Low", "Med", "High"}, &mode, 0)
	}), 420, 300)
	// From Med at the top round to High at the lower right.
	r, _ := tt.Find("MED")
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	for i := float32(1); i <= 8; i++ {
		tt.Move(x+i*9, y+i*13)
	}
	tt.Release(x+72, y+104)
	if mode != 2 {
		t.Errorf("mode %d", mode)
	}
}
