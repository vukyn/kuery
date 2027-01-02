package wholefile

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Whoever has the file open keeps what it opened, and holds up no write.
func TestWriteOverAnOpenFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "picture")
	if err := Write(path, pattern, []byte("old")); err != nil {
		t.Fatal(err)
	}
	reader, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err := Write(path, pattern, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if data, err := io.ReadAll(reader); err != nil || string(data) != "old" {
		t.Errorf("the reader has %q %v", data, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "new" {
		t.Errorf("%q %v", data, err)
	}
	if found := names(t, dir); !slices.Equal(found, []string{"picture"}) {
		t.Errorf("left behind: %v", found)
	}
}

func TestOpenWhatIsNotThere(t *testing.T) {
	for _, path := range []string{filepath.Join(t.TempDir(), "none"), filepath.Join(t.TempDir(), "none", "none")} {
		if file, err := Open(path); !errors.Is(err, fs.ErrNotExist) || file != nil {
			t.Errorf("%v %v", file, err)
		}
	}
}

func TestManyWritersAndReaders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "picture")
	contents := []string{strings.Repeat("a", 1<<16), strings.Repeat("b", 1<<16)}
	if err := Write(path, pattern, []byte(contents[0])); err != nil {
		t.Fatal(err)
	}
	var all sync.WaitGroup
	for i := range 8 {
		all.Go(func() {
			for range 50 {
				if err := Write(path, pattern, []byte(contents[i%2])); err != nil {
					t.Errorf("write: %v", err)
					return
				}
			}
		})
		all.Go(func() {
			for range 200 {
				file, err := Open(path)
				if err != nil {
					t.Errorf("open: %v", err)
					return
				}
				data, err := io.ReadAll(file)
				file.Close()
				if err != nil || !slices.Contains(contents, string(data)) {
					t.Errorf("read %d bytes: %v", len(data), err)
					return
				}
			}
		})
	}
	all.Wait()
}
