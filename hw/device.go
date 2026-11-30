package hw

import (
	"strings"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// DeviceProps name a Device on its maker's plate.
type DeviceProps struct {
	// Model and Name are printed on the plate, as "TM-1" and "Timer".
	Model, Name string
	// Off leaves the power LED unlit.
	Off bool
	// Width is the body's width; 400 when 0.
	Width float32
	// NoPlate leaves the plate out, for a device that places its own with
	// DevicePlate.
	NoPlate bool
}

// Device is a molded device body: off-white with a lit top edge and a side
// wall showing at its foot, the maker's plate with a power LED at its top,
// and body built under it, as the kit's demo instruments are.
func Device(c *ui.Context, p DeviceProps, body func()) ui.Element {
	tk := theme.TokensOf(c)
	if p.Width <= 0 {
		p.Width = 400
	}
	return ui.Column(c).Width(p.Width).Gap(14).Padding(14, 16, 18, 16).Radius(16).Role(ui.RoleGroup).Label(p.Name).
		LinearGradient(ui.LinearGradient{Angle: 180, From: tk.Gray(ui.Hex("#f5f5f2"), 0.345), To: tk.Gray(ui.Hex("#ecece8"), 0.305)}).
		InsetShadow(0, 1, 0, 0, tk.Rim(1)).
		InsetShadow(0, -1, 0, 0, tk.Cast(0.05)).
		Shadow(0, 0, 0, 1, shade(tk, 0.13)).
		Shadow(0, 3, 0, 0, tk.Gray(ui.Hex("#d7d7d2"), 0.18)).
		Shadow(0, 3, 0, 1, shade(tk, 0.12)).
		Shadow(1, 5, 3, 0, shade(tk, 0.1)).
		Shadow(3, 10, 10, 0, shade(tk, 0.1)).
		Shadow(8, 22, 28, -6, shade(tk, 0.16)).
		Children(func() {
			if !p.NoPlate {
				DevicePlate(c, p.Model, p.Name, !p.Off)
			}
			body()
		})
}

// DevicePlate is a device's maker's plate: its power LED, model and name.
func DevicePlate(c *ui.Context, model, name string, on bool) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Row(c).Gap(10).Padding(0, 2).AlignItems(ui.Center).Children(func() {
		lamp(c, tk, on, tk.KeyLamp)
		ui.Text(c, strings.ToUpper(model)).FontSize(18).FontWeight(200).LetterSpacing(0.72).SingleLine()
		printed(ui.Text(c, strings.ToUpper(name)), 10).TextColor(tk.Dim)
	})
}

// DeviceSection is a group of controls on a Device with its name printed
// above it.
func DeviceSection(c *ui.Context, title string, body func()) ui.Element {
	return ui.Column(c).Gap(12).Children(func() {
		printed(ui.Text(c, strings.ToUpper(title)), 7).TextColor(theme.TokensOf(c).Gray(ui.Hex("#8f8e89"), 0.68))
		body()
	})
}
