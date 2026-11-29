package hw_test

import (
	"testing"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

type state struct {
	latch     bool
	mode, tab int
	clicks    int
	name      string
	volume    float64
}

func view(s *state, cfg *theme.Config) func(c *ui.Context) {
	return func(c *ui.Context) {
		cfg.Apply(c)
		hw.Root(c, func() {
			ui.Column(c).Width(360).Gap(16).Padding(16).Children(func() {
				if hw.Button(c, "Save", hw.ButtonProps{Tone: hw.Primary}).Clicked() {
					s.clicks++
				}
				hw.Checkbox(c, "Loop", &s.latch)
				hw.Segmented(c, "Mode", []string{"Auto", "Manual", "Off"}, &s.mode)
				hw.Tabs(c, []string{"Overview", "Usage"}, &s.tab, func(i int) {
					ui.Text(c, []string{"first page", "second page"}[i])
				})
				hw.TextField(c, "Name", &s.name)
				hw.Slider(c, "Volume", &s.volume, hw.SliderProps{Max: 100})
			})
		})
	}
}

func TestInteractions(t *testing.T) {
	s := &state{}
	tt := ui.NewTester(view(s, theme.Default()), 400, 900)
	steps := []struct {
		click string
		check func() bool
	}{
		{"SAVE", func() bool { return s.clicks == 1 }},
		{"LOOP", func() bool { return s.latch }},
		{"LOOP", func() bool { return !s.latch }},
		{"MANUAL", func() bool { return s.mode == 1 }},
		{"USAGE", func() bool { return s.tab == 1 && tt.HasText("second page") }},
	}
	for _, st := range steps {
		if err := tt.Click(st.click); err != nil {
			t.Fatalf("click %s: %v", st.click, err)
		}
		if !st.check() {
			t.Errorf("after clicking %s: state %+v", st.click, *s)
		}
	}
}

func TestKeyColorRoles(t *testing.T) {
	light := theme.New(theme.KeyColor{L: 0.9, C: 0.18, H: 100}) // a yellow
	if light.OnKey == (ui.RGB(255, 255, 255)) {
		t.Error("a light key should carry dark legends")
	}
	if light.Highlight == ui.Transparent {
		t.Error("a light key should mark text with its color")
	}
	dark := theme.New(theme.OrangeRed)
	if dark.OnKey != ui.RGB(255, 255, 255) || dark.Highlight != ui.Transparent {
		t.Errorf("orange-red: on key %v, highlight %v", dark.OnKey, dark.Highlight)
	}
	if def := theme.New(theme.KeyColor{}); def.Key != theme.Black {
		t.Errorf("zero key color = %v, want black", def.Key)
	}
}
