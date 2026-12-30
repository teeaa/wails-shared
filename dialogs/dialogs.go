// Package dialogs asks the user for a file with the dialogs of the system.
package dialogs

import (
	"errors"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var errNoApp = errors.New("The app has not started yet, so it can't show a dialog.")

// OpenFile asks for one file, or a folder if the options allow that. It returns "" if the user cancels.
func OpenFile(o application.OpenFileDialogOptions) (string, error) {
	app := application.Get()
	if app == nil {
		return "", errNoApp
	}
	return result(app.Dialog.OpenFileWithOptions(&o).PromptForSingleSelection())
}

// SaveFile asks where to save a file. It returns "" if the user cancels.
func SaveFile(o application.SaveFileDialogOptions) (string, error) {
	app := application.Get()
	if app == nil {
		return "", errNoApp
	}
	return result(app.Dialog.SaveFileWithOptions(&o).PromptForSingleSelection())
}

// result leaves out the error that Wails returns on Windows when the user cancels. Its type is internal to Wails, so
// only the text tells.
func result(path string, err error) (string, error) {
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "cancel") {
		return "", nil
	}
	return path, err
}
