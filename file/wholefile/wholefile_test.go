package wholefile

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

const pattern = "unfinished-*"

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	found := []string{}
	for _, entry := range entries {
		found = append(found, entry.Name())
	}
	return found
}

func TestWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	for _, content := range []string{"a long first content", "short"} {
		if err := Write(path, pattern, []byte(content)); err != nil {
			t.Fatal(err)
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != content {
			t.Errorf("%q %v, want %q", data, err, content)
		}
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 && runtime.GOOS != "windows" {
		t.Errorf("%v %v", info.Mode(), err)
	}
	if found := names(t, dir); !slices.Equal(found, []string{"settings.json"}) {
		t.Errorf("left behind: %v", found)
	}
}

func TestAFailedWriteLeavesNothing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, pattern, []byte("x")); err == nil {
		t.Error("written over a directory")
	}
	if found := names(t, dir); !slices.Equal(found, []string{"settings.json"}) {
		t.Errorf("left behind: %v", found)
	}
	if err := Write(filepath.Join(dir, "missing", "settings.json"), pattern, nil); err == nil {
		t.Error("written into a directory that is not there")
	}
}

func TestRemoveUnfinished(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"unfinished-1", "unfinished-2", "half-3", "my-unfinished-4", "settings.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "unfinished-directory"), 0o700); err != nil {
		t.Fatal(err)
	}
	RemoveUnfinished(dir, pattern, "half-*")
	if found := names(t, dir); !slices.Equal(found, []string{"my-unfinished-4", "settings.json", "unfinished-directory"}) {
		t.Errorf("left: %v", found)
	}
	RemoveUnfinished(filepath.Join(dir, "missing"), pattern)
}

// What was there stays when the rest does not arrive.
func TestWriteFrom(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sound")
	if err := WriteFrom(path, "unfinished-*", strings.NewReader("first")); err != nil {
		t.Fatal(err)
	}
	cut := errors.New("cut off")
	if err := WriteFrom(path, "unfinished-*", io.MultiReader(strings.NewReader("sec"), iotest.ErrReader(cut))); !errors.Is(err, cut) {
		t.Errorf("error %v", err)
	}
	data, err := os.ReadFile(path)
	entries, _ := os.ReadDir(dir)
	if err != nil || string(data) != "first" || len(entries) != 1 {
		t.Errorf("%s %v, %d files", data, err, len(entries))
	}
}

func TestWriteWith(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "picture")
	put := func(content string, result error) error {
		return WriteWith(path, pattern, func(target io.Writer) error {
			if _, err := io.WriteString(target, content); err != nil {
				return err
			}
			return result
		})
	}
	if err := put("first", nil); err != nil {
		t.Fatal(err)
	}
	refused := errors.New("refused")
	if err := put("sec", refused); !errors.Is(err, refused) {
		t.Errorf("error %v", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "first" {
		t.Errorf("%q %v", data, err)
	}
	if found := names(t, dir); !slices.Equal(found, []string{"picture"}) {
		t.Errorf("left behind: %v", found)
	}
}

// Each broken file is kept, and one that is not there is no error.
func TestSetAside(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	for _, content := range []string{"one", "two", "three"} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := SetAside(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := SetAside(path); err != nil {
		t.Errorf("without a file: %v", err)
	}
	for name, want := range map[string]string{"settings.json.broken": "one", "settings.json.broken.2": "two", "settings.json.broken.3": "three"} {
		if data, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(data) != want {
			t.Errorf("%s: %q %v", name, data, err)
		}
	}
	if found := names(t, dir); len(found) != 3 {
		t.Errorf("left: %v", found)
	}
}
