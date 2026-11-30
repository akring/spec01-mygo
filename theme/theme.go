// Package theme holds the tokens of the SPEC-01 hardware skin, a light
// molded panel with keys standing in their holes, LCDs and LEDs, after
// Shu Ding's SPEC-01 kit (https://github.com/shuding/spec-01), for MyGo's
// native UI.
//
// Apply sets a window's theme from them, so MyGo's own widgets take the
// paper, the ink and the key color too; the components of package hw draw
// with the Tokens that TokensOf returns.
package theme

import (
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
)

// Family is the font family the skin prints in. RegisterFonts adds it.
const Family = "IBM Plex Mono"

// KeyColor is the skin's one color, as an OKLCH lightness, chroma and hue:
// the primary key, whatever is chosen, lit lamps and glowing segments. The
// zero KeyColor is the kit's default, a black key.
type KeyColor struct{ L, C, H float32 }

// Black is the kit's default key color.
var Black = KeyColor{L: 0.24}

// OrangeRed is the orange-red the kit's documentation suggests.
var OrangeRed = KeyColor{L: 0.64, C: 0.31, H: 48}

// Tokens are the colors and metrics the skin draws with.
type Tokens struct {
	Key KeyColor
	// Dark is set on the tokens of the dark body.
	Dark bool

	// face is Key as the body shows it.
	face KeyColor

	// The panel.
	Paper   ui.Color // the page behind everything
	Panel   ui.Color // a raised panel
	PanelHi ui.Color // a lighter panel, as a tab's page
	Card    ui.Color // a card's face
	Line    ui.Color // printed hairlines
	Hair    ui.Color // separators
	Ink     ui.Color // text
	Dim     ui.Color // secondary text, unlit print
	Label   ui.Color // text on a badge

	// Keys.
	LightKey     ui.Color // a light key's face at its foot
	LightKeyTop  ui.Color // a light key's face at its top
	LightKeyFoot ui.Color // a light key's lit foot
	LightEdge    ui.Color // the wall under a light key
	Charcoal     ui.Color // a dark key
	CharcoalEdge ui.Color // the wall under a dark key
	Shade        ui.Color // the warm shadow keys and cards cast (alpha 1)

	// Wells: recessed tracks that switches and segments sit in.
	Well     ui.Color
	WellDark ui.Color // a switch's track when on is the key color; this is off
	LED      ui.Color // an unlit LED
	KeyLED   ui.Color // an unlit LED on a light key

	// Screens.
	Glass     ui.Color // black glass: fields and displays
	GlassEdge ui.Color
	GlassText ui.Color
	LCDTop    ui.Color // a gray reflective LCD, top to bottom
	LCDMid    ui.Color
	LCDFoot   ui.Color
	LCDPrint  ui.Color
	LCDInk    ui.Color // what is chosen on an LCD, in the key color

	// Status colors, for badges and alerts.
	Info    ui.Color
	Success ui.Color
	Danger  ui.Color

	// The key color in its roles, worked out from Key by New.
	KeyFace   ui.Color // the key color itself
	KeyEdge   ui.Color // the wall under a key of the key color
	KeyInk    ui.Color // text and thin marks on light panels
	KeyLamp   ui.Color // a lit lamp on a light panel
	KeyCap    ui.Color // a fill carrying a small white legend
	KeyGlow   ui.Color // lit things on dark screens
	OnKey     ui.Color // text on a key of the key color
	Highlight ui.Color // behind text on a very light key, else transparent

	// Metrics.
	// Radii are those of the kit's round corners: MyGo draws continuous
	// corners on macOS, as the kit's squircles, which it doubles.
	FontSize    float32 // body text
	LabelSize   float32 // printed labels
	KeyRadius   float32 // keys
	CardRadius  float32 // cards
	FieldRadius float32 // fields and wells
}

// New returns the skin's tokens for a key color on the light body.
func New(key KeyColor) *Tokens {
	if key == (KeyColor{}) {
		key = Black
	}
	t := &Tokens{
		Key: key,

		Paper:   ui.RGB(238, 238, 236),
		Panel:   ui.Hex("#d9d9d6"),
		PanelHi: ui.Hex("#e3e3e0"),
		Card:    ui.RGB(251, 251, 250),
		Line:    ui.Hex("#b4b4b0"),
		Hair:    ui.RGB(200, 200, 194),
		Ink:     ui.RGB(29, 29, 28),
		Dim:     ui.RGB(143, 141, 135),
		Label:   ui.RGB(58, 58, 55),

		LightKey:     ui.RGB(236, 236, 233),
		LightKeyTop:  ui.RGB(239, 239, 236),
		LightKeyFoot: ui.RGB(253, 253, 252),
		LightEdge:    ui.RGB(220, 220, 216),
		Charcoal:     ui.Hex("#2a2a29"),
		CharcoalEdge: ui.Hex("#0f0f0f"),
		Shade:        ui.RGB(83, 80, 70),

		Well:     ui.RGB(236, 236, 234),
		WellDark: ui.RGB(226, 226, 224),
		LED:      ui.RGB(207, 205, 199),
		KeyLED:   ui.RGB(207, 205, 199),

		Glass:     ui.RGB(11, 11, 10),
		GlassEdge: ui.RGB(34, 33, 31),
		GlassText: ui.RGB(244, 244, 240),
		LCDTop:    ui.RGB(182, 183, 177),
		LCDMid:    ui.RGB(200, 201, 195),
		LCDFoot:   ui.RGB(194, 195, 189),
		LCDPrint:  ui.RGB(20, 20, 19),

		Info:    ui.Oklch(0.64, 0.2, 258),
		Success: ui.Oklch(0.72, 0.19, 150),
		Danger:  ui.Oklch(0.65, 0.23, 28),

		FontSize:    12,
		LabelSize:   10,
		KeyRadius:   10,
		CardRadius:  18,
		FieldRadius: 12,
	}
	t.deriveKey()
	return t
}

