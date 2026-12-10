package hw

import (
	"strings"
	"time"

	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// floatShadowList returns the soft layered shadows of what floats over the panel.
func floatShadowList(tk *theme.Tokens, a float32) []s.BoxShadow {
	out := make([]s.BoxShadow, 0, 6)
	for _, sz := range []float32{1, 2, 4, 8} {
		out = append(out, sh(sz/2, sz, sz, 0, shade(tk, a)))
	}
	return append(out, sh(8, 16, 16, 0, shade(tk, a*0.9)), sh(0, 24, 48, -12, shade(tk, a*2)))
}

// lcdPlateAttr returns the gray LCD set in a light bezel ring that the kit's
// menus, toasts and cards float on.
func lcdPlateAttr(tk *theme.Tokens, ring float32) s.Attr {
	var shadows []s.BoxShadow
	if tk.Dark {
		// Later shadows paint over earlier ones, and these are deep enough
		// to black out the ring.
		shadows = append(shadows, floatShadowList(tk, 0.07)...)
	}
	shadows = append(shadows,
		inSh(0, 1, 3, 0, s.RGBA(0, 0, 0, 0.22)),
		inSh(0, 0, 0, 0.5, s.RGBA(0, 0, 0, 0.15)),
		sh(0, 0, 0, ring, tk.Gray(s.RGB(242, 242, 240), 0.36)),
		sh(0, 0.5, 0, ring+1, tk.Gray(s.RGB(221, 221, 221), 0.40)),
		sh(0, 0, 0, ring+1.5, tk.Cast(0.055)),
	)
	if !tk.Dark {
		shadows = append(shadows, floatShadowList(tk, 0.07)...)
	}
	return s.Of(
		ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: tk.LCDTop, At: 0}, {Color: tk.LCDMid, At: 0.35}, {Color: tk.LCDFoot, At: 1},
		}}),
		s.Shadow(shadows),
		s.TextColor(tk.LCDPrint),
	)
}

// darkScreenAttr returns the black glass of the kit's screen modules.
func darkScreenAttr(tk *theme.Tokens) s.Attr {
	return s.Of(
		s.BorderWidth(2), s.BorderColor(tk.Gray(s.RGB(26, 25, 24), 0.11)),
		ui.GradientFill(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0}, Stops: []ui.GradientStop{
			{Color: tk.Gray(s.RGB(18, 18, 17), 0.14), At: 0.5},
			{Color: tk.Gray(s.RGB(28, 28, 27), 0.165), At: 0.8},
			{Color: tk.Gray(s.RGB(38, 38, 36), 0.195), At: 1},
		}}),
		s.Shadow(
			inSh(0, 0, 0, 1, s.RGBA(255, 255, 255, 0.04)),
			inSh(0, 0, 14, 2, s.RGBA(255, 255, 255, 0.05)),
			inSh(0, -1, 0, 0, s.RGBA(0, 0, 0, 0.54)),
			sh(0, 1, 0, 0, tk.Emboss(1)),
		),
		s.TextColor(s.RGB(242, 242, 238)),
	)
}

// bezelAttr returns the light molded body of a screen module.
func bezelAttr(tk *theme.Tokens) s.Attr {
	shadows := []s.BoxShadow{
		inSh(0, 1, 0, 0, tk.Rim(1)),
		inSh(0, -2, 0, 0, tk.Cast(0.055)),
		sh(0, 0, 0, 1, shade(tk, 0.11)),
	}
	shadows = append(shadows, floatShadowList(tk, 0.09)...)
	return s.Of(
		s.Radius(16),
		ui.GradientFill(ui.LinearGradient{
			Angle: 180,
			From:  tk.Gray(s.RGB(241, 240, 237), 0.37),
			To:    tk.Gray(s.RGB(228, 227, 223), 0.31),
		}),
		s.Shadow(shadows),
	)
}

// DialogProps fill in a Dialog.
type DialogProps struct {
	Title, Description string
	// Confirm and Cancel label the keys; "OK" and "Cancel" when empty.
	Confirm, Cancel string
	// Danger makes the confirm key red, for what can't be undone.
	Danger bool
	// Body, when set, is built on the screen under the description.
	Body func()
	// OnConfirm and OnCancel run when confirmed or canceled.
	OnConfirm, OnCancel func()
}

