package hw

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// The kit's icons, drawn on a 16×16 grid in a 1.5 DIP stroke of the
// current color, for keys and fields.
var (
	IconPlus         = icon(`<path d="M8 3v10M3 8h10"/>`)
	IconMinus        = icon(`<path d="M3 8h10"/>`)
	IconCheck        = icon(`<path d="M3 8.5l3.2 3L13 4.5"/>`)
	IconClose        = icon(`<path d="M4 4l8 8M12 4l-8 8"/>`)
	IconChevronDown  = icon(`<path d="M4 6l4 4 4-4"/>`)
	IconChevronUp    = icon(`<path d="M4 10l4-4 4 4"/>`)
	IconChevronLeft  = icon(`<path d="M10 4L6 8l4 4"/>`)
	IconChevronRight = icon(`<path d="M6 4l4 4-4 4"/>`)
	IconAlignLeft    = icon(`<path d="M2.5 4h11M2.5 8h7M2.5 12h9"/>`)
	IconAlignCenter  = icon(`<path d="M2.5 4h11M4.5 8h7M3.5 12h9"/>`)
	IconAlignRight   = icon(`<path d="M2.5 4h11M6.5 8h7M4.5 12h9"/>`)
	IconSearch       = icon(`<circle cx="7" cy="7" r="4"/><path d="M10 10l3.5 3.5"/>`)
	IconCopy         = icon(`<rect x="5.5" y="5.5" width="8" height="8" rx="1.5"/><path d="M10.5 3.5v-1h-8v8h1"/>`)
	IconCalendar     = icon(`<rect x="2.5" y="3.5" width="11" height="10" rx="1.5"/><path d="M2.5 7h11M5.5 2v3M10.5 2v3"/>`)
	IconMore         = icon(`<circle cx="3.5" cy="8" r="1" fill="currentColor"/><circle cx="8" cy="8" r="1" fill="currentColor"/><circle cx="12.5" cy="8" r="1" fill="currentColor"/>`)
	IconPlay         = icon(`<path d="M5 3.5v9l7.5-4.5z" fill="currentColor"/>`)
	IconPause        = icon(`<path d="M5.5 3.5v9M10.5 3.5v9"/>`)
	IconMenu         = icon(`<path d="M2.5 4.5h11M2.5 8h11M2.5 11.5h11"/>`)
)

func icon(body string) *ui.SVG {
	src := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">%s</svg>`, body)
	s, err := ui.ParseSVG([]byte(src))
	if err != nil {
		panic(err)
	}
	return s
}
