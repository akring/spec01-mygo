package hw_test

import (
	"testing"

	"github.com/akring/spec01-mygo/hw"
	"github.com/egoist/mygo/ui"
)

// dragAt presses at (x, y), moves by (dx, dy) in steps and lets go.
func dragAt(tt *ui.Tester, x, y, dx, dy float32) {
	tt.Press(x, y)
	for i := float32(1); i <= 8; i++ {
		tt.Move(x+dx*i/8, y+dy*i/8)
	}
	tt.Release(x+dx, y+dy)
}

func TestSegmentedDragKey(t *testing.T) {
	mode := 0
	tt := ui.NewTester(skin(func(c *ui.Context) {
		hw.Segmented(c, "Mode", []string{"Auto", "Manual", "Off"}, &mode)
	}), 420, 200)
	r, _ := tt.Find("AUTO")
	// On the sliding key, above the label.
	dragAt(tt, r.X+r.W/2, r.Y-40, 240, 0)
	if mode != 2 {
		t.Errorf("dragging the key: mode %d", mode)
	}
}

func TestSelectDragRow(t *testing.T) {
	city := 1
	tt := ui.NewTester(skin(func(c *ui.Context) {
		hw.Select(c, "City", []string{"Berlin", "Paris", "Tokyo", "Lima", "Oslo"}, &city)
	}), 420, 300)
	r, _ := tt.Find("Paris")
	dragAt(tt, r.X+r.W/2, r.Y+r.H/2, 0, -64)
	if city != 3 {
		t.Errorf("dragging up two rows: city %d", city)
	}
}

func TestDrawerDragBlank(t *testing.T) {
	open := true
	tt := ui.NewTester(skin(func(c *ui.Context) {
		hw.Drawer(c, &open, hw.DrawerProps{Title: "Filters", Description: "Narrow the list."})
	}), 420, 500)
	// Beside the description, on the sheet itself.
	r, _ := tt.Find("Narrow the list.")
	dragAt(tt, r.X+r.W-20, r.Y-14, 0, 200)
	if open {
		t.Error("dragging the sheet by its blank part left it open")
	}
}

func TestSideTabsDrag(t *testing.T) {
	side := 0
	tt := ui.NewTester(skin(func(c *ui.Context) {
		hw.SideTabs(c, []string{"One", "Two", "Three"}, &side, func(i int) { ui.Text(c, "panel") })
	}), 420, 300)
	r, _ := tt.Find("ONE")
	dragAt(tt, r.X+r.W/2, r.Y+r.H/2, 0, 76)
	if side != 2 {
		t.Errorf("side %d", side)
	}
}
