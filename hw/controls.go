package hw

import (
	"fmt"
	"strings"

	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// glassAttr returns the black glass style of the kit's fields.
func glassAttr(tk *theme.Tokens) s.Attr {
	return s.Of(
		s.Radius(tk.FieldRadius),
		s.Background(s.RGB(9, 9, 8)),
		s.Shadow(
			inSh(0, 0, 0, 1, s.RGBA(255, 255, 255, 0.05)),
			inSh(0, 0, 10, 2, s.RGBA(255, 255, 255, 0.07)),
			inSh(0, 1, 0, 0, s.RGBA(255, 255, 255, 0.08)),
			inSh(0, -1, 0, 0, s.RGBA(0, 0, 0, 0.54)),
			sh(0, 1, 0, 0, tk.Emboss(1)),
			sh(0, 2, 6, -2, s.RGBA(0, 0, 0, 0.224)),
		),
		s.TextColor(tk.GlassText),
		s.CaretColor(tk.KeyGlow),
		s.SelectionColor(tk.KeyGlow.Alpha(0.3)),
		s.PlaceholderColor(s.RGBA(244, 244, 240, 0.4)),
	)
}

// TextArea is a labeled multi-line text input on black glass.
func TextArea(label string, value *ui.Signal[string], placeholder string) *ui.TextAreaElement {
	var in *ui.TextAreaElement
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		// Lines wrap where a drawn block can't follow them: the caret is the
		// field's own, as wide as a character.
		in = ui.TextAreaBase(value)
		if placeholder != "" {
			in.Placeholder(placeholder)
		}
		typingFeel(in.Element)
		in.FocusRingColor(s.Palette.Focus).Style(
			s.Width(s.Fill), s.MinHeight(96), s.Padding(12, 16), s.FontSize(14),
			s.CaretWidth(14*0.6),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(glassAttr(tk), s.CaretColor(caretColor(tk)))
			}),
		)
	})
	return in
}

// Stepper is a number on a small recessed screen between minus and plus
// keys, from lo to hi by step.
func Stepper(label string, value *ui.Signal[float64], lo, hi, step float64) ui.Element {
	if step <= 0 {
		step = 1
	}
	return ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			key := func(ic *ui.SVG, name string, d float64) {
				b := ui.ButtonBase().Label(name).Disabled(func() bool {
					v := value.Get() + d
					return v < lo || v > hi
				})
				StyleButton(b, "", ButtonProps{Icon: ic}).Style(
					s.Width(44), s.Height(44), s.MinWidth(0), s.Padding(0),
				)
				repeating(b, func() {
					v := max(lo, min(hi, value.Peek()+d))
					value.Set(v)
				})
			}
			key(IconMinus, "Decrease", -step)
			ui.Box().Style(
				s.Grow(1), s.Height(44), s.Radius(10),
				s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr { return wellAttr(theme.TokensOf()) }),
			).Children(func() {
				ui.Text(func() string { return formatNumber(value.Get(), step) }).Style(
					s.FontSize(26), s.FontWeight(s.Light), s.FontFeatures("tnum"), s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tk := theme.TokensOf()
						return s.Of(s.TextColor(tk.KeyInk), ui.TextShadow(0, 0, 8, tk.KeyInk.Alpha(0.35)))
					}),
				)
			})
			key(IconPlus, "Increase", step)
		})
	})
}

