package hw

import (
	"strings"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// Tabs chooses one of labels into selected: a row of light keys set in a
// dark well, the chosen key pushed down flush with it and its lamp lit, each
// key's name printed under the well. panel builds the chosen tab's page,
// below.
func Tabs(c *ui.Context, labels []string, selected *int, panel func(i int)) ui.Element {
	tk := theme.TokensOf(c)
	n := len(labels)
	var list ui.Element
	ui.Column(c).FillWidth().Gap(18).Children(func() {
		parts := ui.TabsBase(c, selected, n)
		list = parts.List
		list.Row().FillWidth().Height(57).Padding(4, 4, 0, 4).Gap(3).Children(func() {
			// The well the keys sit in.
			ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(38).Radius(7).
				LinearGradient(ui.LinearGradient{Angle: 180, From: tk.Gray(ui.RGB(28, 28, 27), 0.13), To: tk.Gray(ui.RGB(43, 43, 42), 0.18)}).
				InsetShadow(0, 2, 3, 0, ui.RGBA(0, 0, 0, 0.45)).
				Shadow(0, 1, 0, 0, tk.Emboss(1)).ZIndex(-1)

			for i, name := range labels {
				chosen := i == *selected
				tab := parts.Tab(i)
				if tab.Clicked() && !chosen {
					tick()
				}
				tab.Column().Grow(1).Basis(0).AlignItems(ui.Center).Gap(14).
					Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace)
				tab.Children(func() {
					rise := float32(6)
					if chosen {
						rise = 0
					} else if keyDown(c, tab) {
						rise = 2
					}
					rise = tab.AnimateTo("rise", rise, detentIn(120e6))

					radii := []float32{4}
					switch {
					case n == 1:
					case i == 0:
						radii = []float32{5, 4, 4, 5}
					case i == n-1:
						radii = []float32{4, 5, 5, 4}
					}
					face := tk.Gray(ui.RGB(245, 245, 243), 0.39)
					if chosen {
						face = tk.Gray(ui.RGB(231, 231, 228), 0.32)
					}
					cap := ui.Box(c).FillWidth().Height(30).Radius(radii...).Translate(0, -rise).Center().
						Background(face).
						InsetShadow(0, 1, 0, 0, tk.Rim(0.8)).
						InsetShadow(0, -1, 0, 0, tk.Cast(0.05))
					if rise > 0 {
						k := rise / 6
						cap.Shadow(0, rise, 0, 0, tk.Gray(ui.RGB(214, 214, 210), 0.36)).
							Shadow(0, rise*1.1, 3*k, 0, tk.Cast(0.125*k)).
							Shadow(0, rise*1.3, 8.4*k, -2.4*k, tk.Cast(0.09*k))
					}
					cap.Children(func() {
						// The lamp across the cap.
						l := ui.Box(c).Size(10, 1)
						if chosen {
							l.Background(tk.KeyLamp).
								Shadow(0, 0, 1.5, 0, tk.KeyLamp.Alpha(0.9)).
								Shadow(0, 0, 4, 0, tk.KeyLamp.Alpha(0.45))
						} else {
							l.Background(tk.Gray(ui.RGB(196, 196, 192), 0.55))
						}
					})
					t := printed(ui.Text(c, strings.ToUpper(name)), 8).LetterSpacing(0.8)
					if chosen {
						t.TextColor(tk.Ink)
					} else {
						t.TextColor(tk.Dim)
					}
				})
			}
		})
		if panel != nil {
			ui.Column(c).FillWidth().Padding(2, 2, 0, 2).TextColor(tk.Gray(ui.RGB(111, 110, 105), 0.76)).FontSize(13).
				Children(func() { panel(*selected) })
		}
	})
	return list
}
