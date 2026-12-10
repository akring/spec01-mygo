package main

import (
	"time"

	"github.com/akring/spec01-mygo/hw"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type overlayState struct {
	dialog, drawer, palette *ui.Signal[bool]
	fruit                   *ui.Signal[string]
	date                    *ui.Signal[time.Time]
	wrap                    *ui.Signal[bool]
	rows                    *ui.Set[int]
}

var ovs = &overlayState{
	dialog: ui.NewSignal(false), drawer: ui.NewSignal(false), palette: ui.NewSignal(false),
	fruit: ui.NewSignal(""),
	date:  ui.NewSignal(time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)),
	wrap:  ui.NewSignal(true),
	rows:  ui.NewSet(0),
}

var deployments = [][]string{{"api", "Ready", "main", "2h"}, {"web", "Building", "dev", "5m"}}

func overlaysPage() {
	ui.Box().Style(galleryGrid).Children(func() {
		hw.DialogPanel(hw.DialogProps{Title: "Delete track?", Description: "This removes it from the playlist.", Confirm: "Delete"})
		ui.Column().Style(s.Gap(24)).Children(func() {
			hw.PopoverPanel(hw.PopoverProps{Title: "Share", Description: "Anyone with the link can view.", Actions: func() {
				hw.Button("Close", hw.ButtonProps{}).Style(s.Height(32))
				hw.Button("Copy", hw.ButtonProps{Tone: hw.Primary}).Style(s.Height(32))
			}})
			hw.ToastCard("Saved", "Your changes are stored.", func() { hw.Button("Undo", hw.ButtonProps{}).Style(s.Height(32)) })
		})
		ui.Column().Style(s.Gap(24)).Children(func() {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				hw.Menu("More", []string{"Rename", "Duplicate", "Archive"}, nil)
				b := hw.Button("B", hw.ButtonProps{})
				hw.Tooltip(b, "Bold")
				hw.Button("Dialog", hw.ButtonProps{}).OnClick(func() { ovs.dialog.Set(true) })
				hw.Button("Drawer", hw.ButtonProps{}).OnClick(func() { ovs.drawer.Set(true) })
			})
			hw.Menubar([]hw.MenubarMenu{
				{Label: "File", Items: []hw.MenuItem{{Label: "New"}, {Label: "Open"}}},
				{Label: "Edit", Items: []hw.MenuItem{{Label: "Undo"}, {Label: "Wrap", Checked: ovs.wrap}}},
				{Label: "View", Items: []hw.MenuItem{{Label: "Zoom in"}}},
			}, nil)
			hw.ContextMenu("Right-click here", []string{"Copy", "Paste"}, nil)
		})
		ui.Column().Style(s.Gap(24)).Children(func() {
			hw.ProfileCardPlate("Ada Lovelace", "Wrote the first program.", "@ada · online")
			hw.Combobox("Fruit", []string{"Apple", "Banana", "Cherry"}, ovs.fruit)
			hw.DatePicker("Due", ovs.date)
		})
		hw.DrawerPanel(hw.DrawerProps{Title: "Filters", Description: "Narrow the list.", Confirm: "Apply", Cancel: "Reset",
			Body: func() { ui.Text("content") }})
		ui.Column().Style(s.Gap(24)).Children(func() {
			hw.CommandTrigger("Search…", "⌘K").OnClick(func() { ovs.palette.Set(true) })
		})
	})
	ui.Column().Style(s.Padding(0, 24, 24, 24), s.Width(s.Fill)).Children(func() {
		hw.DataTable([]hw.TableColumn{
			{Width: 46}, {Label: "Deployment", Strong: true}, {Label: "Status"}, {Label: "Branch"}, {Label: "Age", Muted: true, Width: 80},
		}, len(deployments), func(r, i int) {
			switch i {
			case 0:
			case 2:
				tone := hw.Success
				if deployments[r][1] != "Ready" {
					tone = hw.Warning
				}
				hw.Badge(deployments[r][1], tone)
			default:
				ui.Text(deployments[r][map[int]int{1: 0, 3: 2, 4: 3}[i]])
			}
		}, ovs.rows)
	})
	hw.Dialog(ovs.dialog, hw.DialogProps{Title: "Delete track?", Description: "This removes it from the playlist.", Confirm: "Delete", Danger: true})
	hw.Drawer(ovs.drawer, hw.DrawerProps{Title: "Filters", Description: "Narrow the list."})
	hw.CommandPalette(ovs.palette, []string{"New file", "Open recent", "Settings"}, nil)
	hw.Toaster()
}