func formatNumber(v, step float64) string {
	if step == float64(int64(step)) {
		return fmt.Sprintf("%.0f", v)
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", v), "0"), ".")
}

// OTP is a one-time code entered into length slots, a character each, in
// two groups.
func OTP(label string, code *ui.Signal[string], length int) *ui.TextInputElement {
	if length <= 0 {
		length = 6
	}
	var in *ui.TextInputElement
	ui.Column().Style(s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		ui.Box().Children(func() {
			// One input takes the typing; the slots show it.
			in = ui.TextInputBase(code).MaxLength(length)
			typingFeel(in.Element)
			in.FocusRing(false).Label(label).Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.TextColor(s.Transparent), s.CaretColor(s.Transparent), s.SelectionColor(s.Transparent),
				s.ZIndex(1),
			)
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				half := (length + 1) / 2
				group := func(from, to int) {
					ui.Row().Style(s.Gap(4)).Children(func() {
						for i := from; i < to; i++ {
							i := i
							ui.Box().Style(
								s.Width(30), s.Height(40), s.Radius(10),
								s.Align(s.Center), s.Justify(s.Center),
								s.Dynamic(func() s.Attr {
									tk := theme.TokensOf()
									chars := []rune(code.Get())
									shadows := []s.BoxShadow{
										inSh(0, 1, 3, 0, tk.Cast(0.1)),
										inSh(0, 0, 0, 1, tk.Cast(0.03)),
									}
									if in.Focused() && i == min(len(chars), length-1) {
										shadows = append(shadows, inSh(0, 0, 0, 2, tk.KeyFace))
									}
									return s.Of(s.Background(tk.Well), s.Shadow(shadows))
								}),
							).Children(func() {
								ui.Text(func() string {
									chars := []rune(code.Get())
									if i < len(chars) {
										return string(chars[i])
									}
									return ""
								}).Style(
									s.FontSize(14),
									s.Dynamic(func() s.Attr {
										tk := theme.TokensOf()
										return ui.TextShadow(0, 1, 0, tk.Pick(s.RGBA(255, 255, 255, 0.8), s.Transparent))
									}),
								)
							})
						}
					})
				}
				group(0, half)
				ui.Text("–").Style(s.TextColor(s.Palette.TextMuted))
				group(half, length)
			})
		})
	})
	return in
}

// Toggle is a light key with an LED in its corner, lit while on, showing an
// icon or a legend.
func Toggle(label string, icon *ui.SVG, on *ui.Signal[bool]) ui.Element {
	t := ui.ToggleBase(on)
	t.OnChange(tick)
	if icon != nil {
		t.Label(label)
	}
	down := keyDown(t)
	t.FocusRingColor(s.Palette.Focus).Style(
		s.Width(44), s.Height(44), s.Radius(10),
		s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.TextColor(s.Palette.Text),
		s.Dynamic(func() s.Attr {
			return lightKeyAttr(theme.TokensOf(), down.Get())
		}),
	).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(16), s.Height(16))
		} else {
			upperText(label).Style(printedAttr(10))
		}
		keyLamp(on.Get).Style(s.Position(s.Absolute), s.Top(6), s.Right(6))
	})
	return t
}

// ToggleOption is a key of a ToggleGroup: an icon, named by its label for
// assistive technology, or the label printed on the key.
type ToggleOption struct {
	Label string
	Icon  *ui.SVG
}

// ToggleGroup is a row of Toggle keys of which one is on, chosen into
// selected.
func ToggleGroup(options []ToggleOption, selected *ui.Signal[int]) ui.Element {
	return ui.Row().Role(ui.RoleToolbar).Style(s.Gap(6)).Children(func() {
		for i, o := range options {
			i, o := i, o
			b := ui.ButtonBase().Checked(func() bool { return selected.Get() == i }).
				OnClick(func() {
					if selected.Peek() != i {
						selected.Set(i)
						tick()
					}
				})
			if o.Icon != nil {
				b.Label(o.Label)
			}
			down := keyDown(b)
			b.FocusRingColor(s.Palette.Focus).Style(
				s.Width(44), s.Height(44), s.Radius(10),
				s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer), s.TextColor(s.Palette.Text),
				s.Dynamic(func() s.Attr {
					return lightKeyAttr(theme.TokensOf(), down.Get())
				}),
			).Children(func() {
				if o.Icon != nil {
					ui.Icon(o.Icon).Style(s.Width(16), s.Height(16))
				} else {
					upperText(o.Label).Style(printedAttr(10))
				}
				keyLamp(func() bool { return selected.Get() == i }).Style(
					s.Position(s.Absolute), s.Top(6), s.Right(6),
				)
			})
		}
	})
}