// DialogPanel builds a dialog's module where it stands: a black screen
// with the title, a lamp and the description in a light bezel, and the
// cancel and confirm keys under it.
func DialogPanel(p DialogProps) ui.Element {
	if p.Confirm == "" {
		p.Confirm = "OK"
	}
	if p.Cancel == "" {
		p.Cancel = "Cancel"
	}
	return ui.Column().Style(
		s.Width(s.Fill), s.Padding(12, 12, 14, 12),
		s.Dynamic(func() s.Attr { return bezelAttr(theme.TokensOf()) }),
	).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.Radius(9), s.Padding(18, 20, 20, 20), s.Gap(10),
			s.Dynamic(func() s.Attr { return darkScreenAttr(theme.TokensOf()) }),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
				upperText(p.Title).Role(ui.RoleHeading).Style(
					s.FontSize(15), s.LetterSpacing(1.2), s.Grow(1),
					ui.TextShadow(0, 0, 8, s.RGBA(255, 255, 255, 0.3)),
				)
				ui.Box().Style(
					s.Width(6), s.Height(6), s.Margin(5, 0, 0, 0), s.Radius(999),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						return s.Of(s.Background(tk.KeyGlow), s.Shadow(sh(0, 0, 6, 0, tk.KeyGlow.Alpha(0.7))))
					}),
				)
			})
			if p.Description != "" {
				ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.End)).Children(func() {
					ui.Text(p.Description).Style(
						s.TextColor(s.RGBA(242, 242, 238, 0.58)), s.Shrink(1),
						ui.TextShadow(0, 0, 6, s.RGBA(255, 255, 255, 0.15)),
					)
					blink := ui.Loop(1100*time.Millisecond, ui.Linear)
					ui.Box().Style(
						s.Width(7.2), s.Height(13.2), s.Background(s.RGB(242, 242, 238)),
						s.Opacity(func() float32 {
							if blink.Get() > 0.5 {
								return 0
							}
							return 1
						}),
					)
				})
			}
			if p.Body != nil {
				p.Body()
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Margin(14, 0, 0, 0)).Children(func() {
			cancel := Button(p.Cancel, ButtonProps{}).Style(s.Grow(1), s.Basis(0))
			if p.OnCancel != nil {
				cancel.OnClick(p.OnCancel)
			}
			tone := Primary
			if p.Danger {
				tone = Danger
			}
			confirm := Button(p.Confirm, ButtonProps{Tone: tone}).Style(s.Grow(1), s.Basis(0))
			if p.OnConfirm != nil {
				confirm.OnClick(p.OnConfirm)
			}
		})
	})
}

// Dialog shows DialogPanel over the window while open is true, on a frosted
// backdrop; a click outside or Escape cancels. Either key closes it.
func Dialog(open *ui.Signal[bool], p DialogProps) {
	openFeel(open)
	var answered bool
	ui.Watch(open.Get, func(now, prev bool) {
		if now {
			answered = false
			return
		}
		if prev && !answered && p.OnCancel != nil {
			p.OnCancel()
		}
	})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Blur(0).Style(
			s.Background(func() s.Color {
				return theme.TokensOf().Pick(s.RGBA(239, 239, 235, 0.7), s.RGBA(10, 10, 9, 0.6))
			}),
		)
		dp := p
		dp.OnCancel = func() {
			answered = true
			open.Set(false)
			if p.OnCancel != nil {
				p.OnCancel()
			}
		}
		dp.OnConfirm = func() {
			answered = true
			open.Set(false)
			if p.OnConfirm != nil {
				p.OnConfirm()
			}
		}
		panel.Style(s.Width(360)).Children(func() {
			DialogPanel(dp)
		})
	})
}

// PopoverProps fill in a Popover.
type PopoverProps struct {
	Title, Description string
	// Body, when set, is built under the description.
	Body func()
	// Actions, when set, are built at the foot, as keys.
	Actions func()
}

// PopoverPanel builds a popover's plate where it stands: a gray LCD with a
// title and description in a light bezel, with keys at its foot.
func PopoverPanel(p PopoverProps) ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill), s.Padding(16, 16, 14, 18), s.Gap(8), s.Radius(10),
		s.Dynamic(func() s.Attr { return lcdPlateAttr(theme.TokensOf(), 5) }),
	).Children(func() {
		if p.Title != "" {
			upperText(p.Title).Role(ui.RoleHeading).Style(
				s.FontSize(13), s.LetterSpacing(1),
				s.Dynamic(func() s.Attr {
					return ui.TextShadow(0.25, 1, 0, theme.TokensOf().LCDPrint.Alpha(0.14))
				}),
			)
		}
		if p.Description != "" {
			ui.Text(p.Description).Style(
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					return s.Of(
						s.TextColor(tk.LCDPrint.Alpha(0.72)),
						ui.TextShadow(0.25, 1, 0, tk.LCDPrint.Alpha(0.14)),
					)
				}),
			)
		}
		if p.Body != nil {
			p.Body()
		}
		if p.Actions != nil {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Justify(s.End), s.Margin(6, 0, 0, 0)).Children(p.Actions)
		}
	})
}

// Popover opens PopoverPanel from anchor while open is true; a press outside
// or Escape closes it.
func Popover(anchor ui.Element, open *ui.Signal[bool], width float32, p PopoverProps) {
	openFeel(open)
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Style(s.Width(width), s.Margin(14, 0, 0, 0)).Children(func() { PopoverPanel(p) })
	})
}

// menuOption styles a row of a menu on a gray LCD: uppercase print, dark
// when highlighted.
func menuOption(e ui.Element, label string, checked *ui.Signal[bool]) {
	e.FocusRing(false).Style(
		s.Height(30), s.Padding(0, 10), s.Gap(10), s.Radius(3),
		s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			if e.Focused() {
				return s.Of(s.Background(tk.LCDPrint), s.TextColor(tk.Pick(s.RGB(198, 199, 193), tk.LCDMid)))
			}
			return s.Of(s.Background(s.Transparent), s.TextColor(tk.LCDPrint))
		}),
	).Children(func() {
		if checked != nil {
			ui.Box().Style(
				s.Width(5), s.Height(5), s.Radius(999),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					col := tk.LCDPrint
					if e.Focused() {
						col = tk.Pick(s.RGB(198, 199, 193), tk.LCDMid)
					}
					if checked.Get() {
						return s.Of(s.Background(col), s.BorderWidth(0))
					}
					return s.Of(s.Background(s.Transparent), s.BorderWidth(1), s.BorderColor(col.Alpha(0.5)))
				}),
			)
		}
		upperText(label).Style(s.FontSize(11), s.FontWeight(s.Medium), s.LetterSpacing(0.9), s.SingleLine(true))
	})
}

