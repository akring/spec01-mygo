// Package sound plays the kit's interaction sounds, as a mechanical keyboard
// app does: every sound is synthesized on the spot, so there are no audio
// files, and each play varies its pitch and level a little, as no two
// presses of a real switch sound alike. It ports SPEC-01's sound.ts, voice
// for voice.
//
//   - Keys sound in two parts, as a switch does: a thock as the key goes
//     down (Down, on the press) and a lighter click as it comes back up (Up,
//     on the click). A primary key is deeper. Latches are quieter.
//   - Detents, wheel rows and switch positions Tick: short and bright.
//   - Anything on a screen Blips like a piezo instead.
//   - Typing in a text field sounds like a keyboard.
//   - A popup opening flips open with a soft pop.
//   - Outcomes chime: success, warning, error.
//
// On a phone each sound is also felt, as the kit's haptics.ts has it: a key
// is a light tap, a primary key or a latch going down a firmer one, a
// detent or a choice on a screen the tick of a selection, and outcomes the
// system's own. Muting the sounds leaves the haptics, as a phone's silent
// switch does; SetHaptics turns them off. Desktops have none.
package sound

import (
	"math"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/audio"
)

// Voice is one of the kit's sounds.
type Voice int

const (
	Down        Voice = iota // a key bottoming out
	DownPrimary              // a primary key: bigger and lower
	Up                       // the key returning: lighter and higher
	LatchDown                // a latch catching: a soft clack and a faint spring
	LatchUp                  // a latch releasing: a light snap and a ring
	Tick                     // a detent: a tiny, bright click
	Blip                     // a piezo beep, for what is on a screen
	Type                     // a keyboard switch
	TypeSpace                // the space bar
	TypeBig                  // Enter and Backspace
	TypeUp                   // a key coming back up
	Open                     // a popup flipping open
	Success                  // a rising two-note chime
	Warning                  // two flat notes
	Error                    // two low buzzes
)

const rate = 48000

// master is the level of every sound, as the kit's master gain.
const master = 0.55

var (
	mu       sync.Mutex
	enabled  = true
	haptics  = true
	last     time.Time // the last sound played
	lastFeel time.Time // the last feedback, for Feel's 30 ms window
)

// Enabled reports whether sounds play.
func Enabled() bool {
	mu.Lock()
	defer mu.Unlock()
	return enabled
}

// SetEnabled turns the sounds on or off, as the kit's mute.
func SetEnabled(on bool) {
	mu.Lock()
	enabled = on
	mu.Unlock()
}

// Haptics reports whether sounds are also felt on a phone.
func Haptics() bool {
	mu.Lock()
	defer mu.Unlock()
	return haptics
}

// SetHaptics turns the haptics that go with the sounds on or off.
func SetHaptics(on bool) {
	mu.Lock()
	haptics = on
	mu.Unlock()
}

// feel is the haptic that goes with each voice; voices left out, as the
// key coming back up or typing, which the system keyboard feels itself,
// have none.
var feel = map[Voice]func(){
	Down:        mygo.Haptics.Light,
	DownPrimary: mygo.Haptics.Medium,
	LatchDown:   mygo.Haptics.Medium, // haptics.ts: rigid
	LatchUp:     mygo.Haptics.Light,  // haptics.ts: soft
	Tick:        mygo.Haptics.Selection,
	Blip:        mygo.Haptics.Selection,
	Success:     mygo.Haptics.Success,
	Warning:     mygo.Haptics.Warning,
	Error:       mygo.Haptics.Error,
}

var recorder func(Voice)

// Record has f called with every voice played from now, whether sounds are
// enabled or not, for tests to check what an interaction sounds; nil stops.
func Record(f func(Voice)) {
	mu.Lock()
	recorder = f
	mu.Unlock()
}

// Play plays v now.
func Play(v Voice) {
	mu.Lock()
	if recorder != nil {
		recorder(v)
	}
	last = time.Now()
	on, felt := enabled, haptics
	mu.Unlock()
	if f := feel[v]; f != nil && felt {
		f()
	}
	if !on {
		return
	}
	samples := render(v)
	audio.NewSound(rate, 1, samples).Play()
}

// Feel plays v as feedback for a change, as the kit's haptic does: two
// within 30 ms count as one, so a press that also moves a value sounds
// once, and a fast drag doesn't blur into a buzz while a steady one still
// ticks at every detent.
func Feel(v Voice) {
	mu.Lock()
	now := time.Now()
	if now.Sub(lastFeel) < 30*time.Millisecond {
		mu.Unlock()
		return
	}
	lastFeel = now
	mu.Unlock()
	Play(v)
}

