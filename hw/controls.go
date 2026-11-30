package hw

import (
	"fmt"
	"strings"

	"github.com/akring/spec01-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// glass gives e the black glass of the kit's fields.
func glass(e ui.Element, tk *theme.Tokens) ui.Element {
	return e.Radius(tk.FieldRadius).Background(ui.RGB(9, 9, 8)).
		InsetShadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.05)).
		InsetShadow(0, 0, 10, 2, ui.RGBA(255, 255, 255, 0.07)).
		InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.08)).
		InsetShadow(0, -1, 0, 0, ui.RGBA(0, 0, 0, 0.54)).
		Shadow(0, 1, 0, 0, tk.Emboss(1)).
		Shadow(0, 2, 6, -2, ui.RGBA(0, 0, 0, 0.224)).
		TextColor(tk.GlassText).CaretColor(tk.KeyGlow).
		SelectionColor(tk.KeyGlow.Alpha(0.3)).PlaceholderColor(ui.RGBA(244, 244, 240, 0.4)).
		FocusRingColor(tk.KeyFace)
}

// TextArea is a labeled multi-line text input on black glass.
func TextArea(c *ui.Context, label string, value *string, placeholder string) ui.Element {
	tk := theme.TokensOf(c)
	var in ui.Element
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		// Lines wrap where a drawn block can't follow them: the caret is the
		// field's own, as wide as a character.
		in = glass(typingFeel(ui.TextAreaBase(c, value)), tk).FillWidth().MinHeight(96).Padding(12, 16).FontSize(14).
			CaretWidth(14 * 0.6).CaretColor(caretColor(tk))
		if placeholder != "" {
			in.Placeholder(placeholder)
		}
	})
	return in
}

// Stepper is a number on a small recessed screen between minus and plus
// keys, from lo to hi by step. It returns whether the value changed.
func Stepper(c *ui.Context, label string, value *float64, lo, hi, step float64) bool {
	tk := theme.TokensOf(c)
	if step <= 0 {
		step = 1
	}
	changed := false
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			key := func(ic *ui.SVG, name string, d float64) {
				b := ui.ButtonBase(c).Label(name).Disabled(*value+d < lo || *value+d > hi)
				StyleButton(c, b, "", ButtonProps{Icon: ic}).Size(44, 44).MinWidth(0).PaddingX(0)
				if repeating(c, b) {
					*value = max(lo, min(hi, *value+d))
					changed = true
				}
			}
			key(IconMinus, "Decrease", -step)
			well(ui.Box(c).Grow(1).Height(44).Radius(10).Center(), tk).Children(func() {
				ui.Text(c, formatNumber(*value, step)).FontSize(26).FontWeight(300).FontFeatures("tnum").
					TextColor(tk.KeyInk).TextShadow(0, 0, 8, tk.KeyInk.Alpha(0.35)).SingleLine()
			})
			key(IconPlus, "Increase", step)
		})
	})
	return changed
}

func formatNumber(v, step float64) string {
	if step == float64(int64(step)) {
		return fmt.Sprintf("%.0f", v)
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", v), "0"), ".")
}

// OTP is a one-time code entered into length slots, a character each, in
// two groups. It edits code and reports Changed as a text input does.
func OTP(c *ui.Context, label string, code *string, length int) ui.Element {
	tk := theme.TokensOf(c)
	if length <= 0 {
		length = 6
	}
	var in ui.Element
	ui.Column(c).Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		ui.Box(c).Children(func() {
			// One input takes the typing; the slots show it.
			in = typingFeel(ui.TextInputBase(c, code)).MaxLength(length).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				TextColor(ui.Transparent).CaretColor(ui.Transparent).SelectionColor(ui.Transparent).
				FocusRing(false).ZIndex(1).Label(label)
			focused := in.Focused()
			chars := []rune(*code)
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				half := (length + 1) / 2
				group := func(from, to int) {
					ui.Row(c).Gap(4).Children(func() {
						for i := from; i < to; i++ {
							slot := well(ui.Box(c).Size(30, 40).Radius(10).Center(), tk)
							if focused && i == min(len(chars), length-1) {
								slot.InsetShadow(0, 0, 0, 2, tk.KeyFace)
							}
							slot.Children(func() {
								if i < len(chars) {
									ui.Text(c, string(chars[i])).FontSize(14).
										TextShadow(0, 1, 0, tk.Pick(ui.RGBA(255, 255, 255, 0.8), ui.Transparent))
								}
							})
						}
					})
				}
				group(0, half)
				ui.Text(c, "–").TextColor(tk.Dim)
				group(half, length)
			})
		})
	})
	return in
}

// Toggle is a light key with an LED in its corner, lit while on, showing an
// icon or a legend. It toggles on and reports Changed.
func Toggle(c *ui.Context, label string, icon *ui.SVG, on *bool) ui.Element {
	tk := theme.TokensOf(c)
	t := ui.ToggleBase(c, on)
	if t.Changed() {
		tick()
	}
	if icon != nil {
		t.Label(label)
	}
	lightKey(t, tk, keyDown(c, t)).Size(44, 44).Radius(tk.KeyRadius).Center().
		Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace).TextColor(tk.Ink)
	return t.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(16, 16)
		} else {
			printed(ui.Text(c, strings.ToUpper(label)), 10)
		}
		keyLamp(c, tk, *on).Absolute().Top(6).Right(6)
	})
}