// menuPanel styles a menu's popup.
func menuPanel(panel ui.Element, width float32) ui.Element {
	return panel.Style(
		s.MinWidth(width), s.Padding(8), s.Gap(1), s.Radius(10), s.Margin(14, 0, 0, 0),
		s.Dynamic(func() s.Attr { return lcdPlateAttr(theme.TokensOf(), 5) }),
	)
}

// Menu is a round key that opens a menu of items. onChoose, when non-nil,
// is called with the index of the chosen item.
func Menu(label string, items []string, onChoose func(i int)) ui.Element {
	open := ui.NewSignal(false)
	m := ui.MenuBase(open)
	StyleButton(m.Trigger.Label(label), "", ButtonProps{Round: true, Icon: IconMore})
	openFeel(open)
	menuItems(m, items, onChoose)
	return m.Trigger
}

func menuItems(m *ui.MenuParts, items []string, onChoose func(i int)) {
	m.Popup(func(panel ui.Element) {
		menuPanel(panel, 180)
		for i, it := range items {
			i, it := i, it
			e := m.Item()
			menuOption(e, it, nil)
			e.OnClick(func() {
				tick()
				if onChoose != nil {
					onChoose(i)
				}
			})
		}
	})
}

// MenuItem is an item of a Menubar's menu; Checked, when set, makes it a
// check item that toggles it.
type MenuItem struct {
	Label   string
	Checked *ui.Signal[bool]
}

// MenubarMenu is a menu of a Menubar.
type MenubarMenu struct {
	Label string
	Items []MenuItem
}

// Menubar is a row of menus as light keys in a recessed strip, the open
// one pressed down. onChoose, when non-nil, is called with the menu and
// item index chosen.
func Menubar(menus []MenubarMenu, onChoose func(menu, item int)) ui.Element {
	return ui.Row().Role(ui.RoleMenuBar).Style(
		s.Padding(7), s.Gap(5), s.Radius(13),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Shadow(
				inSh(0, 0, 0, 1, tk.Cast(0.12)),
				sh(0, 1, 0, 1, tk.Emboss(0.85)),
			)
		}),
	).Children(func() {
		for i, mn := range menus {
			i, mn := i, mn
			open := ui.NewSignal(false)
			m := ui.MenuBase(open)
			openFeel(open)
			down := keyDown(m.Trigger)
			m.Trigger.FocusRingColor(s.Palette.Focus).Style(
				s.Height(34), s.Padding(0, 14), s.Radius(10),
				s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					if open.Get() || down.Get() {
						return s.Of(
							s.Y(0),
							ui.GradientFill(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
								{Color: tk.Gray(s.RGB(241, 241, 239), 0.34), At: 0},
								{Color: tk.Gray(s.RGB(230, 230, 227), 0.31), At: 0.7},
								{Color: tk.Gray(s.RGB(226, 226, 223), 0.29), At: 1},
							}}),
							s.Shadow(
								inSh(0, 1, 0, 0, tk.Rim(1)),
								sh(0, 0, 0, 0.5, tk.Cast(0.1)),
								sh(0, 0.5, 1.5, 0, tk.Cast(0.125)),
							),
						)
					}
					return s.Of(
						s.Y(-3),
						ui.GradientFill(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
							{Color: tk.Gray(s.RGB(255, 255, 255), 0.36), At: 0},
							{Color: tk.Gray(s.RGB(242, 242, 240), 0.375), At: 0.7},
							{Color: tk.Gray(s.RGB(238, 238, 236), 0.40), At: 1},
						}}),
						s.Shadow(
							inSh(0, 1, 0, 0, tk.Rim(1)),
							sh(0, 0, 0, 0.5, tk.Cast(0.1)),
							sh(0, 3, 0, 0, tk.Gray(s.RGB(214, 214, 210), 0.2)),
							sh(0, 3.5, 1.5, 0, tk.Cast(0.125)),
						),
					)
				}),
			).Children(func() { upperText(mn.Label).Style(printedAttr(9)) })
			m.Popup(func(panel ui.Element) {
				menuPanel(panel, 180)
				for j, it := range mn.Items {
					j, it := j, it
					var e ui.Element
					if it.Checked != nil {
						e = m.CheckItem(it.Checked)
					} else {
						e = m.Item()
					}
					menuOption(e, it.Label, it.Checked)
					e.OnClick(func() {
						tick()
						if onChoose != nil {
							onChoose(i, j)
						}
					})
				}
			})
		}
	})
}