// PlayedWithin reports whether a sound played within d, as the press that
// opened a popup already clicked.
func PlayedWithin(d time.Duration) bool {
	mu.Lock()
	defer mu.Unlock()
	return time.Since(last) < d
}

// vary returns 1 give or take amount, at random.
func vary(amount float64) float64 { return 1 + (rand.Float64()*2-1)*amount }

type filterKind int

const (
	bandpass filterKind = iota
	highpass
)

// burstSpec is a burst of filtered noise: the contact of plastic on
// plastic.
type burstSpec struct {
	at     float64
	kind   filterKind
	freq   float64
	q      float64
	level  float64
	decay  float64
	square bool
}

type waveform int

const (
	sine waveform = iota
	square
	triangle
)

// toneSpec is a tone with a pitch drop and a fast decay: a key's body or a
// piezo beep.
type toneSpec struct {
	at     float64
	wave   waveform
	freq   float64
	to     float64 // the pitch it falls to over its decay; freq when 0
	level  float64
	decay  float64
	attack float64 // 1 ms when 0
}

type voiceSpec struct {
	bursts []burstSpec
	tones  []toneSpec
}

var voices = map[Voice]voiceSpec{
	Down: {
		bursts: []burstSpec{{freq: 2600, q: 0.9, level: 0.32, decay: 0.022}},
		tones:  []toneSpec{{freq: 210, to: 130, level: 0.4, decay: 0.05}},
	},
	DownPrimary: {
		bursts: []burstSpec{{freq: 2100, q: 0.8, level: 0.36, decay: 0.026}},
		tones:  []toneSpec{{freq: 165, to: 100, level: 0.55, decay: 0.07}},
	},
	Up: {
		bursts: []burstSpec{{freq: 3900, q: 1.2, level: 0.16, decay: 0.012}},
		tones:  []toneSpec{{freq: 300, to: 240, level: 0.1, decay: 0.018}},
	},
	LatchDown: {
		bursts: []burstSpec{{freq: 2000, q: 0.8, level: 0.18, decay: 0.018}, {at: 0.004, freq: 1150, q: 14, level: 0.035, decay: 0.05}},
		tones:  []toneSpec{{freq: 160, to: 110, level: 0.2, decay: 0.045}},
	},
	LatchUp: {
		bursts: []burstSpec{{freq: 3200, q: 1, level: 0.11, decay: 0.012}, {at: 0.003, freq: 1600, q: 12, level: 0.03, decay: 0.04}},
	},
	Tick: {
		bursts: []burstSpec{{kind: highpass, freq: 3200, q: 0.7, level: 0.2, decay: 0.006}},
		tones:  []toneSpec{{freq: 4300, level: 0.035, decay: 0.01}},
	},
	Blip: {
		tones: []toneSpec{{wave: square, freq: 2350, level: 0.035, decay: 0.045, attack: 0.002}},
	},
	Type: {
		bursts: []burstSpec{{freq: 3300, q: 1.1, level: 0.22, decay: 0.014}},
		tones:  []toneSpec{{freq: 260, to: 190, level: 0.18, decay: 0.03}},
	},
	TypeSpace: {
		bursts: []burstSpec{{freq: 2200, q: 0.8, level: 0.26, decay: 0.022}, {at: 0.006, freq: 900, q: 6, level: 0.05, decay: 0.03}},
		tones:  []toneSpec{{freq: 170, to: 120, level: 0.26, decay: 0.05}},
	},
	TypeBig: {
		bursts: []burstSpec{{freq: 2600, q: 0.9, level: 0.26, decay: 0.018}},
		tones:  []toneSpec{{freq: 200, to: 140, level: 0.28, decay: 0.045}},
	},
	TypeUp: {
		bursts: []burstSpec{{freq: 4400, q: 1.3, level: 0.08, decay: 0.008}},
	},
	Open: {
		bursts: []burstSpec{{freq: 2600, q: 1, level: 0.1, decay: 0.012}},
		tones:  []toneSpec{{freq: 520, to: 820, level: 0.045, decay: 0.06, attack: 0.003}},
	},
	Success: {
		tones: []toneSpec{{freq: 1318, level: 0.07, decay: 0.09, attack: 0.004}, {at: 0.075, freq: 1760, level: 0.07, decay: 0.16, attack: 0.004}},
	},
	Warning: {
		tones: []toneSpec{{wave: triangle, freq: 880, level: 0.08, decay: 0.08}, {at: 0.11, wave: triangle, freq: 880, level: 0.08, decay: 0.08}},
	},
	Error: {
		tones: []toneSpec{{wave: square, freq: 220, level: 0.04, decay: 0.09}, {at: 0.12, wave: square, freq: 196, level: 0.04, decay: 0.14}},
	},
}

