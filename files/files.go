// Package files saves and loads files without losing what was there before.
package files

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Write replaces the file at path only once write has succeeded, so a failed or cancelled write never leaves half a
// file or destroys an older one. The file gets exactly the permissions in perm. If path is a link, the file behind it
// is written. The folder must exist.
func Write(path string, perm fs.FileMode, write func(io.Writer) error) (err error) {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	// In the same folder, because a file can't be renamed to another disk.
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = f.Close() // it may be closed already
			_ = os.Remove(f.Name())
		}
	}()
	w := bufio.NewWriter(f)
	if err := write(w); err != nil {
		return err
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if err := f.Chmod(perm); err != nil {
		return err
	}
	if err := f.Sync(); err != nil { // or a power cut can leave the new name on an empty file
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// SaveJSON writes v as indented JSON to a file that only this user can read. See [Write].
func SaveJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return Write(path, 0o600, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

// DamagedError says that a file did not hold the expected JSON and was moved away, so that saving does not replace it.
type DamagedError struct {
	MovedTo string
	Err     error // what is wrong with it
}

func (e *DamagedError) Error() string { return e.MovedTo + ": " + e.Err.Error() }

func (e *DamagedError) Unwrap() error { return e.Err }

// LoadJSON reads a file into what into points to. What the file does not have stays as it is, so fill in the defaults
// first. A missing file is not an error.
//
// After a [*DamagedError], into is unchanged and the app can go on with that; tell the user where the file is. After
// any other error, do not save to path, as that could replace a file that is fine.
func LoadJSON[T any](path string, into *T) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var trial T // a file that fails halfway would leave into half filled
	damage := json.Unmarshal(data, &trial)
	if damage == nil {
		return json.Unmarshal(data, into)
	}
	aside, err := unused(path + ".damaged")
	if err == nil {
		err = os.Rename(path, aside)
	}
	if err != nil {
		return fmt.Errorf("%s is damaged (%w) and could not be moved away: %w", path, damage, err)
	}
	return &DamagedError{MovedTo: aside, Err: damage}
}

// unused returns path, or path-2 and so on if there is such a file already, as that may still wait to be repaired.
func unused(path string) (string, error) {
	name := path
	for i := 2; ; i++ {
		if _, err := os.Lstat(name); errors.Is(err, fs.ErrNotExist) {
			return name, nil
		} else if err != nil {
			return "", err
		}
		name = fmt.Sprintf("%s-%d", path, i)
	}
}