// ContextMenu is an area, dashed like a cut-out, that opens a menu of
// items on a right-click or a long press. onChoose, when non-nil, is called
// with the index of the chosen item.
func ContextMenu(label string, items []string, onChoose func(i int)) ui.Element {
	area := ui.Box().Style(
		s.Width(s.Fill), s.Height(110), s.Radius(6),
		s.Align(s.Center), s.Justify(s.Center),
		s.BorderWidth(1), s.BorderStyle(s.Dashed),
		s.TextColor(s.Palette.TextMuted),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				s.BorderColor(tk.Gray(s.RGB(185, 185, 179), 0.46)),
				s.Shadow(
					inSh(0, 1, 0, 0, tk.Cast(0.03)),
					sh(0, 1, 0, 0, tk.Emboss(0.9)),
				),
			)
		}),
	).Children(func() { ui.Text(label) })
	open := ui.NewSignal(false)
	m := ui.ContextMenuBase(area, open)
	openFeel(open)
	menuItems(m, items, onChoose)
	return area
}

// Tooltip shows label over anchor, as letters lit on a small gray LCD,
// while the pointer rests on it or it has the keyboard focus.
func Tooltip(anchor ui.Element, label string) {
	anchor.Label(label)
	ui.TooltipBase(anchor, label, func(tip ui.Element) {
		tip.Style(
			s.Padding(5, 8, 4, 8), s.Radius(5), s.Margin(0, 0, 12, 0),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(
					ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
						{Color: tk.Pick(s.RGB(185, 186, 180), tk.LCDTop), At: 0},
						{Color: tk.Pick(s.RGB(201, 202, 196), tk.LCDMid), At: 0.4},
						{Color: tk.Pick(s.RGB(196, 197, 191), tk.LCDFoot), At: 1},
					}}),
					s.Shadow(
						inSh(0, 1, 2, 0, s.RGBA(0, 0, 0, 0.22)),
						inSh(0, 0, 0, 0.5, s.RGBA(0, 0, 0, 0.12)),
						sh(0, 0, 0, 3, tk.Gray(s.RGB(242, 242, 240), 0.36)),
						sh(0, 0.5, 0, 4, tk.Gray(s.RGB(221, 221, 221), 0.40)),
						sh(0, 0, 0, 4.5, tk.Cast(0.055)),
						sh(0, 1, 1, 0, shade(tk, 0.11)),
						sh(0, 2, 3, 0, shade(tk, 0.09)),
					),
				)
			}),
		).Children(func() {
			upperText(label).Style(
				s.FontSize(9), s.FontWeight(s.Semibold), s.LetterSpacing(1), s.SingleLine(true),
				s.TextColor(s.RGB(17, 17, 17)),
				ui.TextShadow(0.25, 1, 0, s.RGBA(17, 17, 17, 0.14)),
			)
		})
	})
}

// HoverCard shows card, built on a gray LCD, over anchor while the pointer
// rests on it or it has the keyboard focus.
func HoverCard(anchor ui.Element, width float32, card func()) {
	ui.TooltipBase(anchor, "", func(tip ui.Element) {
		tip.Style(
			s.Width(width), s.Padding(14, 16), s.Radius(10), s.Margin(0, 0, 16, 0),
			s.Dynamic(func() s.Attr { return lcdPlateAttr(theme.TokensOf(), 5) }),
		).Children(card)
	})
}

// ProfileCard is HoverCard's content for a person: initials beside a name
// and a line about them, and a status line under a dashed rule.
func ProfileCard(name, bio, status string) {
	ui.Column().Style(
		s.Width(s.Fill), s.Gap(8),
		s.Dynamic(func() s.Attr {
			return ui.TextShadow(0.25, 1, 0, theme.TokensOf().LCDPrint.Alpha(0.14))
		}),
	).Children(func() {
		ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
			var initials string
			for _, part := range strings.Fields(name) {
				initials += string([]rune(part)[0])
			}
			ui.Text(initials).Style(s.FontSize(30), s.FontWeight(s.Light))
			ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
				upperText(name).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.LetterSpacing(0.9))
				ui.Text(bio).Style(
					s.FontSize(11),
					s.TextColor(func() s.Color { return theme.TokensOf().LCDPrint.Alpha(0.72) }),
				)
			})
		})
		upperText(status).Style(
			s.FontSize(8), s.LetterSpacing(1),
			s.Width(s.Fill), s.Padding(8, 0, 0, 0),
			s.BorderWidth(1, 0, 0, 0), s.BorderStyle(s.Dashed),
			s.Dynamic(func() s.Attr {
				ink := theme.TokensOf().LCDPrint
				return s.Of(s.TextColor(ink.Alpha(0.65)), s.BorderColor(ink.Alpha(0.25)))
			}),
		)
	})
}

// ToastCard builds a toast's plate where it stands: a gray LCD in a light
// ring with its title and description, and a key for its action.
func ToastCard(title, description string, action func()) ui.Element {
	return ui.Row().Style(
		s.Width(340), s.Padding(14, 14, 14, 18), s.Gap(12), s.Radius(14), s.Align(s.Center),
		s.Dynamic(func() s.Attr { return lcdPlateAttr(theme.TokensOf(), 5) }),
	).Children(func() {
		ui.Column().Style(
			s.Grow(1), s.Gap(2),
			s.Dynamic(func() s.Attr {
				return ui.TextShadow(0.25, 1, 0, theme.TokensOf().LCDPrint.Alpha(0.14))
			}),
		).Children(func() {
			upperText(title).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.LetterSpacing(0.9))
			if description != "" {
				ui.Text(description).Style(
					s.FontSize(11),
					s.TextColor(func() s.Color { return theme.TokensOf().LCDPrint.Alpha(0.6) }),
				)
			}
		})
		if action != nil {
			action()
		}
	})
}

