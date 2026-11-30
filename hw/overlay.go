package hw

import (
	"strings"
	"time"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// floatShadows are the soft layered shadows of what floats over the panel.
func floatShadows(e ui.Element, tk *theme.Tokens, a float32) ui.Element {
	for _, s := range []float32{1, 2, 4, 8} {
		e.Shadow(s/2, s, s, 0, shade(tk, a))
	}
	return e.Shadow(8, 16, 16, 0, shade(tk, a*0.9)).Shadow(0, 24, 48, -12, shade(tk, a*2))
}

// lcdPlate gives e the gray LCD set in a light bezel ring that the kit's
// menus, toasts and cards float on.
func lcdPlate(e ui.Element, tk *theme.Tokens, ring float32) ui.Element {
	if tk.Dark {
		// Later shadows paint over earlier ones, and these are deep enough
		// to black out the ring.
		floatShadows(e, tk, 0.07)
	}
	e.LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: tk.LCDTop, At: 0}, {Color: tk.LCDMid, At: 0.35}, {Color: tk.LCDFoot, At: 1},
	}}).
		InsetShadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.22)).
		InsetShadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.15)).
		Shadow(0, 0, 0, ring, tk.Gray(ui.RGB(242, 242, 240), 0.36)).
		Shadow(0, 0.5, 0, ring+1, tk.Gray(ui.RGB(221, 221, 221), 0.40)).
		Shadow(0, 0, 0, ring+1.5, tk.Cast(0.055)).
		TextColor(tk.LCDPrint)
	if tk.Dark {
		return e
	}
	return floatShadows(e, tk, 0.07)
}

// darkScreen gives e the black glass of the kit's screen modules.
func darkScreen(e ui.Element, tk *theme.Tokens) ui.Element {
	return e.Border(2, tk.Gray(ui.RGB(26, 25, 24), 0.11)).
		RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0}, Stops: []ui.GradientStop{
			{Color: tk.Gray(ui.RGB(18, 18, 17), 0.14), At: 0.5}, {Color: tk.Gray(ui.RGB(28, 28, 27), 0.165), At: 0.8}, {Color: tk.Gray(ui.RGB(38, 38, 36), 0.195), At: 1},
		}}).
		InsetShadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.04)).
		InsetShadow(0, 0, 14, 2, ui.RGBA(255, 255, 255, 0.05)).
		InsetShadow(0, -1, 0, 0, ui.RGBA(0, 0, 0, 0.54)).
		Shadow(0, 1, 0, 0, tk.Emboss(1)).
		TextColor(ui.RGB(242, 242, 238))
}

// bezel gives e the light molded body of a screen module.
func bezel(e ui.Element, tk *theme.Tokens) ui.Element {
	e.Radius(16).LinearGradient(ui.LinearGradient{Angle: 180, From: tk.Gray(ui.RGB(241, 240, 237), 0.37), To: tk.Gray(ui.RGB(228, 227, 223), 0.31)}).
		InsetShadow(0, 1, 0, 0, tk.Rim(1)).
		InsetShadow(0, -2, 0, 0, tk.Cast(0.055)).
		Shadow(0, 0, 0, 1, shade(tk, 0.11))
	return floatShadows(e, tk, 0.09)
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
}

