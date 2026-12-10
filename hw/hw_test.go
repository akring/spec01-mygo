package hw_test

import (
	"testing"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type state struct {
	latch     *ui.Signal[bool]
	mode, tab *ui.Signal[int]
	clicks    int
	name      *ui.Signal[string]
	volume    *ui.Signal[float64]
}

func newState() *state {
	return &state{
		latch:  ui.NewSignal(false),
		mode:   ui.NewSignal(0),
		tab:    ui.NewSignal(0),
		name:   ui.NewSignal(""),
		volume: ui.NewSignal(0.0),
	}
}

func checkClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("owned writes: %v", w)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func view(st *state, cfg *theme.Config) func() {
	return func() {
		cfg.Apply()
		hw.Root(func() {
			ui.Column().Style(s.Width(360), s.Gap(16), s.Padding(16)).Children(func() {
				hw.Button("Save", hw.ButtonProps{Tone: hw.Primary}).OnClick(func() {
					st.clicks++
				})
				hw.Checkbox("Loop", st.latch)
				hw.Segmented("Mode", []string{"Auto", "Manual", "Off"}, st.mode)
				hw.Tabs([]string{"Overview", "Usage"}, st.tab, func(i int) {
					ui.Text([]string{"first page", "second page"}[i])
				})
				hw.TextField("Name", st.name)
				hw.Slider("Volume", st.volume, hw.SliderProps{Max: 100})
			})
		})
	}
}

func TestInteractions(t *testing.T) {
	st := newState()
	tt := ui.NewTester(view(st, theme.Default()), 400, 900)
	t.Cleanup(tt.Close)
	steps := []struct {
		click string
		check func() bool
	}{
		{"SAVE", func() bool { return st.clicks == 1 }},
		{"LOOP", func() bool { return st.latch.Peek() }},
		{"LOOP", func() bool { return !st.latch.Peek() }},
		{"MANUAL", func() bool { return st.mode.Peek() == 1 }},
		{"USAGE", func() bool { return st.tab.Peek() == 1 && tt.HasText("second page") }},
	}
	for _, step := range steps {
		if err := tt.Click(step.click); err != nil {
			t.Fatalf("click %s: %v", step.click, err)
		}
		if !step.check() {
			t.Errorf("after clicking %s: clicks=%d latch=%v mode=%d tab=%d",
				step.click, st.clicks, st.latch.Peek(), st.mode.Peek(), st.tab.Peek())
		}
	}
	checkClean(t, tt)
}

func TestKeyColorRoles(t *testing.T) {
	light := theme.New(theme.KeyColor{L: 0.9, C: 0.18, H: 100}) // a yellow
	if light.OnKey == s.RGB(255, 255, 255) {
		t.Error("a light key should carry dark legends")
	}
	if light.Highlight == s.Transparent {
		t.Error("a light key should mark text with its color")
	}
	dark := theme.New(theme.OrangeRed)
	if dark.OnKey != s.RGB(255, 255, 255) || dark.Highlight != s.Transparent {
		t.Errorf("orange-red: on key %v, highlight %v", dark.OnKey, dark.Highlight)
	}
	if def := theme.New(theme.KeyColor{}); def.Key != theme.Black {
		t.Errorf("zero key color = %v, want black", def.Key)
	}
}