// Toaster shows the window's toasts, added with Context.AddToast, in the
// kit's look at the bottom of the window. Call it once in the view.
func Toaster() {
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(s.Padding(24), s.Align(s.Center), s.Justify(s.End), s.Gap(14))
	}, func(t ui.ToastParts) {
		t.Root.Children(func() {
			ToastCard(t.Title, t.Description, func() {
				if t.Action != "" {
					b := t.ActionButton()
					StyleButton(b, t.Action, ButtonProps{}).Style(s.Height(32))
				}
			})
		})
	})
}

// DrawerProps fill in a Drawer.
type DrawerProps struct {
	Title, Description  string
	Confirm, Cancel     string
	Body                func()
	OnConfirm, OnCancel func()
}

// DrawerPanel builds a drawer's sheet where it stands: a grip, the title
// and description, the body, and keys at the foot.
func DrawerPanel(p DrawerProps) ui.Element {
	if p.Confirm == "" {
		p.Confirm = "Apply"
	}
	if p.Cancel == "" {
		p.Cancel = "Cancel"
	}
	return ui.Column().Style(
		s.Width(s.Fill), s.Padding(26, 26, 20, 26), s.Gap(22), s.Radius(22),
		s.Dynamic(func() s.Attr {
			tk := theme.TokensOf()
			return s.Of(
				s.Background(tk.Gray(s.RGB(243, 243, 241), 0.295)),
				ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: tk.Gray(s.RGB(249, 249, 248), 0.315), At: 0},
					{Color: tk.Gray(s.RGB(243, 243, 241), 0.295), At: 0.3},
				}}),
				s.Shadow(
					inSh(0, 1, 0, 0, tk.Rim(1)),
					sh(0, 0, 0, 1, shade(tk, 0.09)),
					sh(0, 2, 4, 0, shade(tk, 0.07)),
					sh(0, 18, 40, -12, shade(tk, 0.27)),
				),
			)
		}),
	).Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(10), s.Left(s.Percent(50)), s.X(-20),
			s.Width(40), s.Height(5), s.Radius(3),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(
					s.Background(tk.Gray(s.RGB(220, 220, 216), 0.2)),
					s.Shadow(
						inSh(0, 1, 1.5, 0, tk.Cast(0.2)),
						sh(0, 1, 0, 0, tk.Emboss(1)),
					),
				)
			}),
		)
		ui.Column().Style(s.Gap(4)).Children(func() {
			upperText(p.Title).Role(ui.RoleHeading).Style(s.FontSize(20), s.FontWeight(s.Light))
			if p.Description != "" {
				ui.Text(p.Description).Style(s.TextColor(s.Palette.TextMuted))
			}
		})
		if p.Body != nil {
			ui.Column().Style(
				s.Width(s.Fill), s.Gap(22), s.Padding(0, 0, 22, 0),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
			).Children(p.Body)
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Justify(s.End)).Children(func() {
			cancel := Button(p.Cancel, ButtonProps{})
			if p.OnCancel != nil {
				cancel.OnClick(p.OnCancel)
			}
			confirm := Button(p.Confirm, ButtonProps{Tone: Primary})
			if p.OnConfirm != nil {
				confirm.OnClick(p.OnConfirm)
			}
		})
	})
}

// Drawer slides DrawerPanel up from the foot of the window while open is
// true, over a frosted backdrop. Either key closes it, as do a click
// outside, Escape, or dragging the sheet down.
func Drawer(open *ui.Signal[bool], p DrawerProps) {
	c := ui.Current()
	openFeel(open)
	var answered bool
	ui.Watch(open.Get, func(now, prev bool) {
		if now {
			answered = false
			return
		}
		if prev && !answered && p.OnCancel != nil {
			p.OnCancel()
		}
	})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Justify(s.End),
			s.Background(func() s.Color {
				return theme.TokensOf().Pick(s.RGBA(239, 239, 235, 0.7), s.RGBA(10, 10, 9, 0.6))
			}),
		)
		// Dragged down by its sheet, it follows the pointer and, let go past
		// a third of its height or flung down, closes.
		pull := ui.NewSignal(float32(0))
		var (
			active, moved bool
			y0, lastY     float32
			lastTime      time.Time
			vy            float32
		)
		panel.OnPointer(func(ev ui.PointerEvent) {
			now := c.Now()
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				active, moved = true, false
				y0, lastY, lastTime, vy = ev.Window.Y, ev.Window.Y, now, 0
			case ui.PointerMove:
				if !active {
					return
				}
				if abs(ev.Window.Y-y0) > 3 {
					moved = true
				}
				if dt := now.Sub(lastTime).Seconds(); dt > 0.001 {
					vy = (ev.Window.Y - lastY) / float32(dt)
				}
				lastY, lastTime = ev.Window.Y, now
				if moved {
					pull.Set(max(0, ev.Window.Y-y0))
				}
			case ui.PointerRelease:
				if !active {
					return
				}
				wasMoved := moved
				active, moved = false, false
				pull.Set(0)
				if wasMoved && (ev.Window.Y-y0 > panel.Bounds().H/3 || vy > 600) {
					answered = true
					open.Set(false)
					if p.OnCancel != nil {
						p.OnCancel()
					}
				}
				vy = 0
			case ui.PointerCancel:
				active, moved = false, false
				pull.Set(0)
				vy = 0
			}
		})
		dp := p
		dp.OnCancel = func() {
			answered = true
			open.Set(false)
			if p.OnCancel != nil {
				p.OnCancel()
			}
		}
		dp.OnConfirm = func() {
			answered = true
			open.Set(false)
			if p.OnConfirm != nil {
				p.OnConfirm()
			}
		}
		panel.Style(
			s.Width(s.Fill), s.MaxWidth(520), s.Padding(0, 12, 12, 12), s.Y(pull),
		).Children(func() {
			DrawerPanel(dp)
		})
	})
}

