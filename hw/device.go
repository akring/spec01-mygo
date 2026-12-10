package hw

import (
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeviceProps name a Device on its maker's plate.
type DeviceProps struct {
	// Model and Name are printed on the plate, as "TM-1" and "Timer".
	Model, Name string
	// Off leaves the power LED unlit.
	Off bool
	// OffFunc, when set, dynamically determines whether the power LED is off.
	OffFunc func() bool
	// Width is the body's width; 400 when 0.
	Width float32
	// NoPlate leaves the plate out, for a device that places its own with
	// DevicePlate.
	NoPlate bool
}

// Device is a molded device body: off-white with a lit top edge and a side
// wall showing at its foot, the maker's plate with a power LED at its top,
// and body built under it, as the kit's demo instruments are.
func Device(p DeviceProps, body func()) ui.Element {
	if p.Width <= 0 {
		p.Width = 400
	}
	onFn := func() bool {
		if p.OffFunc != nil {
			return !p.OffFunc()
		}
		return !p.Off
	}
	return ui.Column().Role(ui.RoleGroup).Label(p.Name).Style(
		s.Width(p.Width), s.Gap(14), s.Padding(14, 16, 18, 16), s.Radius(16),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				ui.GradientFill(ui.LinearGradient{
					Angle: 180,
					From:  tk.Gray(s.Hex("#f5f5f2"), 0.345),
					To:    tk.Gray(s.Hex("#ecece8"), 0.305),
				}),
				s.Shadow(
					inSh(0, 1, 0, 0, tk.Rim(1)),
					inSh(0, -1, 0, 0, tk.Cast(0.05)),
					sh(0, 0, 0, 1, shade(tk, 0.13)),
					sh(0, 3, 0, 0, tk.Gray(s.Hex("#d7d7d2"), 0.18)),
					sh(0, 3, 0, 1, shade(tk, 0.12)),
					sh(1, 5, 3, 0, shade(tk, 0.1)),
					sh(3, 10, 10, 0, shade(tk, 0.1)),
					sh(8, 22, 28, -6, shade(tk, 0.16)),
				),
			)
		}),
	).Children(func() {
		if !p.NoPlate {
			DevicePlate(p.Model, p.Name, onFn)
		}
		body()
	})
}

// DevicePlate is a device's maker's plate: its power LED, model and name.
func DevicePlate[V ui.BoolValue](model, name string, on V) ui.Element {
	onFn := readBool(on)
	return ui.Row().Style(s.Gap(10), s.Padding(0, 2), s.Align(s.Center)).Children(func() {
		lamp(onFn, func(tk *theme.Tokens) s.Color { return tk.KeyLamp })
		upperText(model).Style(s.FontSize(18), s.FontWeight(s.Weight(200)), s.LetterSpacing(0.72), s.SingleLine(true))
		upperText(name).Style(printedAttr(10), s.TextColor(s.Palette.TextMuted))
	})
}

// DeviceSection is a group of controls on a Device with its name printed
// above it.
func DeviceSection(title string, body func()) ui.Element {
	return ui.Column().Style(s.Gap(12)).Children(func() {
		upperText(title).Style(
			printedAttr(7),
			s.TextColor(func() s.Color {
				return theme.TokensOf().Gray(s.Hex("#8f8e89"), 0.68)
			}),
		)
		body()
	})
}
