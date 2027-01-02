package wholefile

import (
	"os"
	"path/filepath"
)

// Open opens a file for reading so that it can be replaced or removed meanwhile.
// Whoever opened it goes on reading what it held then. What os.Open has opened can
// be neither on Windows, until it is closed.
func Open(path string) (*os.File, error) {
	// The files of an os.Root are opened with FILE_SHARE_DELETE.
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.Open(filepath.Base(path))
}

// rename gives a file the name of another in the same directory. An os.Root does it
// as Unix does (FILE_RENAME_POSIX_SEMANTICS); os.Rename fails while to is open.
func rename(from, to string) error {
	root, err := os.OpenRoot(filepath.Dir(to))
	if err != nil {
		return err
	}
	defer root.Close()
	return root.Rename(filepath.Base(from), filepath.Base(to))
}