// DialogPanel builds a dialog's module where it stands: a black screen
// with the title, a lamp and the description in a light bezel, and the
// cancel and confirm keys under it. It returns which key was clicked this
// frame: 1 confirm, -1 cancel, 0 neither.
func DialogPanel(c *ui.Context, p DialogProps) int {
	tk := theme.TokensOf(c)
	if p.Confirm == "" {
		p.Confirm = "OK"
	}
	if p.Cancel == "" {
		p.Cancel = "Cancel"
	}
	answer := 0
	bezel(ui.Column(c).FillWidth().Padding(12, 12, 14, 12), tk).Children(func() {
		darkScreen(ui.Column(c).FillWidth().Radius(9), tk).Padding(18, 20, 20, 20).Gap(10).Children(func() {
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Start).Children(func() {
				ui.Text(c, strings.ToUpper(p.Title)).FontSize(15).LetterSpacing(1.2).Grow(1).Role(ui.RoleHeading).
					TextShadow(0, 0, 8, ui.RGBA(255, 255, 255, 0.3))
				ui.Box(c).Size(6, 6).Margin(5, 0, 0, 0).Radius(999).Background(tk.KeyGlow).Shadow(0, 0, 6, 0, tk.KeyGlow.Alpha(0.7))
			})
			if p.Description != "" {
				ui.Row(c).FillWidth().Gap(4).AlignItems(ui.End).Children(func() {
					ui.Text(c, p.Description).TextColor(ui.RGBA(242, 242, 238, 0.58)).Shrink(1).
						TextShadow(0, 0, 6, ui.RGBA(255, 255, 255, 0.15))
					blink := ui.Box(c).Size(7.2, 13.2).Background(ui.RGB(242, 242, 238))
					if blink.Loop("blink", 1100*time.Millisecond, ui.Linear) > 0.5 {
						blink.Opacity(0)
					}
				})
			}
			if p.Body != nil {
				p.Body()
			}
		})
		ui.Row(c).FillWidth().Gap(10).Margin(14, 0, 0, 0).Children(func() {
			if Button(c, p.Cancel, ButtonProps{}).Grow(1).Basis(0).Clicked() {
				answer = -1
			}
			tone := Primary
			if p.Danger {
				tone = Danger
			}
			if Button(c, p.Confirm, ButtonProps{Tone: tone}).Grow(1).Basis(0).Clicked() {
				answer = 1
			}
		})
	})
	return answer
}

// Dialog shows DialogPanel over the window while *open, on a frosted
// backdrop; a click outside or Escape cancels. Either key closes it. It
// returns 1 when confirmed this frame, -1 when canceled, 0 otherwise.
func Dialog(c *ui.Context, open *bool, p DialogProps) int {
	tk := theme.TokensOf(c)
	openFlagFeel(open)
	answer := 0
	ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.Background(tk.Pick(ui.RGBA(239, 239, 235, 0.7), ui.RGBA(10, 10, 9, 0.6))).Blur(0)
		panel.Width(360).Children(func() {
			answer = DialogPanel(c, p)
		})
		if panel.Dismissed() {
			answer = -1
		}
	})
	if answer != 0 {
		*open = false
	}
	return answer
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
func PopoverPanel(c *ui.Context, p PopoverProps) ui.Element {
	tk := theme.TokensOf(c)
	return lcdPlate(ui.Column(c).FillWidth().Padding(16, 16, 14, 18).Gap(8).Radius(10), tk, 5).Children(func() {
		if p.Title != "" {
			ui.Text(c, strings.ToUpper(p.Title)).FontSize(13).LetterSpacing(1).Role(ui.RoleHeading).
				TextShadow(0.25, 1, 0, tk.LCDPrint.Alpha(0.14))
		}
		if p.Description != "" {
			ui.Text(c, p.Description).TextColor(tk.LCDPrint.Alpha(0.72)).TextShadow(0.25, 1, 0, tk.LCDPrint.Alpha(0.14))
		}
		if p.Body != nil {
			p.Body()
		}
		if p.Actions != nil {
			ui.Row(c).FillWidth().Gap(8).Justify(ui.End).Margin(6, 0, 0, 0).Children(p.Actions)
		}
	})
}

// Popover opens PopoverPanel from anchor while *open; a press outside or
// Escape closes it.
func Popover(c *ui.Context, anchor ui.Element, open *bool, width float32, p PopoverProps) ui.Element {
	openFlagFeel(open)
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		panel.Width(width).Margin(14, 0, 0, 0).Children(func() { PopoverPanel(c, p) })
	})
}

// menuOption styles a row of a menu on a gray LCD: uppercase print, dark
// when highlighted.
func menuOption(c *ui.Context, tk *theme.Tokens, e ui.Element, label string, check int) {
	e.Height(30).Padding(0, 10).Gap(10).Radius(3).AlignItems(ui.Center).FocusRing(false).Cursor(ui.CursorPointer)
	col := tk.LCDPrint
	if e.Highlighted() {
		e.Background(tk.LCDPrint)
		col = tk.Pick(ui.RGB(198, 199, 193), tk.LCDMid)
	}
	e.Children(func() {
		if check != 0 {
			d := ui.Box(c).Size(5, 5).Radius(999)
			if check > 0 {
				d.Background(col)
			} else {
				d.Border(1, col.Alpha(0.5))
			}
		}
		ui.Text(c, strings.ToUpper(label)).FontSize(11).FontWeight(500).LetterSpacing(0.9).TextColor(col).SingleLine()
	})
}