// screenOption lists an option on a black screen: the highlighted one marked
// by a block cursor and lit.
func screenOption(e ui.Element, label string, lit func() bool) {
	e.FocusRing(false).Style(
		s.Height(30), s.Padding(0, 10), s.Gap(10), s.Radius(3),
		s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Background(func() s.Color {
			if lit() {
				return s.RGBA(255, 255, 255, 0.04)
			}
			return s.Transparent
		}),
	).Children(func() {
		ui.Box().Style(
			s.Width(7.2), s.Height(13.8),
			s.Dynamic(func() s.Attr {
				if lit() {
					c := s.Oklch(0.95, 0, 0)
					return s.Of(s.Background(c), s.Shadow(sh(0, 0, 8, 0, c.Alpha(0.5))))
				}
				return s.Of(s.Background(s.Transparent), s.Shadow(s.BoxShadow{}))
			}),
		)
		upperText(label).Style(
			s.LetterSpacing(0.6), s.SingleLine(true),
			s.TextColor(func() s.Color {
				if lit() {
					return s.RGB(242, 242, 238)
				}
				return s.RGBA(242, 242, 238, 0.5)
			}),
		)
	})
}

var comboBgGrad = ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0}, Stops: []ui.GradientStop{
	{Color: s.RGB(18, 18, 17), At: 0.5}, {Color: s.RGB(27, 27, 26), At: 0.85},
}}

// Combobox is a text field on black glass that filters options as you
// type, listing the matches on a black screen under it. It sets value to
// the option chosen and calls any optional onChoose callback.
func Combobox(label string, options []string, value *ui.Signal[string], onChoose ...func(string)) ui.Element {
	var in *ui.TextInputElement
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		cb := ui.ComboboxBase(value)
		in = cb.Input
		in.Placeholder("Search…")
		typingFeel(in.Element)
		in.Label(label).FocusRingColor(s.Palette.Focus).Style(
			s.Width(s.Fill), s.Height(42), s.Padding(0, 16), s.FontSize(14),
			s.Dynamic(func() s.Attr { return glassAttr(theme.TokensOf()) }),
		)
		blockCaret(in, value, 14, 16, func(*theme.Tokens) s.Color { return s.RGB(9, 9, 8) })

		cb.Popup(func(panel ui.Element) {
			panel.Style(
				s.Margin(8, 0, 0, 0), s.Padding(8), s.Gap(2), s.Radius(10), s.BorderWidth(2),
				ui.GradientFill(comboBgGrad),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					shadows := []s.BoxShadow{
						inSh(0, 0, 0, 1, s.RGBA(255, 255, 255, 0.04)),
						sh(0, 0, 0, 1, tk.Pick(s.RGBA(0, 0, 0, 0.1), s.RGBA(255, 255, 255, 0.07))),
					}
					shadows = append(shadows, floatShadowList(tk, 0.09)...)
					return s.Of(
						s.BorderColor(tk.Gray(s.RGB(18, 18, 17), 0.12)),
						s.Shadow(shadows),
					)
				}),
			)
			matched := func() []string {
				q := strings.ToLower(cb.Filter())
				var out []string
				for _, o := range options {
					if q == "" || strings.Contains(strings.ToLower(o), q) {
						out = append(out, o)
					}
				}
				return out
			}
			ui.For(matched, func(o string) string { return o }, func(o string) {
				item := cb.Item(o)
				screenOption(item, o, func() bool {
					h, ok := cb.Highlighted()
					return ok && h == o
				})
				item.OnClick(func() {
					tick()
					for _, fn := range onChoose {
						if fn != nil {
							fn(o)
						}
					}
				})
			})
			cb.Empty(func() {
				ui.Text("No matches.").Style(s.Padding(6, 10), s.TextColor(s.RGBA(242, 242, 238, 0.5)))
			})
		})

		openFeelFunc(cb.Open)
	})
	return in.Element
}

// CommandTrigger is the key that opens a CommandPalette, with its hint and
// shortcut printed on it.
func CommandTrigger(hint, shortcut string) ui.Element {
	b := ui.ButtonBase().FocusRingColor(s.Palette.Focus)
	down := keyDown(b)
	b.Style(
		s.Width(220), s.Height(44), s.Padding(0, 14), s.Gap(10),
		s.Align(s.Center), s.Radius(10), s.Cursor(s.CursorPointer),
		s.TextColor(s.Palette.Text),
		s.Dynamic(func() s.Attr { return lightKeyAttr(theme.TokensOf(), down.Get()) }),
	).Children(func() {
		upperText(hint).Style(printedAttr(10), s.Grow(1))
		ui.Text(shortcut).Style(
			s.FontSize(10), s.FontWeight(s.Medium), s.Padding(1, 5), s.Radius(4),
			s.TextColor(s.Palette.TextMuted),
			s.Dynamic(func() s.Attr { return s.Shadow(inSh(0, 0, 0, 1, theme.TokensOf().Hair)) }),
		)
	})
	return b
}