// render synthesizes v, varied a little, at 48 kHz in mono.
func render(v Voice) []float32 {
	spec := voices[v]
	end := 0.0
	for _, b := range spec.bursts {
		end = max(end, b.at+b.decay+0.02)
	}
	for _, t := range spec.tones {
		end = max(end, t.at+t.decay+0.02)
	}
	out := make([]float64, int(end*rate)+1)
	for _, b := range spec.bursts {
		burst(out, b)
	}
	for _, t := range spec.tones {
		tone(out, t)
	}
	samples := make([]float32, len(out))
	for i, s := range out {
		samples[i] = float32(max(-1, min(1, s*master)))
	}
	return samples
}

// envelope is the gain at t seconds into a sound of peak level: up from 0
// over attack, as a linear ramp, then down to 0.0001 at decay, as an
// exponential one, as Web Audio's ramps are.
func envelope(t, attack, decay, level float64) float64 {
	switch {
	case t < 0 || t > decay:
		return 0
	case t < attack:
		return level * t / attack
	default:
		return level * math.Pow(0.0001/level, (t-attack)/(decay-attack))
	}
}

// biquad is a second-order filter, by the Audio EQ Cookbook, as Web Audio's
// BiquadFilterNode.
type biquad struct {
	b0, b1, b2, a1, a2 float64
	x1, x2, y1, y2     float64
}

func newBiquad(kind filterKind, freq, q float64) *biquad {
	w0 := 2 * math.Pi * freq / rate
	cos, sin := math.Cos(w0), math.Sin(w0)
	var b0, b1, b2, a0, a1, a2 float64
	switch kind {
	case highpass:
		// Web Audio takes a highpass's Q in decibels.
		alpha := sin / (2 * math.Pow(10, q/20))
		b0, b1, b2 = (1+cos)/2, -(1 + cos), (1+cos)/2
		a0, a1, a2 = 1+alpha, -2*cos, 1-alpha
	default:
		alpha := sin / (2 * q)
		b0, b1, b2 = alpha, 0, -alpha
		a0, a1, a2 = 1+alpha, -2*cos, 1-alpha
	}
	return &biquad{b0: b0 / a0, b1: b1 / a0, b2: b2 / a0, a1: a1 / a0, a2: a2 / a0}
}

func (f *biquad) next(x float64) float64 {
	y := f.b0*x + f.b1*f.x1 + f.b2*f.x2 - f.a1*f.y1 - f.a2*f.y2
	f.x2, f.x1, f.y2, f.y1 = f.x1, x, f.y1, y
	return y
}

func burst(out []float64, b burstSpec) {
	f := newBiquad(b.kind, b.freq*vary(0.06), b.q)
	level := b.level * vary(0.15)
	start := int(b.at * rate)
	n := int((b.decay + 0.02) * rate)
	for i := 0; i < n && start+i < len(out); i++ {
		t := float64(i) / rate
		out[start+i] += f.next(rand.Float64()*2-1) * envelope(t, 0.0008, b.decay, level)
	}
}

func tone(out []float64, s toneSpec) {
	attack := s.attack
	if attack == 0 {
		attack = 0.001
	}
	to := s.to
	if to == 0 {
		to = s.freq
	}
	f0 := s.freq * vary(0.04)
	f1 := max(20, to/s.freq*f0)
	level := s.level * vary(0.12)
	start := int(s.at * rate)
	n := int((s.decay + 0.02) * rate)
	phase := 0.0
	for i := 0; i < n && start+i < len(out); i++ {
		t := float64(i) / rate
		// The pitch falls exponentially over the decay, then holds.
		f := f1
		if t < s.decay {
			f = f0 * math.Pow(f1/f0, t/s.decay)
		}
		phase += f / rate
		out[start+i] += wave(s.wave, phase, f) * envelope(t, attack, s.decay, level)
	}
}

// wave is a band-limited waveform at phase (in cycles) of frequency f: its
// odd harmonics up to the Nyquist frequency, as an oscillator's
// PeriodicWave is, so that a square beep does not alias.
func wave(w waveform, phase, f float64) float64 {
	x := 2 * math.Pi * phase
	switch w {
	case square:
		s := 0.0
		for k := 1.0; k*f < rate/2; k += 2 {
			s += math.Sin(k*x) / k
		}
		return s * 4 / math.Pi
	case triangle:
		s, sign := 0.0, 1.0
		for k := 1.0; k*f < rate/2; k += 2 {
			s += sign * math.Sin(k*x) / (k * k)
			sign = -sign
		}
		return s * 8 / (math.Pi * math.Pi)
	default:
		return math.Sin(x)
	}
}