// menuPanel styles a menu's popup.
func menuPanel(panel ui.Element, tk *theme.Tokens, width float32) ui.Element {
	return lcdPlate(panel.MinWidth(width).Padding(8).Gap(1).Radius(10).Margin(14, 0, 0, 0), tk, 5)
}

// Menu is a round key that opens a menu of items. It returns the index of
// the item chosen this frame, or -1.
func Menu(c *ui.Context, label string, items []string) int {
	tk := theme.TokensOf(c)
	open := ui.Local(ui.Box(c).Size(0, 0), "open", func() bool { return false })
	m := ui.MenuBase(c, open)
	StyleButton(c, m.Trigger.Label(label), "", ButtonProps{Round: true, Icon: IconMore})
	openFlagFeel(open)
	return menuItems(c, tk, m, items)
}

func menuItems(c *ui.Context, tk *theme.Tokens, m ui.MenuParts, items []string) int {
	chosen := -1
	m.Popup(func(panel ui.Element) {
		menuPanel(panel, tk, 180)
		for i, it := range items {
			e := m.Item()
			menuOption(c, tk, e, it, 0)
			if e.Clicked() {
				chosen = i
				tick()
			}
		}
	})
	return chosen
}

// MenuItem is an item of a Menubar's menu; Checked, when set, makes it a
// check item that toggles it.
type MenuItem struct {
	Label   string
	Checked *bool
}

// MenubarMenu is a menu of a Menubar.
type MenubarMenu struct {
	Label string
	Items []MenuItem
}

// Menubar is a row of menus as light keys in a recessed strip, the open
// one pressed down. It returns the menu and item chosen this frame, or
// -1, -1.
func Menubar(c *ui.Context, menus []MenubarMenu) (int, int) {
	tk := theme.TokensOf(c)
	mi, ii := -1, -1
	bar := ui.Row(c).Padding(7).Gap(5).Radius(13).Role(ui.RoleMenuBar).
		InsetShadow(0, 0, 0, 1, tk.Cast(0.12)).
		Shadow(0, 1, 0, 1, tk.Emboss(0.85))
	bar.Children(func() {
		for i, mn := range menus {
			open := ui.Local(bar, i, func() bool { return false })
			m := ui.MenuBase(c, open)
			openFlagFeel(open)
			if m.Trigger.Clicked() {
				tick()
			}
			t := m.Trigger.Height(34).PaddingX(14).Radius(10).Center().Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace).
				InsetShadow(0, 1, 0, 0, tk.Rim(1)).Shadow(0, 0, 0, 0.5, tk.Cast(0.1))
			if *open || keyDown(c, t) {
				t.LinearGradient(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
					{Color: tk.Gray(ui.RGB(241, 241, 239), 0.34), At: 0}, {Color: tk.Gray(ui.RGB(230, 230, 227), 0.31), At: 0.7}, {Color: tk.Gray(ui.RGB(226, 226, 223), 0.29), At: 1},
				}}).Shadow(0, 0.5, 1.5, 0, tk.Cast(0.125))
			} else {
				t.Translate(0, -3).LinearGradient(ui.LinearGradient{Angle: 0, Stops: []ui.GradientStop{
					{Color: tk.Gray(ui.RGB(255, 255, 255), 0.36), At: 0}, {Color: tk.Gray(ui.RGB(242, 242, 240), 0.375), At: 0.7}, {Color: tk.Gray(ui.RGB(238, 238, 236), 0.40), At: 1},
				}}).Shadow(0, 3, 0, 0, tk.Gray(ui.RGB(214, 214, 210), 0.2)).Shadow(0, 3.5, 1.5, 0, tk.Cast(0.125))
			}
			t.Children(func() { printed(ui.Text(c, strings.ToUpper(mn.Label)), 9) })
			m.Popup(func(panel ui.Element) {
				menuPanel(panel, tk, 180)
				for j, it := range mn.Items {
					var e ui.Element
					check := 0
					if it.Checked != nil {
						e = m.CheckItem(*it.Checked)
						check = -1
						if *it.Checked {
							check = 1
						}
					} else {
						e = m.Item()
					}
					menuOption(c, tk, e, it.Label, check)
					if e.Clicked() {
						tick()
						mi, ii = i, j
						if it.Checked != nil {
							*it.Checked = !*it.Checked
						}
					}
				}
			})
		}
	})
	return mi, ii
}

