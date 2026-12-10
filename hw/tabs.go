package hw

import (
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tabs chooses one of labels into selected: a row of light keys set in a
// dark well, the chosen key pushed down flush with it and its lamp lit, each
// key's name printed under the well. panel builds the chosen tab's page,
// below.
func Tabs(labels []string, selected *ui.Signal[int], panel func(i int)) ui.Element {
	n := len(labels)
	var list ui.Element
	ui.Column().Style(s.Width(s.Fill), s.Gap(18)).Children(func() {
		parts := ui.TabsBase(selected)
		list = parts.List
		watchInt(selected.Get, tick)

		list.Style(
			s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(57),
			s.Padding(4, 4, 0, 4), s.Gap(3),
		).Children(func() {
			// The well the keys sit in.
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
				s.Height(38), s.Radius(7), s.ZIndex(-1),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						ui.GradientFill(ui.LinearGradient{
							Angle: 180,
							From:  tk.Gray(s.RGB(28, 28, 27), 0.13),
							To:    tk.Gray(s.RGB(43, 43, 42), 0.18),
						}),
						s.Shadow(
							inSh(0, 2, 3, 0, s.RGBA(0, 0, 0, 0.45)),
							sh(0, 1, 0, 0, tk.Emboss(1)),
						),
					)
				}),
			)

			for i, name := range labels {
				i, name := i, name
				chosen := func() bool { return selected.Get() == i }
				tab := parts.Tab()
				down := keyDown(tab)

				rise := ui.AnimateTo(func() float32 {
					if chosen() {
						return 0
					}
					if down.Get() {
						return 2
					}
					return 6
				}, detentIn(120e6))

				var radiusAttr s.Attr
				switch {
				case n == 1:
					radiusAttr = s.Radius(4)
				case i == 0:
					radiusAttr = s.Radius(5, 4, 4, 5)
				case i == n-1:
					radiusAttr = s.Radius(4, 5, 5, 4)
				default:
					radiusAttr = s.Radius(4)
				}

				tab.FocusRingColor(s.Palette.Focus).Style(
					s.Direction(s.Vertical), s.Grow(1), s.Basis(0),
					s.Align(s.Center), s.Justify(s.Start), s.Gap(14),
					s.Cursor(s.CursorPointer),
				).Children(func() {
					ui.Box().Style(
						s.Width(s.Fill), s.Height(30), radiusAttr,
						s.Align(s.Center), s.Justify(s.Center),
						s.Dynamic(func() s.Attr {
							tk := theme.TokensOf()
							r := rise.Get()
							face := tk.Gray(s.RGB(245, 245, 243), 0.39)
							if chosen() {
								face = tk.Gray(s.RGB(231, 231, 228), 0.32)
							}
							shadows := []s.BoxShadow{
								inSh(0, 1, 0, 0, tk.Rim(0.8)),
								inSh(0, -1, 0, 0, tk.Cast(0.05)),
							}
							if r > 0 {
								k := r / 6
								shadows = append(shadows,
									sh(0, r, 0, 0, tk.Gray(s.RGB(214, 214, 210), 0.36)),
									sh(0, r*1.1, 3*k, 0, tk.Cast(0.125*k)),
									sh(0, r*1.3, 8.4*k, -2.4*k, tk.Cast(0.09*k)),
								)
							}
							return s.Of(s.Y(-r), s.Background(face), s.Shadow(shadows))
						}),
					).Children(func() {
						// The lamp across the cap.
						ui.Box().Style(
							s.Width(10), s.Height(1),
							s.Dynamic(func() s.Attr {
								tk := theme.TokensOf()
								if chosen() {
									return s.Of(
										s.Background(tk.KeyLamp),
										s.Shadow(
											sh(0, 0, 1.5, 0, tk.KeyLamp.Alpha(0.9)),
											sh(0, 0, 4, 0, tk.KeyLamp.Alpha(0.45)),
										),
									)
								}
								return s.Of(
									s.Background(tk.Gray(s.RGB(196, 196, 192), 0.55)),
									s.Shadow(s.BoxShadow{}),
								)
							}),
						)
					})
					upperText(name).Style(
						printedAttr(8), s.LetterSpacing(0.8),
						s.TextColor(func() s.Color {
							tk := theme.TokensOf()
							if chosen() {
								return tk.Ink
							}
							return tk.Dim
						}),
					)
				})
			}
		})
		if panel != nil {
			ui.Column().Style(
				s.Width(s.Fill), s.Padding(2, 2, 0, 2), s.FontSize(13),
				s.TextColor(func() s.Color {
					return theme.TokensOf().Gray(s.RGB(111, 110, 105), 0.76)
				}),
			).Children(func() {
				ui.DynamicOn(selected.Get, panel)
			})
		}
	})
	return list
}
