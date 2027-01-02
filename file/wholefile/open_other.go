//go:build !windows

package wholefile

import "os"

// Open opens a file for reading so that it can be replaced or removed meanwhile.
// Whoever opened it goes on reading what it held then.
func Open(path string) (*os.File, error) { return os.Open(path) }

func rename(from, to string) error { return os.Rename(from, to) }