// CommandPalette is a searchable list of commands on a terminal-like
// screen, over the window while open is true. onRun, when non-nil, is called
// with the chosen command's index, and the palette closes.
func CommandPalette(open *ui.Signal[bool], commands []string, onRun func(i int)) {
	openFeel(open)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Background(func() s.Color {
				return theme.TokensOf().Pick(s.RGBA(239, 239, 235, 0.7), s.RGBA(10, 10, 9, 0.6))
			}),
		)
		query := ui.NewSignal("")
		hov := ui.NewSignal(-1)

		matches := func() []int {
			q := strings.ToLower(query.Get())
			var out []int
			for i, cmd := range commands {
				if q == "" || strings.Contains(strings.ToLower(cmd), q) {
					out = append(out, i)
				}
			}
			return out
		}
		runIdx := func(i int) {
			open.Set(false)
			if onRun != nil {
				onRun(i)
			}
		}

		panel.OnShortcut(0, ui.KeyEnter, func() {
			q := strings.ToLower(query.Peek())
			for i, cmd := range commands {
				if q == "" || strings.Contains(strings.ToLower(cmd), q) {
					runIdx(i)
					return
				}
			}
		})

		panel.Style(s.Width(380)).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill), s.Padding(12, 12, 14, 12),
				s.Dynamic(func() s.Attr { return bezelAttr(theme.TokensOf()) }),
			).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill), s.MinHeight(260), s.Padding(10), s.Gap(6), s.Radius(9), s.FontSize(13),
					s.Dynamic(func() s.Attr { return darkScreenAttr(theme.TokensOf()) }),
				).Children(func() {
					ui.Row().Style(
						s.Width(s.Fill), s.Height(40), s.Align(s.Center),
						s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.RGBA(242, 242, 238, 0.2)), s.BorderStyle(s.Dashed),
					).Children(func() {
						ui.Icon(IconChevronRight).Style(
							s.Width(12), s.Height(12), s.Margin(0, 8, 0, 6), s.TextColor(s.RGB(244, 244, 240)),
						)
						in := ui.TextInputBase(query).Placeholder("Type a command…").OnSubmit(func() {
							q := strings.ToLower(query.Peek())
							for i, cmd := range commands {
								if q == "" || strings.Contains(strings.ToLower(cmd), q) {
									runIdx(i)
									return
								}
							}
						})
						typingFeel(in.Element)
						in.FocusRing(false).AutoFocus().Label("Search commands").Style(
							s.Grow(1), s.FontSize(14),
							s.TextColor(s.RGB(244, 244, 240)),
							s.PlaceholderColor(s.RGBA(242, 242, 238, 0.35)),
						)
						blockCaret(in, query, 14, 0, func(tk *theme.Tokens) s.Color {
							return tk.Gray(s.RGB(18, 18, 17), 0.14)
						})
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						ui.Dynamic(func() {
							ms := matches()
							first := -1
							if len(ms) > 0 {
								first = ms[0]
							}
							for _, i := range ms {
								i := i
								cmd := commands[i]
								lit := func() bool {
									h := hov.Get()
									return i == h || (h < 0 && i == first)
								}
								e := ui.ButtonBase().FocusRing(false).
									OnHover(func(in bool) {
										if in {
											hov.Set(i)
										} else if hov.Peek() == i {
											hov.Set(-1)
										}
									}).
									OnFocus(func(in bool) {
										if in {
											hov.Set(i)
										} else if hov.Peek() == i {
											hov.Set(-1)
										}
									}).
									OnClick(func() { runIdx(i) }).
									Style(
										s.Width(s.Fill), s.Padding(8, 10), s.Radius(3),
										s.Justify(s.Start), s.Cursor(s.CursorPointer),
										s.Dynamic(func() s.Attr {
											if lit() {
												bg := s.Oklch(0.95, 0, 0)
												return s.Of(
													s.Background(bg),
													s.Shadow(sh(0, 0, 10, 0, bg.Alpha(0.4))),
													s.TextColor(s.Oklch(0.18, 0, 0)),
												)
											}
											return s.Of(
												s.Background(s.Transparent),
												s.Shadow(s.BoxShadow{}),
												s.TextColor(s.RGBA(242, 242, 238, 0.58)),
											)
										}),
									)
								e.Children(func() {
									upperText(cmd).Style(s.LetterSpacing(0.6), s.SingleLine(true))
								})
							}
						})
					})
				})
			})
		})
	})
}