// ToggleOption is a key of a ToggleGroup: an icon, named by its label for
// assistive technology, or the label printed on the key.
type ToggleOption struct {
	Label string
	Icon  *ui.SVG
}

// ToggleGroup is a row of Toggle keys of which one is on, chosen into
// selected.
func ToggleGroup(c *ui.Context, options []ToggleOption, selected *int) ui.Element {
	return ui.Row(c).Gap(6).Role(ui.RoleToolbar).Children(func() {
		for i, o := range options {
			on := i == *selected
			if Toggle(c, o.Label, o.Icon, &on).Changed() && on {
				*selected = i
			}
		}
	})
}

// RadioGroup chooses one of options into selected: light keys in a row,
// each with its legend and an LED in its corner, lit for the chosen one.
func RadioGroup(c *ui.Context, label string, options []string, selected *int) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Column(c).FillWidth().Gap(8).Children(func() {
		if label != "" {
			Label(c, label)
		}
		ui.Row(c).FillWidth().Gap(8).Role(ui.RoleRadioGroup).Children(func() {
			for i, o := range options {
				r := ui.RadioBase(c, selected, i)
				if r.Changed() {
					tick()
				}
				lightKey(r, tk, keyDown(c, r)).Grow(1).Basis(0).Height(48).Radius(tk.KeyRadius).Center().
					Cursor(ui.CursorPointer).FocusRingColor(tk.KeyFace).Children(func() {
					d := ui.Box(c).Absolute().Top(8).Left(8).Size(6, 6).Radius(999)
					if i == *selected {
						d.Background(tk.KeyLamp).Shadow(0, 0, 4, 1, tk.KeyLamp.Alpha(0.5))
					} else {
						d.Background(tk.KeyLED)
					}
					printed(ui.Text(c, strings.ToUpper(o)), 8).TextColor(tk.Ink).Margin(10, 0, 0, 0)
				})
			}
		})
	})
}

// sectionRule styles e as a section of an accordion: printed hairlines
// above it, with an emboss.
func sectionRule(e ui.Element, tk *theme.Tokens, last bool) ui.Element {
	e.BorderWidth(1, 0, 0, 0).BorderColor(tk.Gray(ui.RGBA(0, 0, 0, 0.08), 0.15)).InsetShadow(0, 1, 0, 0, tk.Emboss(0.8))
	if last {
		e.BorderWidth(1, 0, 1, 0)
	}
	return e
}

// AccordionItem is a section of an Accordion.
type AccordionItem struct {
	Label string
	Body  func()
}

// Accordion stacks sections that open and close, each a printed numbered
// header with a lamp lit while open, its body on a recessed plate. open
// holds whether each section is open; it grows to the number of items.
func Accordion(c *ui.Context, items []AccordionItem, open *[]bool) ui.Element {
	for len(*open) < len(items) {
		*open = append(*open, false)
	}
	acc := ui.AccordionBase(c)
	return acc.Root.FillWidth().Children(func() {
		for i, it := range items {
			section(c, fmt.Sprintf("%02d", i+1), it.Label, acc.Item(&(*open)[i]), it.Body, i == len(items)-1)
		}
	})
}

// Collapsible is one section behind a printed header that shows and hides
// it.
func Collapsible(c *ui.Context, title string, open *bool, body func()) ui.Element {
	var e ui.Element
	ui.Column(c).FillWidth().Children(func() {
		e = section(c, "", title, ui.CollapsibleBase(c, open), body, true)
	})
	return e
}

func section(c *ui.Context, number, title string, item ui.CollapsibleParts, body func(), last bool) ui.Element {
	tk := theme.TokensOf(c)
	tr := item.Trigger
	if tr.Clicked() {
		tick()
	}
	sectionRule(tr, tk, last && item.Progress() == 0)
	tr.FillWidth().Height(46).Padding(0, 4, 0, 2).Gap(14).AlignItems(ui.Center).
		Cursor(ui.CursorPointer).FocusRingOffset(-2).FocusRingColor(tk.KeyFace).Children(func() {
		if number != "" {
			printed(ui.Text(c, number), 9).TextColor(tk.Gray(ui.RGB(168, 167, 162), 0.62))
		}
		printed(ui.Text(c, strings.ToUpper(title)), 9).TextColor(tk.Ink).Grow(1)
		lamp(c, tk, item.Progress() > 0.5, tk.KeyLamp)
	})
	item.Panel(func() {
		well(ui.Column(c).FillWidth().Padding(14, 16).Margin(0, 0, 14, 0).Radius(10), tk).
			Background(tk.Gray(ui.RGB(237, 237, 235), 0.225)).Shadow(0, 1, 0, 0, tk.Emboss(1)).
			TextColor(tk.Gray(ui.RGB(95, 94, 89), 0.78)).Children(body)
	})
	return tr
}