// deriveKey works out the key color's roles, as the kit's tokens.css does
// with relative color syntax.
func (t *Tokens) deriveKey() {
	t.face = t.Key
	if t.Dark {
		t.face = t.Key.onDark()
	}
	k := t.face
	l, c, h := k.L, k.C, k.H
	light := l > 0.68 // a key too light to darken into a readable ink

	t.KeyFace = ui.Oklch(l, c, h)
	t.KeyEdge = t.KeyFace.MixOklab(ui.RGB(0, 0, 0), 0.3)
	if light {
		t.KeyInk = ui.Oklch(0.22, 0.01, h)
		t.Highlight = t.KeyFace
	} else {
		t.KeyInk = ui.Oklch(min(l, 0.62), c, h)
		t.Highlight = ui.Transparent
	}
	if l > 0.8 {
		t.KeyCap = t.KeyFace
		t.OnKey = ui.Oklch(0.18, 0, 0)
	} else {
		t.KeyCap = ui.Oklch(min(l, 0.55), c, h)
		t.OnKey = ui.RGB(255, 255, 255)
	}
	t.KeyLamp = ui.Oklch(min(l, 0.86), c, h)
	glow := float32(0.95 - 0.23*math.Max(0, math.Min(1, float64(c*20))))
	t.KeyGlow = ui.Oklch(max(l, glow), c, h)
	t.LCDInk = t.KeyInk
	if t.Dark {
		t.deriveDarkKey(glow)
	}
}

// KeyShade returns the key color moved by dl in lightness, as the kit
// shades a key's face from foot to top.
func (t *Tokens) KeyShade(dl float32) ui.Color {
	return ui.Oklch(max(0, min(1, t.face.L+dl)), t.face.C, t.face.H)
}

// Theme returns a MyGo theme of the tokens, for MyGo's own widgets and the
// window's background and text.
func (t *Tokens) Theme() *ui.Theme {
	th := *ui.LightTheme()
	if t.Dark {
		th = *ui.DarkTheme()
	}
	th.Dark = t.Dark
	th.Background = t.Paper
	th.Surface = t.Well
	th.SurfaceHover = t.LightKey
	th.SurfacePressed = t.Panel
	th.Border = t.Hair
	th.Text = t.Ink
	th.TextMuted = t.Dim
	th.Accent = t.KeyFace
	th.AccentHover = t.KeyShade(0.04)
	th.AccentPressed = t.KeyShade(-0.03)
	th.AccentText = t.OnKey
	th.InactiveAccent = t.KeyFace
	th.Danger = t.Danger
	th.Success = t.Success
	th.Selection = t.KeyFace.Alpha(0.22)
	th.Focus = t.KeyFace
	th.FocusRingWidth = 2
	th.FocusRingOffset = 3
	th.Inverse = t.Glass
	th.InverseText = t.GlassText
	th.Radius = t.KeyRadius
	th.FontSize = t.FontSize
	th.Font = Family
	return &th
}

var configs sync.Map // *ui.Theme -> *Tokens

// Config is a skin of one key color, on the light body and the dark one.
// Make it once and apply it at the top of each view.
type Config struct {
	light, dark skin
	appearance  Appearance
}

type skin struct {
	tokens *Tokens
	theme  *ui.Theme
}

func newSkin(tk *Tokens) skin {
	s := skin{tk, tk.Theme()}
	configs.Store(s.theme, tk)
	return s
}

// NewConfig makes the Config of a key color, registering the skin's font. It
// follows the system's appearance: see SetAppearance.
func NewConfig(key KeyColor) *Config {
	RegisterFonts()
	return &Config{light: newSkin(New(key)), dark: newSkin(NewDark(key))}
}

// SetAppearance makes the skin light or dark whatever the system's
// appearance, or follow it again (System). Call it from the main thread, as
// in a view.
func (cfg *Config) SetAppearance(a Appearance) { cfg.appearance = a }

// Appearance returns what SetAppearance set.
func (cfg *Config) Appearance() Appearance { return cfg.appearance }

func (cfg *Config) skin(dark bool) skin {
	switch cfg.appearance {
	case Light:
		dark = false
	case Dark:
		dark = true
	}
	if dark {
		return cfg.dark
	}
	return cfg.light
}

// Apply makes the window use the skin: its paper, ink, font and key color,
// light or dark.
func (cfg *Config) Apply(c *ui.Context) { c.SetTheme(cfg.skin(c.Theme().Dark).theme) }

// Theme returns the Config's MyGo theme, for ui.Themed: the light one unless
// SetAppearance made it Dark.
func (cfg *Config) Theme() *ui.Theme { return cfg.skin(false).theme }

// DarkTheme returns the Config's dark MyGo theme, for ui.Themed.
func (cfg *Config) DarkTheme() *ui.Theme { return cfg.dark.theme }

// Tokens returns the tokens of Theme.
func (cfg *Config) Tokens() *Tokens { return cfg.skin(false).tokens }

var defaultConfig = sync.OnceValue(func() *Config { return NewConfig(Black) })

// Default returns the Config of the kit's default black key.
func Default() *Config { return defaultConfig() }

// Apply makes the window use the skin with the default black key.
func Apply(c *ui.Context) { Default().Apply(c) }

// TokensOf returns the tokens of the theme the widgets being built take: the
// Config that made it, or the default skin's for any other theme.
func TokensOf(c *ui.Context) *Tokens {
	if tk, ok := configs.Load(c.Theme()); ok {
		return tk.(*Tokens)
	}
	return Default().skin(c.Theme().Dark).tokens
}