// ContextMenu is an area, dashed like a cut-out, that opens a menu of
// items on a right-click or a long press. It returns the index of the item
// chosen this frame, or -1.
func ContextMenu(c *ui.Context, label string, items []string) int {
	tk := theme.TokensOf(c)
	area := ui.Box(c).FillWidth().Height(110).Radius(6).Center().Border(1, tk.Gray(ui.RGB(185, 185, 179), 0.46)).
		BorderStyle(ui.BorderDashed).TextColor(tk.Dim).
		InsetShadow(0, 1, 0, 0, tk.Cast(0.03)).Shadow(0, 1, 0, 0, tk.Emboss(0.9)).
		Children(func() { ui.Text(c, label) })
	open := ui.Local(area, "open", func() bool { return false })
	m := ui.ContextMenuBase(c, area, open)
	openFlagFeel(open)
	return menuItems(c, tk, m, items)
}

// Tooltip shows label over anchor, as letters lit on a small gray LCD,
// while the pointer rests on it or it has the keyboard focus.
func Tooltip(c *ui.Context, anchor ui.Element, label string) {
	tk := theme.TokensOf(c)
	anchor.Label(label)
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.Padding(5, 8, 4, 8).Radius(5).Margin(0, 0, 12, 0).
			LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: tk.Pick(ui.RGB(185, 186, 180), tk.LCDTop), At: 0}, {Color: tk.Pick(ui.RGB(201, 202, 196), tk.LCDMid), At: 0.4}, {Color: tk.Pick(ui.RGB(196, 197, 191), tk.LCDFoot), At: 1},
			}}).
			InsetShadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.22)).
			InsetShadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.12)).
			Shadow(0, 0, 0, 3, tk.Gray(ui.RGB(242, 242, 240), 0.36)).
			Shadow(0, 0.5, 0, 4, tk.Gray(ui.RGB(221, 221, 221), 0.40)).
			Shadow(0, 0, 0, 4.5, tk.Cast(0.055)).
			Shadow(0, 1, 1, 0, shade(tk, 0.11)).
			Shadow(0, 2, 3, 0, shade(tk, 0.09)).
			Children(func() {
				ui.Text(c, strings.ToUpper(label)).FontSize(9).FontWeight(600).LetterSpacing(1).
					TextColor(ui.RGB(17, 17, 17)).TextShadow(0.25, 1, 0, ui.RGBA(17, 17, 17, 0.14)).SingleLine()
			})
	})
}

// HoverCard shows card, built on a gray LCD, over anchor while the pointer
// rests on it or it has the keyboard focus.
func HoverCard(c *ui.Context, anchor ui.Element, width float32, card func()) {
	tk := theme.TokensOf(c)
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		lcdPlate(tip.Width(width).Padding(14, 16).Radius(10).Margin(0, 0, 16, 0), tk, 5).Children(card)
	})
}

// ProfileCard is HoverCard's content for a person: initials beside a name
// and a line about them, and a status line under a dashed rule.
func ProfileCard(c *ui.Context, name, bio, status string) {
	tk := theme.TokensOf(c)
	ink := tk.LCDPrint
	ui.Column(c).FillWidth().Gap(8).TextShadow(0.25, 1, 0, ink.Alpha(0.14)).Children(func() {
		ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
			var initials string
			for _, part := range strings.Fields(name) {
				initials += string([]rune(part)[0])
			}
			ui.Text(c, initials).FontSize(30).FontWeight(300)
			ui.Column(c).Gap(4).Grow(1).Children(func() {
				ui.Text(c, strings.ToUpper(name)).FontSize(11).FontWeight(600).LetterSpacing(0.9)
				ui.Text(c, bio).FontSize(11).TextColor(ink.Alpha(0.72))
			})
		})
		ui.Text(c, strings.ToUpper(status)).FontSize(8).LetterSpacing(1).TextColor(ink.Alpha(0.65)).
			FillWidth().Padding(8, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(ink.Alpha(0.25)).BorderStyle(ui.BorderDashed)
	})
}

