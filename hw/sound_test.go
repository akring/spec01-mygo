package hw_test

import (
	"slices"
	"testing"
	"time"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// heard records the voices an interaction plays.
func heard(t *testing.T) *[]sound.Voice {
	var got []sound.Voice
	sound.Record(func(v sound.Voice) { got = append(got, v) })
	t.Cleanup(func() { sound.Record(nil) })
	return &got
}

func TestSounds(t *testing.T) {
	var on, latch bool
	mode, open := 0, false
	text := ""
	tt := ui.NewTester(skin(func(c *ui.Context) {
		hw.Button(c, "Save", hw.ButtonProps{Tone: hw.Primary})
		hw.Button(c, "Cancel", hw.ButtonProps{})
		hw.Checkbox(c, "Loop", &latch)
		hw.SwitchControl(c, &on).Label("Power")
		hw.Segmented(c, "", []string{"Auto", "Manual"}, &mode)
		hw.Menubar(c, []hw.MenubarMenu{{Label: "File", Items: []hw.MenuItem{{Label: "New"}}}})
		if hw.Button(c, "Open", hw.ButtonProps{}).Clicked() {
			open = true
		}
		hw.Dialog(c, &open, hw.DialogProps{Title: "Sure?"})
		hw.TextField(c, "Name", &text)
	}), 420, 1000)
	cases := []struct {
		name string
		do   func()
		want []sound.Voice
	}{
		{"primary key", func() { tt.Click("SAVE") }, []sound.Voice{sound.DownPrimary, sound.Up}},
		{"key", func() { tt.Click("CANCEL") }, []sound.Voice{sound.Down, sound.Up}},
		{"latch catches", func() { tt.Click("LOOP") }, []sound.Voice{sound.LatchDown}},
		{"latch releases", func() { tt.Click("LOOP") }, []sound.Voice{sound.Up, sound.LatchUp}},
		{"switch", func() { tt.Click("Power") }, []sound.Voice{sound.DownPrimary}},
		{"segment", func() { tt.Click("MANUAL") }, []sound.Voice{sound.Tick}},
		// A menu opens on the press, popping.
		{"menu opens", func() { tt.Click("FILE") }, []sound.Voice{sound.Open}},
		{"menu closes", func() { tt.Key(0, ui.KeyEscape) }, nil},
		// The key that opens a dialog clicked just now: the dialog is quiet.
		{"dialog by key", func() { tt.Click("OPEN") }, []sound.Voice{sound.Down, sound.Up}},
		{"dialog closes", func() { tt.Key(0, ui.KeyEscape) }, nil},
		// Opened by anything else, it pops.
		{"dialog pops", func() { open = true; tt.Frame() }, []sound.Voice{sound.Open}},
	}
	for _, tc := range cases {
		got := heard(t)
		// Past the windows in which sounds count as one, in real time.
		time.Sleep(200 * time.Millisecond)
		tt.Advance(100 * time.Millisecond)
		tc.do()
		if !slices.Equal(*got, tc.want) {
			t.Errorf("%s: heard %v, want %v", tc.name, *got, tc.want)
		}
	}
}
