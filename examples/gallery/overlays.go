package main

import (
	"time"

	"github.com/akring/spec01-mygo/hw"
	"github.com/egoist/mygo/ui"
)

type overlayState struct {
	dialog, drawer, palette bool
	fruit                   string
	date                    time.Time
	wrap                    bool
	rows                    []bool
}

var ovs = &overlayState{date: time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC), wrap: true, rows: []bool{true}}

var deployments = [][]string{{"api", "Ready", "main", "2h"}, {"web", "Building", "dev", "5m"}}

func overlaysPage(c *ui.Context) {
	ui.Grid(c).Columns(2).FillWidth().AlignItems(ui.Start).GapX(48).GapY(32).Padding(24).Children(func() {
		hw.DialogPanel(c, hw.DialogProps{Title: "Delete track?", Description: "This removes it from the playlist.", Confirm: "Delete"})
		ui.Column(c).Gap(24).Children(func() {
			hw.PopoverPanel(c, hw.PopoverProps{Title: "Share", Description: "Anyone with the link can view.", Actions: func() {
				hw.Button(c, "Close", hw.ButtonProps{}).Height(32)
				hw.Button(c, "Copy", hw.ButtonProps{Tone: hw.Primary}).Height(32)
			}})
			hw.ToastCard(c, "Saved", "Your changes are stored.", func() { hw.Button(c, "Undo", hw.ButtonProps{}).Height(32) })
		})
		ui.Column(c).Gap(24).Children(func() {
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				hw.Menu(c, "More", []string{"Rename", "Duplicate", "Archive"})
				b := hw.Button(c, "B", hw.ButtonProps{})
				hw.Tooltip(c, b, "Bold")
				if hw.Button(c, "Dialog", hw.ButtonProps{}).Clicked() {
					ovs.dialog = true
				}
				if hw.Button(c, "Drawer", hw.ButtonProps{}).Clicked() {
					ovs.drawer = true
				}
			})
			hw.Menubar(c, []hw.MenubarMenu{
				{Label: "File", Items: []hw.MenuItem{{Label: "New"}, {Label: "Open"}}},
				{Label: "Edit", Items: []hw.MenuItem{{Label: "Undo"}, {Label: "Wrap", Checked: &ovs.wrap}}},
				{Label: "View", Items: []hw.MenuItem{{Label: "Zoom in"}}},
			})
			hw.ContextMenu(c, "Right-click here", []string{"Copy", "Paste"})
		})
		ui.Column(c).Gap(24).Children(func() {
			hw.ProfileCardPlate(c, "Ada Lovelace", "Wrote the first program.", "@ada · online")
			hw.Combobox(c, "Fruit", []string{"Apple", "Banana", "Cherry"}, &ovs.fruit)
			hw.DatePicker(c, "Due", &ovs.date)
		})
		hw.DrawerPanel(c, hw.DrawerProps{Title: "Filters", Description: "Narrow the list.", Confirm: "Apply", Cancel: "Reset",
			Body: func() { ui.Text(c, "content") }})
		ui.Column(c).Gap(24).Children(func() {
			if hw.CommandTrigger(c, "Search…", "⌘K").Clicked() {
				ovs.palette = true
			}
		})
	})
	ui.Column(c).Padding(0, 24, 24, 24).FillWidth().Children(func() {
		hw.DataTable(c, []hw.TableColumn{{Width: 46}, {Label: "Deployment", Strong: true}, {Label: "Status"}, {Label: "Branch"}, {Label: "Age", Muted: true, Width: 80}},
			len(deployments), func(r, i int) {
				switch i {
				case 0:
				case 2:
					tone := hw.Success
					if deployments[r][1] != "Ready" {
						tone = hw.Warning
					}
					hw.Badge(c, deployments[r][1], tone)
				default:
					ui.Text(c, deployments[r][map[int]int{1: 0, 3: 2, 4: 3}[i]])
				}
			}, &ovs.rows)
	})
	hw.Dialog(c, &ovs.dialog, hw.DialogProps{Title: "Delete track?", Description: "This removes it from the playlist.", Confirm: "Delete", Danger: true})
	hw.Drawer(c, &ovs.drawer, hw.DrawerProps{Title: "Filters", Description: "Narrow the list."})
	hw.CommandPalette(c, &ovs.palette, []string{"New file", "Open recent", "Settings"})
	hw.Toaster(c)
}