// RadioGroup chooses one of options into selected: light keys in a row,
// each with its legend and an LED in its corner, lit for the chosen one.
func RadioGroup(label string, options []string, selected *ui.Signal[int]) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		if label != "" {
			Label(label)
		}
		ui.Row().Role(ui.RoleRadioGroup).Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			for i, o := range options {
				i, o := i, o
				r := ui.RadioBase(selected, i)
				r.OnChange(tick)
				down := keyDown(r)
				r.FocusRingColor(s.Palette.Focus).Style(
					s.Grow(1), s.Basis(0), s.Height(48), s.Radius(10),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						return lightKeyAttr(theme.TokensOf(), down.Get())
					}),
				).Children(func() {
					ui.Box().Style(
						s.Position(s.Absolute), s.Top(8), s.Left(8),
						s.Width(6), s.Height(6), s.Radius(999),
						s.Dynamic(func() s.Attr {
							tk := theme.TokensOf()
							if selected.Get() == i {
								return s.Of(
									s.Background(tk.KeyLamp),
									s.Shadow(sh(0, 0, 4, 1, tk.KeyLamp.Alpha(0.5))),
								)
							}
							return s.Of(s.Background(tk.KeyLED), s.Shadow(s.BoxShadow{}))
						}),
					)
					upperText(o).Style(
						printedAttr(8), s.TextColor(s.Palette.Text),
						s.Margin(10, 0, 0, 0),
					)
				})
			}
		})
	})
}

// sectionRuleAttr styles a section of an accordion: printed hairlines
// above it, with an emboss.
func sectionRuleAttr(tk *theme.Tokens, lastClosed bool) s.Attr {
	bw := s.BorderWidth(1, 0, 0, 0)
	if lastClosed {
		bw = s.BorderWidth(1, 0, 1, 0)
	}
	return s.Of(
		bw,
		s.BorderColor(tk.Gray(s.RGBA(0, 0, 0, 0.08), 0.15)),
		s.Shadow(inSh(0, 1, 0, 0, tk.Emboss(0.8))),
	)
}

// AccordionItem is a section of an Accordion.
type AccordionItem struct {
	Label string
	// Open, when set, controls whether the section is open; if nil, the
	// section keeps its own signal starting closed.
	Open *ui.Signal[bool]
	Body func()
}

// Accordion stacks sections that open and close, each a printed numbered
// header with a lamp lit while open, its body on a recessed plate.
func Accordion(items []AccordionItem) ui.Element {
	acc := ui.AccordionBase()
	return acc.Root.Style(s.Width(s.Fill)).Children(func() {
		for i, it := range items {
			open := it.Open
			if open == nil {
				open = ui.NewSignal(false)
			}
			section(fmt.Sprintf("%02d", i+1), it.Label, acc.Item(open), open, it.Body, i == len(items)-1)
		}
	})
}

// Collapsible is one section behind a printed header that shows and hides
// it.
func Collapsible(title string, open *ui.Signal[bool], body func()) ui.Element {
	var e ui.Element
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		e = section("", title, ui.CollapsibleBase(open), open, body, true)
	})
	return e
}

func section(number, title string, item *ui.CollapsibleParts, open *ui.Signal[bool], body func(), last bool) ui.Element {
	tr := item.Trigger
	watchInt(func() int { return boolInt(open.Get()) }, tick)
	tr.FocusRingOffset(-2).FocusRingColor(s.Palette.Focus).Style(
		s.Width(s.Fill), s.Height(46), s.Padding(0, 4, 0, 2), s.Gap(14),
		s.Align(s.Center), s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			return sectionRuleAttr(theme.TokensOf(), last && !open.Get())
		}),
	).Children(func() {
		if number != "" {
			ui.Text(number).Style(
				printedAttr(9),
				s.TextColor(func() s.Color {
					return theme.TokensOf().Gray(s.RGB(168, 167, 162), 0.62)
				}),
			)
		}
		upperText(title).Style(printedAttr(9), s.TextColor(s.Palette.Text), s.Grow(1))
		lamp(open.Get, func(tk *theme.Tokens) s.Color { return tk.KeyLamp })
	})
	item.Panel(func(panel ui.Element) {
		panel.Style(s.Width(s.Fill))
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(14, 16), s.Margin(0, 0, 14, 0), s.Radius(10),
			s.Dynamic(func() s.Attr {
				tk := theme.TokensOf()
				return s.Of(
					s.Background(tk.Gray(s.RGB(237, 237, 235), 0.225)),
					s.Shadow(
						inSh(0, 1, 3, 0, tk.Cast(0.1)),
						inSh(0, 0, 0, 1, tk.Cast(0.03)),
						sh(0, 1, 0, 0, tk.Emboss(1)),
					),
					s.TextColor(tk.Gray(s.RGB(95, 94, 89), 0.78)),
				)
			}),
		).Children(body)
	})
	return tr
}
