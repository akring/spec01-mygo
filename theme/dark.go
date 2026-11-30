package theme

import "github.com/egoist/mygo/ui"

// Appearance picks between the skin's light and dark bodies.
type Appearance int

const (
	// System follows the system's appearance, the default.
	System Appearance = iota
	// Light is the kit's light molded panel.
	Light
	// Dark is the same device in its black edition: a graphite body, gray
	// keys, and the screens and holes black as they are in the light.
	Dark
)

// gray is a faintly warm gray of OKLCH lightness l.
func gray(l float32) ui.Color { return ui.Oklch(l, 0.003, 100) }

// NewDark returns the skin's tokens for a key color on the dark body. The
// body is graphite rather than black, for the holes and screens to stay
// darker than it: hole 0.14, well 0.21, paper 0.26, card 0.30, key 0.38.
func NewDark(key KeyColor) *Tokens {
	t := New(key)
	t.Dark = true

	t.Paper = gray(0.26)
	t.Panel = gray(0.32)
	t.PanelHi = gray(0.35)
	t.Card = gray(0.30)
	t.Line = gray(0.43)
	t.Hair = gray(0.40)
	t.Ink = gray(0.93)
	t.Dim = gray(0.70)
	t.Label = gray(0.87)

	t.LightKey = gray(0.40)
	t.LightKeyTop = gray(0.375)
	t.LightKeyFoot = gray(0.36)
	t.LightEdge = gray(0.19)
	t.Shade = ui.RGB(0, 0, 0)

	t.Well = gray(0.21)
	t.WellDark = gray(0.19)
	t.LED = gray(0.40)
	t.KeyLED = gray(0.24)

	// An LCD reflects: in a dark room it is the same glass, dimmer.
	t.LCDTop = ui.RGB(116, 118, 111)
	t.LCDMid = ui.RGB(134, 136, 128)
	t.LCDFoot = ui.RGB(129, 131, 123)
	t.LCDPrint = ui.RGB(10, 10, 9)

	t.deriveKey()
	return t
}

// Pick returns light on the light body and dark on the dark one.
func (t *Tokens) Pick(light, dark ui.Color) ui.Color {
	if t.Dark {
		return dark
	}
	return light
}

// Gray returns light on the light body, and on the dark one a gray of OKLCH
// lightness l.
func (t *Tokens) Gray(light ui.Color, l float32) ui.Color {
	if t.Dark {
		return gray(l)
	}
	return light
}

// Emboss is the light caught by an edge set into the body, as under a hole
// or a printed rule: white at alpha a, and much less on the dark body.
func (t *Tokens) Emboss(a float32) ui.Color {
	if t.Dark {
		a *= 0.09
	}
	return ui.RGBA(255, 255, 255, a)
}

// Rim is the light along the top edge of a raised part, as Emboss.
func (t *Tokens) Rim(a float32) ui.Color {
	if t.Dark {
		a *= 0.15
	}
	return ui.RGBA(255, 255, 255, a)
}

// Cast is a black shadow on the body at alpha a, deeper on the dark body,
// where a faint one wouldn't show.
func (t *Tokens) Cast(a float32) ui.Color {
	if t.Dark {
		a = min(0.75, a*2.5)
	}
	return ui.RGBA(0, 0, 0, a)
}

// ShadeAt is the warm shadow at alpha a, deepened as Cast.
func (t *Tokens) ShadeAt(a float32) ui.Color {
	if t.Dark {
		a = min(0.75, a*2.5)
	}
	return t.Shade.Alpha(a)
}

// onDark is the key color as it is made for the dark body. A key too dark to
// stand out turns off-white when it is a gray, as the kit's black, staying
// the strongest key on the body; a colored one is lifted.
func (k KeyColor) onDark() KeyColor {
	switch {
	case k.C < 0.04 && k.L < 0.5:
		k.L = 0.92
	case k.L < 0.5:
		k.L = 0.5
	}
	return k
}

// deriveDarkKey works out the key color's roles on the dark body.
func (t *Tokens) deriveDarkKey(glow float32) {
	l, c, h := t.face.L, t.face.C, t.face.H
	t.KeyInk = ui.Oklch(max(l, 0.72), c, h)
	t.KeyLamp = ui.Oklch(max(l, glow), c, h)
	t.Highlight = ui.Transparent
	// The LCD is still a light thing, and dimmer: its ink is darker yet.
	if k := t.Key; k.L > 0.68 {
		t.LCDInk = ui.Oklch(0.18, 0.01, h)
	} else {
		t.LCDInk = ui.Oklch(min(k.L, 0.33), k.C, k.H)
	}
}
