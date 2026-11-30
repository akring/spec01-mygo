package hw_test

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/akring/spec01-mygo/hw"
	"github.com/akring/spec01-mygo/theme"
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

func skin(view func(c *ui.Context)) func(c *ui.Context) {
	return func(c *ui.Context) {
		if os.Getenv("SNAP_DARK") != "" {
			theme.Default().SetAppearance(theme.Dark)
		}
		theme.Default().Apply(c)
		hw.Root(c, func() {
			ui.Column(c).Width(380).Gap(16).Padding(20).Children(func() { view(c) })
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
	open, answer := false, 0
	tt := scaled(ui.NewTester(skin(func(c *ui.Context) {
		if hw.Button(c, "Open", hw.ButtonProps{}).Clicked() {
			open = true
		}
		if a := hw.Dialog(c, &open, hw.DialogProps{Title: "Delete track?", Confirm: "Delete", Danger: true}); a != 0 {
			answer = a
		}
	}), 420, 500))
	must(t, tt.Click("OPEN"))
	if !tt.HasText("DELETE TRACK?") {
		t.Fatalf("dialog not open: %q", tt.Texts())
	}
	snap(t, tt, "dialog")
	must(t, tt.Click("DELETE"))
	if answer != 1 || open {
		t.Errorf("answer %d, open %v", answer, open)
	}
}

func TestMenubar(t *testing.T) {
	wrap := false
	mi, ii := -1, -1
	tt := scaled(ui.NewTester(skin(func(c *ui.Context) {
		if m, i := hw.Menubar(c, []hw.MenubarMenu{
			{Label: "File", Items: []hw.MenuItem{{Label: "New"}, {Label: "Open"}}},
			{Label: "Edit", Items: []hw.MenuItem{{Label: "Wrap", Checked: &wrap}}},
		}); m >= 0 {
			mi, ii = m, i
		}
	}), 420, 400))
	must(t, tt.Click("FILE"))
	snap(t, tt, "menu")
	must(t, tt.Click("OPEN"))
	if mi != 0 || ii != 1 {
		t.Errorf("chose %d, %d", mi, ii)
	}
	must(t, tt.Click("EDIT"))
	must(t, tt.Click("WRAP"))
	if !wrap {
		t.Error("check item did not toggle")
	}
}

func TestCombobox(t *testing.T) {
	fruit := ""
	tt := scaled(ui.NewTester(skin(func(c *ui.Context) {
		hw.Combobox(c, "Fruit", []string{"Apple", "Banana", "Cherry"}, &fruit)
	}), 420, 400))
	must(t, tt.Click("Fruit"))
	tt.Type("ban")
	snap(t, tt, "combobox")
	if !tt.HasText("BANANA") || tt.HasText("APPLE") {
		t.Errorf("filtered options: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if fruit != "Banana" {
		t.Errorf("fruit = %q", fruit)
	}
}

func TestCommandPalette(t *testing.T) {
	open, ran := false, -1
	tt := scaled(ui.NewTester(skin(func(c *ui.Context) {
		if hw.CommandTrigger(c, "Search…", "⌘K").Clicked() {
			open = true
		}
		if i := hw.CommandPalette(c, &open, []string{"New file", "Open recent", "Settings"}); i >= 0 {
			ran = i
		}
	}), 460, 500))
	must(t, tt.Click("SEARCH…"))
	tt.Type("set")
	snap(t, tt, "palette")
	if tt.HasText("NEW FILE") {
		t.Errorf("not filtered: %q", tt.Texts())
	}
	must(t, tt.Click("SETTINGS"))
	if ran != 2 || open {
		t.Errorf("ran %d, open %v", ran, open)
	}
}

func TestPickers(t *testing.T) {
	page, city, plan := 2, 0, 0
	var open []bool
	date := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
	tt := scaled(ui.NewTester(skin(func(c *ui.Context) {
		hw.Pagination(c, &page, 9)
		hw.Select(c, "City", []string{"Berlin", "Paris", "Tokyo"}, &city)
		hw.RadioGroup(c, "Plan", []string{"Free", "Pro"}, &plan)
		hw.Accordion(c, []hw.AccordionItem{{Label: "General", Body: func() { ui.Text(c, "general body") }},
			{Label: "Advanced", Body: func() { ui.Text(c, "advanced body") }}}, &open)
		hw.DateSetter(c, "Date", &date)
	}), 420, 1000))
	must(t, tt.Click("3"))
	must(t, tt.Click("Paris"))
	must(t, tt.Click("PRO"))
	must(t, tt.Click("ADVANCED"))
	tt.Advance(time.Second)
	if page != 3 || city != 1 || plan != 1 || !tt.HasText("advanced body") {
		t.Errorf("page %d city %d plan %d texts %q", page, city, plan, tt.Texts())
	}
	// The month field steps from January 31 to February 28.
	must(t, tt.Click("SET"))
	tt.Key(0, ui.KeyUp)
	if date.Month() != time.February || date.Day() != 28 {
		t.Errorf("date = %v", date)
	}
}

func scaled(tt *ui.Tester) *ui.Tester {
	tt.SetScale(2)
	return tt
}
