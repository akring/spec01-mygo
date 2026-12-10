package theme

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// contrast is the WCAG contrast ratio of two opaque colors.
func contrast(a, b s.Color) float64 {
	lum := func(c s.Color) float64 {
		f := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*f(c.R) + 0.7152*f(c.G) + 0.0722*f(c.B)
	}
	x, y := lum(a), lum(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func TestDarkContrast(t *testing.T) {
	keys := map[string]KeyColor{"black": Black, "orange": OrangeRed,
		"blue": {0.58, 0.2, 258}, "yellow": {0.88, 0.17, 95}, "crt": {0.82, 0.25, 142}}
	for name, k := range keys {
		tk := NewDark(k)
		for _, p := range []struct {
			what   string
			fg, bg s.Color
			min    float64
		}{
			{"ink on paper", tk.Ink, tk.Paper, 7},
			{"dim on paper", tk.Dim, tk.Paper, 4.5},
			{"dim on card", tk.Dim, tk.Card, 4.5},
			{"ink on key", tk.Ink, tk.LightKey, 4.5},
			{"key ink on paper", tk.KeyInk, tk.Paper, 4.5},
			{"LCD ink", tk.LCDInk, tk.LCDTop, 2.5},
			{"LCD print", tk.LCDPrint, tk.LCDTop, 4},
			{"lamp, lit and unlit", tk.KeyLamp, tk.LED, 2},
			{"unlit lamp on key", tk.KeyLED, tk.LightKeyTop, 1.4},
			{"key on paper", tk.KeyFace, tk.Paper, 2.5},
		} {
			if got := contrast(p.fg, p.bg); got < p.min {
				t.Errorf("%s: %s %.2f, want %.1f", name, p.what, got, p.min)
			}
		}
		// The legend is as readable on the dark body's key as on the light's.
		l := New(k)
		if got, was := contrast(tk.OnKey, tk.KeyFace), contrast(l.OnKey, l.KeyFace); got < min(was, 4.5) {
			t.Errorf("%s: legend on key %.2f, light %.2f", name, got, was)
		}
	}
}

func TestAppearance(t *testing.T) {
	cfg := NewConfig(Black)
	var dark bool
	tt := ui.NewTester(func() {
		cfg.Apply()
		ui.Effect(func() {
			dark = TokensOf().Dark
		})
	}, 100, 100)
	t.Cleanup(tt.Close)
	want := func(when string, w bool) {
		t.Helper()
		tt.Frame()
		if dark != w {
			t.Errorf("%s: dark %v, want %v", when, dark, w)
		}
	}
	want("light system", false)
	tt.SetDark(true)
	want("dark system", true)
	cfg.SetAppearance(Light)
	want("forced light", false)
	cfg.SetAppearance(System)
	want("system again", true)
	tt.SetDark(false)
	want("light system again", false)
	cfg.SetAppearance(Dark)
	want("forced dark", true)
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("owned writes: %v", w)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}
