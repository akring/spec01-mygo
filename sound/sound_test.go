package sound

import (
	"math"
	"testing"
)

// Every voice renders a short sound that is neither silent nor clipped.
func TestRender(t *testing.T) {
	for v := Down; v <= Error; v++ {
		s := render(v)
		peak := 0.0
		for _, x := range s {
			peak = max(peak, math.Abs(float64(x)))
		}
		dur := float64(len(s)) / rate
		if peak < 0.005 || peak >= 1 || dur > 0.4 {
			t.Errorf("voice %d: peak %.3f, %.3fs", v, peak, dur)
		}
	}
}