// ToastCard builds a toast's plate where it stands: a gray LCD in a light
// ring with its title and description, and a key for its action.
func ToastCard(c *ui.Context, title, description string, action func()) ui.Element {
	tk := theme.TokensOf(c)
	return lcdPlate(ui.Row(c).Width(340).Padding(14, 14, 14, 18).Gap(12).Radius(14).AlignItems(ui.Center), tk, 5).
		Children(func() {
			ui.Column(c).Grow(1).Gap(2).TextShadow(0.25, 1, 0, tk.LCDPrint.Alpha(0.14)).Children(func() {
				ui.Text(c, strings.ToUpper(title)).FontSize(11).FontWeight(600).LetterSpacing(0.9)
				if description != "" {
					ui.Text(c, description).FontSize(11).TextColor(tk.LCDPrint.Alpha(0.6))
				}
			})
			if action != nil {
				action()
			}
		})
}

// Toaster shows the window's toasts, added with Context.AddToast, in the
// kit's look at the bottom of the window. Call it once in the view.
func Toaster(c *ui.Context) ui.Element {
	return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(24).AlignItems(ui.Center).Justify(ui.End).Gap(14)
		for _, t := range toasts {
			toast := ui.ToastBase(c, t)
			toast.Root.Children(func() {
				ToastCard(c, t.Title, t.Description, func() {
					if t.Action != "" {
						b := toast.ActionButton()
						StyleButton(c, b, t.Action, ButtonProps{}).Height(32)
					}
				})
			})
		}
	})
}

// DrawerProps fill in a Drawer.
type DrawerProps struct {
	Title, Description string
	Confirm, Cancel    string
	Body               func()
}

// DrawerPanel builds a drawer's sheet where it stands: a grip, the title
// and description, the body, and keys at the foot. It returns 1 when
// confirmed this frame, -1 when canceled, 0 otherwise.
func DrawerPanel(c *ui.Context, p DrawerProps) int {
	tk := theme.TokensOf(c)
	if p.Confirm == "" {
		p.Confirm = "Apply"
	}
	if p.Cancel == "" {
		p.Cancel = "Cancel"
	}
	answer := 0
	ui.Column(c).FillWidth().Padding(26, 26, 20, 26).Gap(22).Radius(22).Background(tk.Gray(ui.RGB(243, 243, 241), 0.295)).
		LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: tk.Gray(ui.RGB(249, 249, 248), 0.315), At: 0}, {Color: tk.Gray(ui.RGB(243, 243, 241), 0.295), At: 0.3},
		}}).
		InsetShadow(0, 1, 0, 0, tk.Rim(1)).
		Shadow(0, 0, 0, 1, shade(tk, 0.09)).
		Shadow(0, 2, 4, 0, shade(tk, 0.07)).
		Shadow(0, 18, 40, -12, shade(tk, 0.27)).
		Children(func() {
			ui.Box(c).Absolute().Top(10).LeftPercent(50).Translate(-20, 0).Size(40, 5).Radius(3).
				Background(tk.Gray(ui.RGB(220, 220, 216), 0.2)).InsetShadow(0, 1, 1.5, 0, tk.Cast(0.2)).
				Shadow(0, 1, 0, 0, tk.Emboss(1))
			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, strings.ToUpper(p.Title)).FontSize(20).FontWeight(300).Role(ui.RoleHeading)
				if p.Description != "" {
					ui.Text(c, p.Description).TextColor(tk.Dim)
				}
			})
			if p.Body != nil {
				ui.Column(c).FillWidth().Gap(22).Padding(0, 0, 22, 0).BorderWidth(0, 0, 1, 0).BorderColor(tk.Hair).Children(p.Body)
			}
			ui.Row(c).FillWidth().Gap(10).Justify(ui.End).Children(func() {
				if Button(c, p.Cancel, ButtonProps{}).Clicked() {
					answer = -1
				}
				if Button(c, p.Confirm, ButtonProps{Tone: Primary}).Clicked() {
					answer = 1
				}
			})
		})
	return answer
}

