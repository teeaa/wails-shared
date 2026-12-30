// Package menus turns a list of items with their actions into a FluidUI menu.
package menus

import (
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Item is a row of a menu. One without a label is a line between the others.
type Item struct {
	Label       string
	Do          func()
	Icon        lucide.Icon
	IconOptions fluidui.IconOptions
	Shortcut    string // only shown, it does not work by itself
	Disabled    bool
	Danger      bool
	Kind        fluidui.MenuItemKind // a checkbox or radio button, for Checked, or a heading: [fluidui.MenuLabel]
	Checked     bool
	Children    []Item
}

// Options turns items into what FluidUI shows, and a function that does the chosen one, for OnAction. Leave OnChange
// empty: FluidUI reports a checkbox or radio button to both, and its action would run twice. [Context] and [Dropdown]
// take care of that.
func Options(items []Item) (options []fluidui.SelectOption, do func(value string)) {
	var actions []func()
	var convert func(items []Item) []fluidui.SelectOption
	convert = func(items []Item) []fluidui.SelectOption {
		var out []fluidui.SelectOption
		for _, item := range items {
			o := fluidui.SelectOption{Value: strconv.Itoa(len(actions)), Label: item.Label, Shortcut: item.Shortcut,
				Icons:    fluidui.IconSlots{Leading: item.Icon, Options: item.IconOptions},
				Disabled: item.Disabled, Kind: item.Kind, Checked: item.Checked}
			actions = append(actions, item.Do)
			if item.Label == "" {
				o.Kind = fluidui.MenuSeparator
			}
			if item.Danger {
				o.Variant = fluidui.Destructive
			}
			o.Children = convert(item.Children)
			out = append(out, o)
		}
		return out
	}
	return convert(items), func(value string) {
		if i, err := strconv.Atoi(value); err == nil && i >= 0 && i < len(actions) && actions[i] != nil {
			actions[i]()
		}
	}
}

// Context gives content a menu for the right mouse button and the menu key. It asks for the items each time the menu
// opens, with the place in the window. The element that it returns has to be sized like the content was.
func Context(content fluidui.Element, items func(x, y float64) []Item) fluidui.Element {
	do := func(string) {}
	// Something that the app draws itself gets no size right inside a context menu.
	e := fluidui.NewContextMenu(fluidui.ContextMenuProps{OnAction: func(value string) { do(value) }}, fluidui.FlexColumn(content).Fill())
	e.Widget.OptionsAt = func(x, y float64) []fluidui.SelectOption {
		var options []fluidui.SelectOption
		options, do = Options(items(x, y))
		return options
	}
	return e
}

// Dropdown is a button that opens a menu. It sets Options and OnAction in props.
func Dropdown(label string, props fluidui.DropdownMenuProps, items []Item) fluidui.Element {
	props.Options, props.OnAction = Options(items)
	return fluidui.NewDropdownMenu(label, props)
}
