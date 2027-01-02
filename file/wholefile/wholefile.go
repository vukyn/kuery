// Package wholefile replaces a file as a whole, so that it is never half written.
// On Windows a file can be replaced while it is being read only by who opens it with
// Open, and it is not the owner's alone: there is no mode 0600.
package wholefile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Write puts data beside path under a name made from pattern, brings it safely to
// the disk and gives it its name. The file is the owner's alone (0600). Its
// directory must exist. The pattern is that of os.CreateTemp, and the one to give
// RemoveUnfinished at the next start.
func Write(path, pattern string, data []byte) error {
	return WriteFrom(path, pattern, bytes.NewReader(data))
}

// WriteFrom is Write for what is read from source. When reading fails, with that
// error, the file at path stays as it was.
func WriteFrom(path, pattern string, source io.Reader) error {
	return WriteWith(path, pattern, func(target io.Writer) error {
		_, err := io.Copy(target, source)
		return err
	})
}

// WriteWith is Write for what the function write puts into target, such as an
// encoder. When it fails, with that error, the file at path stays as it was.
func WriteWith(path, pattern string, write func(target io.Writer) error) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), pattern)
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	// After a panic in write too; a second Close does nothing.
	defer temporary.Close()
	if err := write(temporary); err != nil {
		return err
	}
	if err := errors.Join(temporary.Sync(), temporary.Close()); err != nil {
		return err
	}
	return rename(temporary.Name(), path)
}

// SetAside gives a broken file a name of its own, so that none is ever lost. A file
// that is not there is no error.
func SetAside(path string) error {
	aside := path + ".broken"
	for number := 2; ; number++ {
		if _, err := os.Lstat(aside); err != nil {
			break
		}
		aside = fmt.Sprintf("%s.broken.%d", path, number)
	}
	if err := os.Rename(path, aside); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// RemoveUnfinished clears away what an interrupted write left in dir: the regular
// files whose names fit one of the patterns.
func RemoveUnfinished(dir string, patterns ...string) {
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		for _, pattern := range patterns {
			if fits, _ := filepath.Match(pattern, entry.Name()); fits && entry.Type().IsRegular() {
				os.Remove(filepath.Join(dir, entry.Name()))
			}
		}
	}
}
