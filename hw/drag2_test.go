package hw_test

import (
	"testing"

	"github.com/akring/spec01-mygo/hw"
	"github.com/egoist/mygo/ui"
)

// dragAt presses at (x, y), moves by (dx, dy) in steps and lets go.
func dragAt(tt *ui.Tester, x, y, dx, dy float32) {
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for i := float32(1); i <= 8; i++ {
		tt.MoveTo(ui.Point{X: x + dx*i/8, Y: y + dy*i/8})
	}
	tt.Release(ui.Point{X: x + dx, Y: y + dy})
}

func TestSegmentedDragKey(t *testing.T) {
	mode := ui.NewSignal(0)
	tt := ui.NewTester(skin(func() {
		hw.Segmented("Mode", []string{"Auto", "Manual", "Off"}, mode)
	}), 420, 200)
	t.Cleanup(tt.Close)
	r, _ := tt.Find("AUTO")
	// On the sliding key, above the label.
	dragAt(tt, r.X+r.W/2, r.Y-40, 240, 0)
	if mode.Peek() != 2 {
		t.Errorf("dragging the key: mode %d", mode.Peek())
	}
	checkClean(t, tt)
}

func TestSelectDragRow(t *testing.T) {
	city := ui.NewSignal(1)
	tt := ui.NewTester(skin(func() {
		hw.Select("City", []string{"Berlin", "Paris", "Tokyo", "Lima", "Oslo"}, city)
	}), 420, 300)
	t.Cleanup(tt.Close)
	r, _ := tt.Find("Paris")
	dragAt(tt, r.X+r.W/2, r.Y+r.H/2, 0, -64)
	if city.Peek() != 3 {
		t.Errorf("dragging up two rows: city %d", city.Peek())
	}
	checkClean(t, tt)
}

func TestDrawerDragBlank(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(skin(func() {
		hw.Drawer(open, hw.DrawerProps{Title: "Filters", Description: "Narrow the list."})
	}), 420, 500)
	t.Cleanup(tt.Close)
	// Beside the description, on the sheet itself.
	r, _ := tt.Find("Narrow the list.")
	dragAt(tt, r.X+r.W-20, r.Y-14, 0, 200)
	if open.Peek() {
		t.Error("dragging the sheet by its blank part left it open")
	}
	checkClean(t, tt)
}

func TestSideTabsDrag(t *testing.T) {
	side := ui.NewSignal(0)
	tt := ui.NewTester(skin(func() {
		hw.SideTabs([]string{"One", "Two", "Three"}, side, func(i int) { ui.Text("panel") })
	}), 420, 300)
	t.Cleanup(tt.Close)
	r, _ := tt.Find("ONE")
	dragAt(tt, r.X+r.W/2, r.Y+r.H/2, 0, 76)
	if side.Peek() != 2 {
		t.Errorf("side %d", side.Peek())
	}
	checkClean(t, tt)
}