// DatePicker is a date field on black glass with a calendar key; the key
// opens a DateSetter in a bezel beside it.
func DatePicker(label string, date *ui.Signal[time.Time]) ui.Element {
	var field ui.Element
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		open := ui.NewSignal(false)
		field = ui.Row().Style(
			s.Width(s.Fill), s.Height(42), s.Padding(0, 6, 0, 16), s.Align(s.Center),
			s.Dynamic(func() s.Attr { return glassAttr(theme.TokensOf()) }),
		)
		field.Children(func() {
			ui.Text(func() string { return date.Get().Format("2006-01-02") }).Style(
				s.FontSize(14), s.Grow(1), s.FontFeatures("tnum"),
			)
			ui.ButtonBase().Label("Choose date").FocusRingColor(s.Palette.Focus).
				OnClick(func() { open.Set(!open.Peek()) }).
				Style(
					s.Width(30), s.Height(30), s.Radius(999),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					s.TextColor(s.RGB(185, 185, 180)),
					s.Hover(s.TextColor(s.RGB(242, 242, 238))),
				).Children(func() { ui.Icon(IconCalendar).Style(s.Width(14), s.Height(14)) })
		})
		openFeel(open)
		ui.PopoverBase(field, open, func(panel ui.Element) {
			panel.Style(
				s.Width(400), s.Margin(14, 0, 0, 0), s.Padding(14),
				s.Dynamic(func() s.Attr { return bezelAttr(theme.TokensOf()) }),
			).Children(func() {
				DateSetter(label, date)
			})
		})
	})
	return field
}

// TableColumn is a column of a DataTable.
type TableColumn struct {
	Label string
	// Width is the column's width; 0 makes it share the room left.
	Width float32
	// Strong prints the column in ink, Muted dim.
	Strong, Muted bool
}

// DataTable is rows under printed headings, each with a check key that
// selects it, the selected rows tinted. cell builds row r's column i.
// selected holds the indices of selected rows.
func DataTable(columns []TableColumn, rows int, cell func(r, i int), selected *ui.Set[int]) ui.Element {
	checkKey := func(on func() bool, name string, toggle func()) {
		b := ui.ButtonBase().Label(name).Role(ui.RoleCheckBox).Checked(on).
			FocusRingColor(s.Palette.Focus).OnClick(toggle)
		down := keyDown(b)
		b.Style(
			s.Width(22), s.Height(22), s.Radius(7),
			s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr { return lightKeyAttr(theme.TokensOf(), down.Get()) }),
		).Children(func() { keyLamp(on) })
	}
	cells := func(e ui.Element, build func(i int)) {
		e.Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			for i, col := range columns {
				i, col := i, col
				var colStyle s.Attr
				if col.Width > 0 {
					colStyle = s.Width(col.Width)
				} else {
					colStyle = s.Of(s.Grow(1), s.Basis(0))
				}
				ui.Row().Style(colStyle, s.Padding(10, 12), s.Align(s.Center), s.Gap(8)).Children(func() { build(i) })
			}
		})
	}
	allSelected := func() bool {
		if rows == 0 {
			return false
		}
		for r := range rows {
			if !selected.Has(r) {
				return false
			}
		}
		return true
	}
	return ui.Column().Role(ui.RoleTable).Style(s.Width(s.Fill), s.FontSize(11)).Children(func() {
		hdr := ui.Row().Style(s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
		cells(hdr, func(i int) {
			if i == 0 {
				checkKey(allSelected, "Select all", func() {
					all := rows > 0
					for r := range rows {
						if !selected.PeekHas(r) {
							all = false
							break
						}
					}
					if all {
						selected.Clear()
					} else {
						keys := make([]int, rows)
						for r := range rows {
							keys[r] = r
						}
						selected.Replace(keys...)
					}
				})
			}
			if columns[i].Label != "" {
				upperText(columns[i].Label).Style(printedAttr(10), s.TextColor(s.Palette.TextMuted))
			}
		})
		for r := range rows {
			r := r
			row := ui.Row().Role(ui.RoleRow).Style(
				s.BorderWidth(0, 0, 1, 0),
				s.Dynamic(func() s.Attr {
					tk := theme.TokensOf()
					bg := s.Transparent
					if selected.Has(r) {
						bg = tk.KeyFace.Alpha(0.08)
					}
					return s.Of(
						s.BorderColor(tk.Gray(s.RGB(226, 224, 218), 0.33)),
						s.Background(bg),
					)
				}),
			)
			cells(row, func(i int) {
				if i == 0 {
					checkKey(func() bool { return selected.Has(r) }, "Select row", func() {
						selected.Toggle(r)
					})
				}
				col := columns[i]
				ui.Row().Style(s.Grow(1), s.Gap(8), s.Align(s.Center)).Children(func() {
					switch {
					case col.Muted:
						ui.Row().Style(s.TextColor(s.Palette.TextMuted)).Children(func() { cell(r, i) })
					case col.Strong:
						ui.Row().Style(s.FontWeight(s.Medium)).Children(func() { cell(r, i) })
					default:
						cell(r, i)
					}
				})
			})
		}
	})
}

// ProfileCardPlate builds ProfileCard on its plate where it stands, as
// HoverCard shows it.
func ProfileCardPlate(name, bio, status string) ui.Element {
	return ui.Column().Style(
		s.Width(268), s.Padding(14, 16), s.Radius(10),
		s.Dynamic(func() s.Attr { return lcdPlateAttr(theme.TokensOf(), 5) }),
	).Children(func() {
		ProfileCard(name, bio, status)
	})
}
