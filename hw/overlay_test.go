package hw_test

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// snap writes the tester's frame to $SNAP_DIR/name.png when SNAP_DIR is set,
// to look at what a test opened, on the dark body when SNAP_DARK is set.
func snap(t *testing.T, tt *ui.Tester, name string) {
	dir := os.Getenv("SNAP_DIR")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, tt.Image())
}

func skin(view func()) func() {
	if os.Getenv("SNAP_DARK") != "" {
		theme.Default().SetAppearance(theme.Dark)
	}
	return func() {
		theme.Default().Apply()
		hw.Root(func() {
			ui.Column().Style(s.Width(380), s.Gap(16), s.Padding(20)).Children(view)
		})
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDialog(t *testing.T) {
	open := ui.NewSignal(false)
	answer := 0
	tt := scaled(ui.NewTester(skin(func() {
		hw.Button("Open", hw.ButtonProps{}).OnClick(func() {
			open.Set(true)
		})
		hw.Dialog(open, hw.DialogProps{
			Title:     "Delete track?",
			Confirm:   "Delete",
			Danger:    true,
			OnConfirm: func() { answer = 1 },
			OnCancel:  func() { answer = -1 },
		})
	}), 420, 500))
	t.Cleanup(tt.Close)
	must(t, tt.Click("OPEN"))
	if !tt.HasText("DELETE TRACK?") {
		t.Fatalf("dialog not open: %q", tt.Texts())
	}
	snap(t, tt, "dialog")
	must(t, tt.Click("DELETE"))
	if answer != 1 || open.Peek() {
		t.Errorf("answer %d, open %v", answer, open.Peek())
	}
	checkClean(t, tt)
}

func TestMenubar(t *testing.T) {
	wrap := ui.NewSignal(false)
	mi, ii := -1, -1
	tt := scaled(ui.NewTester(skin(func() {
		hw.Menubar([]hw.MenubarMenu{
			{Label: "File", Items: []hw.MenuItem{{Label: "New"}, {Label: "Open"}}},
			{Label: "Edit", Items: []hw.MenuItem{{Label: "Wrap", Checked: wrap}}},
		}, func(m, i int) {
			mi, ii = m, i
		})
	}), 420, 400))
	t.Cleanup(tt.Close)
	must(t, tt.Click("FILE"))
	snap(t, tt, "menu")
	must(t, tt.Click("OPEN"))
	if mi != 0 || ii != 1 {
		t.Errorf("chose %d, %d", mi, ii)
	}
	must(t, tt.Click("EDIT"))
	must(t, tt.Click("WRAP"))
	if !wrap.Peek() {
		t.Error("check item did not toggle")
	}
	checkClean(t, tt)
}

func TestCombobox(t *testing.T) {
	fruit := ui.NewSignal("")
	tt := scaled(ui.NewTester(skin(func() {
		hw.Combobox("Fruit", []string{"Apple", "Banana", "Cherry"}, fruit)
	}), 420, 400))
	t.Cleanup(tt.Close)
	must(t, tt.Click("Fruit"))
	tt.Type("ban")
	snap(t, tt, "combobox")
	if !tt.HasText("BANANA") || tt.HasText("APPLE") {
		t.Errorf("filtered options: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if fruit.Peek() != "Banana" {
		t.Errorf("fruit = %q", fruit.Peek())
	}
	checkClean(t, tt)
}

func TestCommandPalette(t *testing.T) {
	open := ui.NewSignal(false)
	ran := -1
	tt := scaled(ui.NewTester(skin(func() {
		hw.CommandTrigger("Search…", "⌘K").OnClick(func() {
			open.Set(true)
		})
		hw.CommandPalette(open, []string{"New file", "Open recent", "Settings"}, func(i int) {
			ran = i
		})
	}), 460, 500))
	t.Cleanup(tt.Close)
	must(t, tt.Click("SEARCH…"))
	tt.Type("set")
	snap(t, tt, "palette")
	if tt.HasText("NEW FILE") {
		t.Errorf("not filtered: %q", tt.Texts())
	}
	must(t, tt.Click("SETTINGS"))
	if ran != 2 || open.Peek() {
		t.Errorf("ran %d, open %v", ran, open.Peek())
	}
	checkClean(t, tt)
}

func TestPickers(t *testing.T) {
	page, city, plan := ui.NewSignal(2), ui.NewSignal(0), ui.NewSignal(0)
	date := ui.NewSignal(time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC))
	tt := scaled(ui.NewTester(skin(func() {
		hw.Pagination(page, 9)
		hw.Select("City", []string{"Berlin", "Paris", "Tokyo"}, city)
		hw.RadioGroup("Plan", []string{"Free", "Pro"}, plan)
		hw.Accordion([]hw.AccordionItem{
			{Label: "General", Body: func() { ui.Text("general body") }},
			{Label: "Advanced", Body: func() { ui.Text("advanced body") }},
		})
		hw.DateSetter("Date", date)
	}), 420, 1000))
	t.Cleanup(tt.Close)
	must(t, tt.Click("3"))
	must(t, tt.Click("Paris"))
	must(t, tt.Click("PRO"))
	must(t, tt.Click("ADVANCED"))
	tt.Advance(time.Second)
	if page.Peek() != 3 || city.Peek() != 1 || plan.Peek() != 1 || !tt.HasText("advanced body") {
		t.Errorf("page %d city %d plan %d texts %q", page.Peek(), city.Peek(), plan.Peek(), tt.Texts())
	}
	// The month field steps from January 31 to February 28.
	must(t, tt.Click("SET"))
	tt.Key(0, ui.KeyUp)
	if date.Peek().Month() != time.February || date.Peek().Day() != 28 {
		t.Errorf("date = %v", date.Peek())
	}
	checkClean(t, tt)
}

func scaled(tt *ui.Tester) *ui.Tester {
	tt.SetScale(2)
	return tt
}
