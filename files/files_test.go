package files

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type settings struct {
	Theme string         `json:"theme"`
	Size  int            `json:"size"`
	Last  map[string]int `json:"last"`
}

func defaults() settings {
	return settings{Theme: "system", Size: 13, Last: map[string]int{"a": 1}}
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func holds(t *testing.T, path, want string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Errorf("%s holds %q, %v; want %q", filepath.Base(path), got, err, want)
	}
}

// only checks that nothing else is in a folder, such as a temporary file.
func only(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the folder has %q, want %q", got, want)
	}
}

func hasMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	if runtime.GOOS == "windows" { // which only knows read-only
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("%s has mode %o, want %o", filepath.Base(path), got, want)
	}
}

func text(s string) func(io.Writer) error {
	return func(w io.Writer) error {
		_, err := io.WriteString(w, s)
		return err
	}
}

func TestWriteReplacesAFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.csv")
	put(t, path, "old")
	if err := Write(path, 0o600, text("new")); err != nil {
		t.Fatal(err)
	}
	holds(t, path, "new")
	hasMode(t, path, 0o600)
	only(t, dir, "out.csv")
}

func TestWriteThatFailsKeepsTheOldFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.csv")
	put(t, path, "old")
	cancelled := errors.New("cancelled")
	err := Write(path, 0o600, func(w io.Writer) error {
		// More than any buffer, so that some of it is on disk already
		if _, err := io.WriteString(w, strings.Repeat("x", 1<<21)); err != nil {
			return err
		}
		return cancelled
	})
	if !errors.Is(err, cancelled) {
		t.Errorf("got %v", err)
	}
	holds(t, path, "old")
	only(t, dir, "out.csv")
}

func TestWriteFollowsALink(t *testing.T) {
	dir := t.TempDir()
	real, link := filepath.Join(dir, "real.json"), filepath.Join(dir, "link.json")
	put(t, real, "old")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("no links here: ", err)
	}
	if err := Write(link, 0o600, text("new")); err != nil {
		t.Fatal(err)
	}
	holds(t, real, "new")
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced: %v, %v", info, err)
	}
}

func TestWriteNeedsTheFolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gone", "out.csv")
	if err := Write(path, 0o600, text("new")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("got %v", err)
	}
}

func TestJSONSurvivesSavingAndLoading(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	put(t, path, "{}") // readable by everyone until it is saved
	want := settings{Theme: "dark", Size: 20, Last: map[string]int{"b": 2}}
	if err := SaveJSON(path, want); err != nil {
		t.Fatal(err)
	}
	hasMode(t, path, 0o600)
	var got settings
	if err := LoadJSON(path, &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestSaveJSONThatFailsKeepsTheOldFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	put(t, path, "old")
	if SaveJSON(path, func() {}) == nil {
		t.Error("a function is not JSON")
	}
	holds(t, path, "old")
}

func TestLoadJSONKeepsWhatTheFileDoesNotHave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	got := defaults()
	if err := LoadJSON(path, &got); err != nil || !reflect.DeepEqual(got, defaults()) {
		t.Errorf("without a file: %+v, %v", got, err)
	}
	put(t, path, `{"theme":"dark"}`)
	want := defaults()
	want.Theme = "dark"
	if err := LoadJSON(path, &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("without some fields: %+v, %v", got, err)
	}
}

func TestLoadJSONMovesADamagedFileAside(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	// The last is valid JSON that fails halfway, after the theme and the map were read.
	damaged := []string{"", "\x00\x00\x00", `{"theme":`, `{"theme":"dark","last":{"a":9},"size":"x"}`}
	aside := func(i int) string {
		if i == 0 {
			return path + ".damaged"
		}
		return fmt.Sprintf("%s.damaged-%d", path, i+1)
	}
	for i, content := range damaged {
		put(t, path, content)
		got := defaults()
		err := LoadJSON(path, &got)
		var damage *DamagedError
		if !errors.As(err, &damage) || damage.MovedTo != aside(i) || !strings.HasPrefix(err.Error(), aside(i)+": ") {
			t.Fatalf("%q: got %v, want it in %s", content, err, aside(i))
		}
		if !reflect.DeepEqual(got, defaults()) {
			t.Errorf("%q: some of it was used: %+v", content, got)
		}
		if err := LoadJSON(path, &got); err != nil {
			t.Errorf("%q: reported again: %v", content, err)
		}
	}
	for i, content := range damaged { // later damage did not replace earlier files
		holds(t, aside(i), content)
	}
}

// The caller must not go on with defaults here, as saving those would replace a file that may be fine.
func TestLoadJSONLeavesAFileItCannotRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.Mkdir(path, 0o700); err != nil { // reading a folder fails on every system
		t.Fatal(err)
	}
	got := defaults()
	err := LoadJSON(path, &got)
	var damage *DamagedError
	if err == nil || errors.As(err, &damage) {
		t.Errorf("got %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Error(err)
	}
}

func TestLoadJSONSaysWhenADamagedFileCannotBeMoved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	put(t, path, "{oops")
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if f, err := os.Create(filepath.Join(dir, "probe")); err == nil {
		f.Close()
		t.Skip("this system or user can write to a read-only folder")
	}
	var got settings
	err := LoadJSON(path, &got)
	var damage *DamagedError
	if err == nil || errors.As(err, &damage) || !strings.Contains(err.Error(), path) {
		t.Errorf("got %v", err)
	}
	holds(t, path, "{oops")
}
