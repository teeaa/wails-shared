package menus

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/teeaa/wails-shared/uitest"
)

// open shows an element in a window of 400 by 300.
func open(t *testing.T, e fluidui.Element) *uitest.Window {
	t.Helper()
	w := uitest.New(t, fluidui.NewUI(), 400, 300)
	if err := w.UI.AddTree(e.Width(fluidui.Px(400)).Height(fluidui.Px(300))); err != nil {
		t.Fatal(err)
	}
	w.Frame()
	return w
}

// choose picks an item of the open menu by typing its name.
func choose(w *uitest.Window, label string) {
	w.UI.TextInput(label)
	w.UI.KeyDown(fluidui.KeyEnter, false)
	w.Frame()
}

// Wails reports a checkbox and a radio button twice, and an action that switches something would undo itself.
func TestEveryKindRunsOnce(t *testing.T) {
	var ran []string
	item := func(label string, kind fluidui.MenuItemKind) Item {
		return Item{Label: label, Kind: kind, Do: func() { ran = append(ran, label) }}
	}
	items := []Item{item("Copy", ""), {}, item("Wrap", fluidui.MenuCheckbox), item("Large", fluidui.MenuRadio), {Label: "More", Children: []Item{item("Deep", "")}}}

	for name, menu := range map[string]struct {
		element fluidui.Element
		open    func(w *uitest.Window)
	}{
		"dropdown": {Dropdown("Menu", fluidui.DropdownMenuProps{}, items).ID("menu"), func(w *uitest.Window) { w.Click("menu") }},
		"context": {Context(fluidui.FlexColumn().Fill(), func(float64, float64) []Item { return items }),
			func(w *uitest.Window) { w.UI.SecondaryPointerDown(20, 20) }},
	} {
		w := open(t, menu.element)
		for _, label := range []string{"Copy", "Wrap", "Large", "Deep"} {
			ran = nil
			w.UI.CloseSelect() // it stays open after a checkbox
			menu.open(w)
			if label == "Deep" {
				choose(w, "More")
			}
			if choose(w, label); !slices.Equal(ran, []string{label}) {
				t.Errorf("%s, choosing %s: ran %q", name, label, ran)
			}
		}
	}
}

func TestLook(t *testing.T) {
	color := fluidui.IconOptions{StrokeWidth: 6}
	options, do := Options([]Item{
		{Label: "Colours", Kind: fluidui.MenuLabel},
		{Label: "Red", Kind: fluidui.MenuRadio, Checked: true, Icon: lucide.Circle, IconOptions: color},
		{},
		{Label: "Delete", Danger: true, Disabled: true, Shortcut: "⌫"},
		{Label: "More", Children: []Item{{Label: "Deep"}}},
	})
	if len(options) != 5 {
		t.Fatalf("%d options", len(options))
	}
	heading, red, line, remove, more := options[0], options[1], options[2], options[3], options[4]
	if heading.Kind != fluidui.MenuLabel || heading.Label != "Colours" {
		t.Errorf("heading: %+v", heading)
	}
	if red.Kind != fluidui.MenuRadio || !red.Checked || red.Icons.Leading != lucide.Circle || red.Icons.Options != color {
		t.Errorf("radio button: %+v", red)
	}
	if line.Kind != fluidui.MenuSeparator {
		t.Errorf("line: %+v", line)
	}
	if remove.Variant != fluidui.Destructive || !remove.Disabled || remove.Shortcut != "⌫" {
		t.Errorf("dangerous item: %+v", remove)
	}
	if len(more.Children) != 1 || more.Children[0].Label != "Deep" {
		t.Errorf("submenu: %+v", more)
	}
	for _, value := range []string{more.Children[0].Value, "", "99", "-1", "x"} { // nothing to do, or no such item
		do(value)
	}
}

func TestContextAsksForItemsWhereItOpens(t *testing.T) {
	var ran string
	w := open(t, Context(fluidui.FlexColumn().Fill(), func(x, y float64) []Item {
		label := "Left"
		if x > 200 {
			label = "Right"
		}
		return []Item{{Label: label, Do: func() { ran = label }}}
	}))
	for _, c := range []struct {
		x    float64
		want string
	}{{20, "Left"}, {300, "Right"}} {
		w.UI.SecondaryPointerDown(c.x, 20)
		if choose(w, c.want); ran != c.want {
			t.Errorf("at %v: %q", c.x, ran)
		}
	}
}

// table is an element that an app draws itself, which would vanish right inside a context menu.
type table struct{}

func (table) Measure(fluidui.ElementConstraints) fluidui.ElementSize {
	return fluidui.ElementSize{Width: 200, Height: 100}
}
func (table) Layout(fluidui.ElementSize)                          {}
func (table) Paint(*fluidui.Renderer, fluidui.CustomPaintContext) {}

func TestContentKeepsItsSize(t *testing.T) {
	none := func(float64, float64) []Item { return nil }
	e := Context(fluidui.NewCustomElement(table{}, fluidui.CustomElementOptions{}).ID("table").Fill(), none)
	w := uitest.New(t, fluidui.NewUI(), 400, 300)
	if err := w.UI.AddTree(fluidui.FlexColumn(e.Fill()).WithBounds(fluidui.Rect{W: 400, H: 300})); err != nil {
		t.Fatal(err)
	}
	w.Frame()
	if b, _ := w.UI.Bounds("table"); b.W != 400 || b.H != 300 {
		t.Errorf("the content is %v by %v", b.W, b.H)
	}
}

// A dialog that an action opens gives the focus back to what had it before the menu.
func TestTheMenuIsClosedWhenTheActionRuns(t *testing.T) {
	var focused string
	var w *uitest.Window
	w = open(t, Context(fluidui.FlexColumn(fluidui.NewInput(fluidui.InputProps{}).ID("field")).Fill(), func(float64, float64) []Item {
		return []Item{{Label: "Rename", Do: func() { focused = w.UI.Focused() }}}
	}))
	if err := w.UI.Focus("field"); err != nil {
		t.Fatal(err)
	}
	w.UI.SecondaryPointerDown(20, 250)
	if choose(w, "Rename"); focused != "field" {
		t.Errorf("%q has the focus", focused)
	}
}