// Drawer slides DrawerPanel up from the foot of the window while *open,
// over a frosted backdrop. Either key closes it, as do a click outside and
// Escape. It returns 1 when confirmed this frame, -1 when canceled, 0
// otherwise.
func Drawer(c *ui.Context, open *bool, p DrawerProps) int {
	tk := theme.TokensOf(c)
	openFlagFeel(open)
	answer := 0
	ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.Background(tk.Pick(ui.RGBA(239, 239, 235, 0.7), ui.RGBA(10, 10, 9, 0.6))).Justify(ui.End)
		// Dragged down by its sheet, it follows the pointer and, let go past
		// a third of its height or flung down, closes.
		d := ui.Local(panel, "drag", func() drag { return drag{} })
		d.track(panel)
		pull := float32(0)
		if d.dragging() {
			pull = max(0, d.y-d.y0)
		}
		_, vy, flung := panel.DragEnded()
		if d.dropped() && (d.y-d.y0 > panel.Bounds().H/3 || flung && vy > 600) {
			answer = -1
		}
		panel.FillWidth().MaxWidth(520).Padding(0, 12, 12, 12).Translate(0, pull).Children(func() {
			if a := DrawerPanel(c, p); a != 0 {
				answer = a
			}
		})
		if panel.Dismissed() {
			answer = -1
		}
	})
	if answer != 0 {
		*open = false
	}
	return answer
}

// screenOptions lists options on a black screen: the highlighted one marked
// by a block cursor and lit.
func screenOption(c *ui.Context, e ui.Element, label string) {
	e.Height(30).Padding(0, 10).Gap(10).Radius(3).AlignItems(ui.Center).FocusRing(false).Cursor(ui.CursorPointer)
	lit := e.Highlighted()
	if lit {
		e.Background(ui.RGBA(255, 255, 255, 0.04))
	}
	e.Children(func() {
		cur := ui.Box(c).Size(7.2, 13.8)
		col := ui.RGBA(242, 242, 238, 0.5)
		if lit {
			cur.Background(ui.Oklch(0.95, 0, 0)).Shadow(0, 0, 8, 0, ui.Oklch(0.95, 0, 0).Alpha(0.5))
			col = ui.RGB(242, 242, 238)
		}
		ui.Text(c, strings.ToUpper(label)).TextColor(col).LetterSpacing(0.6).SingleLine()
	})
}

// Combobox is a text field on black glass that filters options as you
// type, listing the matches on a black screen under it. It sets value to
// the option chosen and returns whether one was chosen this frame.
func Combobox(c *ui.Context, label string, options []string, value *string) bool {
	tk := theme.TokensOf(c)
	chosen := false
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		cb := ui.ComboboxBase(c, value)
		glass(typingFeel(cb.Input), tk).FillWidth().Height(42).PaddingX(16).FontSize(14).Placeholder("Search…").Label(label)
		blockCaret(c, cb.Input, *value, 14, 16, ui.RGB(9, 9, 8))
		q := strings.ToLower(*value)
		cb.Popup(func(panel ui.Element) {
			panel.Margin(8, 0, 0, 0).Padding(8).Gap(2).Radius(10).Border(2, tk.Gray(ui.RGB(18, 18, 17), 0.12)).
				RadialGradient(ui.RadialGradient{Center: ui.Point{X: 0.5, Y: 0}, Stops: []ui.GradientStop{
					{Color: ui.RGB(18, 18, 17), At: 0.5}, {Color: ui.RGB(27, 27, 26), At: 0.85},
				}}).
				InsetShadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.04)).
				Shadow(0, 0, 0, 1, tk.Pick(ui.RGBA(0, 0, 0, 0.1), ui.RGBA(255, 255, 255, 0.07)))
			floatShadows(panel, tk, 0.09)
			n := 0
			for _, o := range options {
				if !cb.Filtering() || strings.Contains(strings.ToLower(o), q) {
					screenOption(c, cb.Item(o), o)
					n++
				}
			}
			if n == 0 {
				ui.Text(c, "No matches.").Padding(6, 10).TextColor(ui.RGBA(242, 242, 238, 0.5))
			}
		})
		if v, ok := cb.Chosen(); ok {
			*value, chosen = v, true
			tick()
		}
		comboOpen := ui.Local(cb.Input, "open", func() bool { return false })
		*comboOpen = cb.Open()
		openFlagFeel(comboOpen)
	})
	return chosen
}

