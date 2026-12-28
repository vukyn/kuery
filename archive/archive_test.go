package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

type fakeBucket struct {
	data  []byte
	reads int
	bytes int64
	err   error
}

func (b *fakeBucket) readRange(ctx context.Context, offset int64, length int64) ([]byte, error) {
	b.reads++
	b.bytes += length
	if b.err != nil {
		return nil, b.err
	}
	return b.data[offset : offset+length], nil
}

func (b *fakeBucket) object(format Format) Object {
	return Object{Format: format, Size: int64(len(b.data)), ReadRange: b.readRange}
}

type testFile struct {
	name    string
	content string
	flags   uint16
	store   bool
}

func buildZip(t *testing.T, files ...testFile) *fakeBucket {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, file := range files {
		header := &zip.FileHeader{Name: file.name, Method: zip.Deflate, Flags: file.flags}
		if file.store {
			header.Method = zip.Store
		}
		target, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatalf("create %s: %v", file.name, err)
		}
		if _, err := target.Write([]byte(file.content)); err != nil {
			t.Fatalf("write %s: %v", file.name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return &fakeBucket{data: buffer.Bytes()}
}

func TestList(t *testing.T) {
	bucket := buildZip(t,
		testFile{name: "docs/"},
		testFile{name: "__MACOSX/docs/._a.txt"},
		testFile{name: "docs/a.txt", content: "hello"},
		testFile{name: ".DS_Store"},
		testFile{name: `win\b.txt`, content: "b"},
		testFile{name: "../../evil.txt"},
		testFile{name: "secret.txt", flags: flagEncrypted},
	)
	listing, err := List(context.Background(), bucket.object(Zip), Limits{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	want := []Entry{
		{Index: 0, Path: "docs", IsDir: true},
		{Index: 2, Path: "docs/a.txt", Size: 5},
		{Index: 4, Path: "win/b.txt", Size: 1},
		{Index: 5, Path: "evil.txt"},
		{Index: 6, Path: "secret.txt", Encrypted: true},
	}
	if fmt.Sprint(listing.Entries) != fmt.Sprint(want) || listing.Total != len(want) {
		t.Errorf("listing = %+v, want %+v", listing, want)
	}
}

func TestListReadsOnlyTheEnd(t *testing.T) {
	bucket := buildZip(t, testFile{name: "big.bin", content: strings.Repeat("x", 20<<20), store: true}, testFile{name: "a.txt"})
	listing, err := List(context.Background(), bucket.object(Zip), Limits{})
	if err != nil || len(listing.Entries) != 2 {
		t.Fatalf("listing = %+v, err = %v", listing, err)
	}
	if bucket.reads != 1 || bucket.bytes > readWindow {
		t.Errorf("read %d bytes in %d reads, want one window", bucket.bytes, bucket.reads)
	}
}

func TestListIsCapped(t *testing.T) {
	files := make([]testFile, defaultEntries+5)
	for i := range files {
		files[i].name = fmt.Sprintf("dir/file-%d", i)
	}
	bucket := buildZip(t, files...)
	listing, err := List(context.Background(), bucket.object(Zip), Limits{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(listing.Entries) != defaultEntries || listing.Total != len(files) {
		t.Errorf("listed %d of %d", len(listing.Entries), listing.Total)
	}
}

func TestListStopsAtTheReadLimit(t *testing.T) {
	files := make([]testFile, 300)
	for i := range files {
		files[i].name = fmt.Sprintf("%d-%s", i, strings.Repeat("n", 60_000))
	}
	bucket := buildZip(t, files...)
	if _, err := List(context.Background(), bucket.object(Zip), Limits{}); !errors.Is(err, ErrUnreadable) {
		t.Errorf("err = %v, want unreadable", err)
	}
	if bucket.bytes > defaultReadBytes {
		t.Errorf("read %d bytes, over the limit", bucket.bytes)
	}
}

func TestReadEntry(t *testing.T) {
	random := strings.Repeat("0123456789abcdef", 60_000)
	bucket := buildZip(t,
		testFile{name: "docs/a.txt", content: "hello"},
		testFile{name: "docs/a.txt", content: "second"},
		testFile{name: "stored.bin", content: random, store: true},
		testFile{name: "bomb.txt", content: strings.Repeat("0", defaultEntryBytes+1)},
		testFile{name: "locked.txt", content: "x", flags: flagEncrypted},
		testFile{name: "dir/"},
	)
	tests := []struct {
		index    int
		wantName string
		want     string
		wantErr  error
	}{
		{index: 0, wantName: "a.txt", want: "hello"},
		{index: 1, wantName: "a.txt", want: "second"},
		{index: 2, wantName: "stored.bin", want: random},
		{index: 3, wantErr: ErrEntryTooLarge},
		{index: 4, wantErr: ErrEncrypted},
		{index: 5, wantErr: ErrEntryNotFound},
		{index: 6, wantErr: ErrEntryNotFound},
		{index: -1, wantErr: ErrEntryNotFound},
	}
	for _, test := range tests {
		name, data, err := ReadEntry(context.Background(), bucket.object(Zip), test.index, Limits{})
		if !errors.Is(err, test.wantErr) {
			t.Errorf("entry %d: err = %v, want %v", test.index, err, test.wantErr)
		}
		if name != test.wantName || string(data) != test.want {
			t.Errorf("entry %d: got %q with %d bytes", test.index, name, len(data))
		}
	}
}

// An archive can claim a small size for a file that unpacks to a large one.
func TestReadEntryIgnoresAClaimedSize(t *testing.T) {
	bucket := buildZip(t, testFile{name: "bomb.txt", content: strings.Repeat("0", defaultEntryBytes+1)})
	directory := bytes.LastIndex(bucket.data, []byte("PK\x01\x02"))
	copy(bucket.data[directory+24:], []byte{1, 0, 0, 0})
	if _, data, err := ReadEntry(context.Background(), bucket.object(Zip), 0, Limits{}); err == nil {
		t.Errorf("got %d bytes, want an error", len(data))
	}
}

func TestUnreadable(t *testing.T) {
	broken := &fakeBucket{data: []byte("PK\x03\x04 cut short")}
	if _, err := List(context.Background(), broken.object(Zip), Limits{}); !errors.Is(err, ErrUnreadable) {
		t.Errorf("broken archive: %v", err)
	}
	if _, err := List(context.Background(), broken.object(0), Limits{}); !errors.Is(err, ErrUnreadable) || broken.reads != 1 {
		t.Errorf("other type: %v after %d reads", err, broken.reads)
	}

	down := buildZip(t, testFile{name: "a"})
	down.err = errors.New("bucket down")
	if _, err := List(context.Background(), down.object(Zip), Limits{}); !errors.Is(err, down.err) || errors.Is(err, ErrUnreadable) {
		t.Errorf("a failing bucket must stay a server error, got %v", err)
	}
}

func TestLimits(t *testing.T) {
	bucket := buildZip(t, testFile{name: "a.txt", content: "12345"}, testFile{name: "b.txt", content: "123456"})
	limits := Limits{EntryBytes: 5, Entries: 1}
	listing, err := List(context.Background(), bucket.object(Zip), limits)
	if err != nil || len(listing.Entries) != 1 || listing.Total != 2 {
		t.Errorf("listing = %+v, err = %v", listing, err)
	}
	if _, data, err := ReadEntry(context.Background(), bucket.object(Zip), 0, limits); err != nil || string(data) != "12345" {
		t.Errorf("a file of exactly the limit: %q, err = %v", data, err)
	}
	if _, _, err := ReadEntry(context.Background(), bucket.object(Zip), 1, limits); !errors.Is(err, ErrEntryTooLarge) {
		t.Errorf("err = %v, want too large", err)
	}
	if _, err := List(context.Background(), bucket.object(Zip), Limits{ReadBytes: 10}); !errors.Is(err, ErrUnreadable) {
		t.Errorf("err = %v, want unreadable", err)
	}
}

// The checksum is only compared at the very end of a file.
func TestReadEntryChecksThePart(t *testing.T) {
	bucket := buildZip(t, testFile{name: "a.txt", content: "hello", store: true})
	bucket.data[bytes.Index(bucket.data, []byte("hello"))] = 'j'
	for _, limit := range []int64{5, 100} {
		if _, data, err := ReadEntry(context.Background(), bucket.object(Zip), 0, Limits{EntryBytes: limit}); !errors.Is(err, ErrUnreadable) {
			t.Errorf("limit %d: got %q, err = %v", limit, data, err)
		}
	}
}
