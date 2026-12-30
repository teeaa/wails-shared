package dialogs

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestCancelIsNotAnError(t *testing.T) {
	broken := errors.New("The dialog could not be opened.")
	for _, c := range []struct {
		name string
		path string
		err  error
		want string
		fail error
	}{
		{"a file", "/tmp/a b.csv ", nil, "/tmp/a b.csv ", nil},
		{"cancelled on macOS", "", nil, "", nil},
		{"cancelled on Windows", "", errors.New("cancelled by user"), "", nil}, // the text in Wails 3.2
		{"cancelled, in other words", "", errors.New("Operation canceled"), "", nil},
		{"a real problem", "", broken, "", broken},
	} {
		if got, err := result(c.path, c.err); got != c.want || !errors.Is(err, c.fail) {
			t.Errorf("%s: got %q, %v", c.name, got, err)
		}
	}
}

func TestWithoutAnApp(t *testing.T) {
	if _, err := OpenFile(application.OpenFileDialogOptions{}); err == nil {
		t.Error("OpenFile: expected an error")
	}
	if _, err := SaveFile(application.SaveFileDialogOptions{}); err == nil {
		t.Error("SaveFile: expected an error")
	}
}