// CommandTrigger is the key that opens a CommandPalette, with its hint and
// shortcut printed on it.
func CommandTrigger(c *ui.Context, hint, shortcut string) ui.Element {
	tk := theme.TokensOf(c)
	b := ui.ButtonBase(c).Width(220).Height(44).PaddingX(14).Gap(10).AlignItems(ui.Center).Radius(tk.KeyRadius).
		Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace).TextColor(tk.Ink)
	lightKey(b, tk, keyDown(c, b))
	return b.Children(func() {
		printed(ui.Text(c, strings.ToUpper(hint)), 10).Grow(1)
		ui.Text(c, shortcut).FontSize(10).FontWeight(500).Padding(1, 5).Radius(4).TextColor(tk.Dim).
			InsetShadow(0, 0, 0, 1, tk.Hair)
	})
}

// CommandPalette is a searchable list of commands on a terminal-like
// screen, over the window while *open. It returns the index of the command
// run this frame, or -1, and closes.
func CommandPalette(c *ui.Context, open *bool, commands []string) int {
	tk := theme.TokensOf(c)
	openFlagFeel(open)
	ran := -1
	ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.Background(tk.Pick(ui.RGBA(239, 239, 235, 0.7), ui.RGBA(10, 10, 9, 0.6)))
		query := ui.Local(panel, "q", func() string { return "" })
		panel.Width(380).Children(func() {
			bezel(ui.Column(c).FillWidth().Padding(12, 12, 14, 12), tk).Children(func() {
				darkScreen(ui.Column(c).FillWidth().MinHeight(260).Padding(10).Gap(6).Radius(9), tk).FontSize(13).Children(func() {
					ui.Row(c).FillWidth().Height(40).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).
						BorderColor(ui.RGBA(242, 242, 238, 0.2)).BorderStyle(ui.BorderDashed).Children(func() {
						ui.Icon(c, IconChevronRight).Size(12, 12).Margin(0, 8, 0, 6).TextColor(ui.RGB(244, 244, 240))
						in := typingFeel(ui.TextInputBase(c, query)).Grow(1).FontSize(14).TextColor(ui.RGB(244, 244, 240)).
							Placeholder("Type a command…").PlaceholderColor(ui.RGBA(242, 242, 238, 0.35)).
							FocusRing(false).AutoFocus().Label("Search commands")
						blockCaret(c, in, *query, 14, 0, tk.Gray(ui.RGB(18, 18, 17), 0.14))
					})
					q := strings.ToLower(*query)
					list := ui.Column(c).FillWidth().Gap(2)
					hov := ui.Local(list, "hover", func() int { return -1 })
					first := -1
					list.Children(func() {
						hovered := -1
						for i, cmd := range commands {
							if q != "" && !strings.Contains(strings.ToLower(cmd), q) {
								continue
							}
							if first < 0 {
								first = i
							}
							e := ui.ButtonBase(c).FillWidth().Padding(8, 10).Radius(3).Justify(ui.Start).FocusRing(false).Cursor(ui.CursorPointer)
							if e.Hovered() || e.Focused() {
								hovered = i
							}
							col := ui.RGBA(242, 242, 238, 0.58)
							if i == *hov || (*hov < 0 && i == first) {
								e.Background(ui.Oklch(0.95, 0, 0)).Shadow(0, 0, 10, 0, ui.Oklch(0.95, 0, 0).Alpha(0.4))
								col = ui.Oklch(0.18, 0, 0)
							}
							e.Children(func() {
								ui.Text(c, strings.ToUpper(cmd)).TextColor(col).LetterSpacing(0.6).SingleLine()
							})
							if e.Clicked() {
								ran = i
							}
						}
						*hov = hovered
					})
					if panel.Shortcut(0, ui.KeyEnter) && first >= 0 {
						ran = first
					}
				})
			})
		})
	})
	if ran >= 0 {
		*open = false
	}
	return ran
}

