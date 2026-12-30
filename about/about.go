// Package about shows a dialog with what an app is, its version and a link.
package about

import (
	"bytes"
	"image"
	"image/png"
	"log/slog"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"golang.org/x/image/draw"
)

// Info is what the dialog shows.
type Info struct {
	Icon        []byte // the app's icon as a square PNG, such as an embedded build/appicon.png
	Name        string
	Description string
	Version     string // with or without a v in front. Without a version, its line is left out
	LinkText    string
	URL         string
	OnError     func(error) // tells the user that the browser could not be opened
}

var openURL = func(url string) error { return application.Get().Browser.OpenURL(url) }

const iconSize = 160

// scaled returns the icon with enough pixels for a sharp screen and no more: FluidUI shrinks a large picture with
// jagged edges.
func scaled(file []byte) (*fluidui.Bitmap, error) {
	icon, err := png.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	small := image.NewRGBA(image.Rect(0, 0, 2*iconSize, 2*iconSize))
	draw.CatmullRom.Scale(small, small.Bounds(), icon, icon.Bounds(), draw.Src, nil)
	return fluidui.NewBitmap(small)
}

// Dialog shows the icon, the name, the texts and the link below each other, with an X in the corner. It has no title,
// because the name is there already. The app gives it an ID and opens it.
func Dialog(info Info) fluidui.Element {
	var rows []fluidui.Element
	if icon, err := scaled(info.Icon); err != nil {
		slog.Warn("could not read the icon for the About dialog", "error", err)
	} else {
		rows = append(rows, fluidui.NewImage(fluidui.ImageProps{Image: icon}).Size(iconSize, iconSize))
	}
	rows = append(rows, fluidui.Text(info.Name).FontSize(18).Weight(600), fluidui.Text(info.Description))
	if info.Version != "" {
		rows = append(rows, fluidui.Text("Version "+strings.TrimPrefix(info.Version, "v")).Muted())
	}
	link := fluidui.NewButton(info.LinkText, fluidui.ButtonProps{
		Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Trailing: lucide.ExternalLink},
		OnClick: func() {
			if err := openURL(info.URL); err != nil && info.OnError != nil {
				info.OnError(err)
			}
		},
	})
	rows = append(rows, link.Margin(12, 0, 0, 0))
	return fluidui.NewDialog(fluidui.DialogProps{}, fluidui.FlexColumn(rows...).Align(fluidui.AlignCenter).Gap(4)).
		AccessibleName("About " + info.Name).Width(fluidui.Px(380))
}