// DatePicker is a date field on black glass with a calendar key; the key
// opens a DateSetter in a bezel beside it. It returns whether the date
// changed this frame.
func DatePicker(c *ui.Context, label string, date *time.Time) bool {
	tk := theme.TokensOf(c)
	changed := false
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		field := glass(ui.Row(c), tk).FillWidth().Height(42).Padding(0, 6, 0, 16).AlignItems(ui.Center)
		open := ui.Local(field, "open", func() bool { return false })
		field.Children(func() {
			ui.Text(c, date.Format("2006-01-02")).FontSize(14).Grow(1).FontFeatures("tnum")
			b := ui.ButtonBase(c).Size(30, 30).Radius(999).Center().Label("Choose date").
				Cursor(ui.CursorPointer).TextColor(ui.RGB(185, 185, 180)).FocusRingColor(tk.KeyFace)
			if b.Hovered() {
				b.TextColor(ui.RGB(242, 242, 238))
			}
			b.Children(func() { ui.Icon(c, IconCalendar).Size(14, 14) })
			if b.Clicked() {
				*open = !*open
			}
		})
		openFlagFeel(open)
		ui.PopoverBase(c, field, open, func(panel ui.Element) {
			bezel(panel.Width(400).Margin(14, 0, 0, 0).Padding(14), tk).Children(func() {
				changed = DateSetter(c, label, date)
			})
		})
	})
	return changed
}

// TableColumn is a column of a DataTable.
type TableColumn struct {
	Label string
	// Width is the column's width; 0 makes it share the room left.
	Width float32
	// Strong prints the column in ink, Muted dim, Mono as code.
	Strong, Muted bool
}

// DataTable is rows under printed headings, each with a check key that
// selects it, the selected rows tinted. cell builds row r's column i.
// selected holds whether each row is selected; it grows to rows.
func DataTable(c *ui.Context, columns []TableColumn, rows int, cell func(r, i int), selected *[]bool) ui.Element {
	tk := theme.TokensOf(c)
	for len(*selected) < rows {
		*selected = append(*selected, false)
	}
	checkKey := func(on bool, name string) bool {
		b := ui.ButtonBase(c).Size(22, 22).Radius(7).Center().Label(name).Role(ui.RoleCheckBox).Checked(on).
			Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace)
		lightKey(b, tk, keyDown(c, b))
		b.Children(func() { keyLamp(c, tk, on) })
		return b.Clicked()
	}
	cells := func(e ui.Element, build func(i int)) {
		e.FillWidth().AlignItems(ui.Center).Children(func() {
			for i, col := range columns {
				s := ui.Row(c).Padding(10, 12).AlignItems(ui.Center).Gap(8)
				if col.Width > 0 {
					s.Width(col.Width)
				} else {
					s.Grow(1).Basis(0)
				}
				s.Children(func() { build(i) })
			}
		})
	}
	return ui.Column(c).FillWidth().FontSize(11).Role(ui.RoleTable).Children(func() {
		all := rows > 0
		for _, s := range (*selected)[:rows] {
			all = all && s
		}
		cells(ui.Row(c).BorderWidth(0, 0, 1, 0).BorderColor(tk.Hair), func(i int) {
			if i == 0 && checkKey(all, "Select all") {
				for r := range rows {
					(*selected)[r] = !all
				}
			}
			if columns[i].Label != "" {
				printed(ui.Text(c, strings.ToUpper(columns[i].Label)), 10).TextColor(tk.Dim)
			}
		})
		for r := range rows {
			row := ui.Row(c).BorderWidth(0, 0, 1, 0).BorderColor(tk.Gray(ui.RGB(226, 224, 218), 0.33)).Role(ui.RoleRow)
			if (*selected)[r] {
				row.Background(tk.KeyFace.Alpha(0.08))
			}
			cells(row, func(i int) {
				if i == 0 && checkKey((*selected)[r], "Select row") {
					(*selected)[r] = !(*selected)[r]
				}
				col := columns[i]
				ui.Row(c).Grow(1).Gap(8).AlignItems(ui.Center).Children(func() {
					switch {
					case col.Muted:
						ui.Row(c).TextColor(tk.Dim).Children(func() { cell(r, i) })
					case col.Strong:
						ui.Row(c).FontWeight(500).Children(func() { cell(r, i) })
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
func ProfileCardPlate(c *ui.Context, name, bio, status string) ui.Element {
	tk := theme.TokensOf(c)
	return lcdPlate(ui.Column(c).Width(268).Padding(14, 16).Radius(10), tk, 5).Children(func() {
		ProfileCard(c, name, bio, status)
	})
}
