package archive

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/ulikunitz/xz/lzma"
)

func listBytes(data []byte) (Listing, *fakeBucket, error) {
	bucket := &fakeBucket{data: data}
	listing, err := List(context.Background(), bucket.object(SevenZip), Limits{})
	return listing, bucket, err
}

// wrap puts a valid start block in front of the content and the list after it.
func wrap(content []byte, header []byte) []byte {
	start := make([]byte, sevenZipStartSize)
	copy(start, sevenZipSignature)
	binary.LittleEndian.PutUint64(start[12:], uint64(len(content)))
	binary.LittleEndian.PutUint64(start[20:], uint64(len(header)))
	binary.LittleEndian.PutUint32(start[28:], crc32.ChecksumIEEE(header))
	binary.LittleEndian.PutUint32(start[8:], crc32.ChecksumIEEE(start[12:]))
	return slices.Concat(start, content, header)
}

// number writes the 9-byte form, valid for every value.
func number(value uint64) []byte {
	return binary.LittleEndian.AppendUint64([]byte{0xFF}, value)
}

// packedHeader describes a list packed with one method, at the start of the content.
func packedHeader(method []byte, settings []byte, packedSize int, size uint64) []byte {
	return slices.Concat(
		[]byte{tagPackedHeader, tagPackInfo, 0, 1, tagSize}, number(uint64(packedSize)), []byte{tagEnd},
		[]byte{tagUnpackInfo, tagFolder, 1, 0, 1, 0x20 | byte(len(method))}, method, []byte{byte(len(settings))}, settings,
		[]byte{tagUnpackSize}, number(size), []byte{tagEnd, tagEnd},
	)
}

func TestListSevenZip(t *testing.T) {
	small, err := os.ReadFile("testdata/small.7z")
	if err != nil {
		t.Fatal(err)
	}
	listing, _, err := listBytes(small)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	got := map[string]Entry{}
	for _, entry := range listing.Entries {
		got[entry.Path] = entry
	}
	want := map[string]Entry{
		"src/a.txt":         {Size: 2},
		"src/trống.txt":     {},
		"src/thư mục":       {IsDir: true},
		"src/thư mục/b.txt": {Size: 3},
		"src/thư mục/rỗng":  {IsDir: true},
	}
	for path, entry := range want {
		found, ok := got[path]
		if !ok || found.Size != entry.Size || found.IsDir != entry.IsDir || found.Encrypted {
			t.Errorf("%s = %+v (listed %v), want %+v", path, found, ok, entry)
		}
	}
	if len(got) != len(want) || listing.Total != len(want) || !listing.NamesOnly {
		t.Errorf("listing = %+v", listing)
	}

	packed, err := os.ReadFile("testdata/packed.7z")
	if err != nil {
		t.Fatal(err)
	}
	if listing, _, err := listBytes(packed); err != nil || listing.Total != 306 {
		t.Errorf("packed list: %d entries, err = %v", listing.Total, err)
	}
	if listing, _, err := listBytes(wrap(nil, nil)); err != nil || listing.Total != 0 || listing.Entries == nil {
		t.Errorf("empty archive: %+v, err = %v", listing, err)
	}
}

func TestSevenZipRefusals(t *testing.T) {
	var zeros bytes.Buffer
	writer, err := lzma.NewWriter(&zeros)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write(make([]byte, 1<<20)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	content := zeros.Bytes()[lzma.HeaderLen:]
	hugeWindow := []byte{0x5D, 0xFF, 0xFF, 0xFF, 0xFF}

	tests := []struct {
		name string
		data []byte
		want error
	}{
		{"not an archive", bytes.Repeat([]byte("x"), 100), ErrUnreadable},
		{"too short", []byte("7z"), ErrUnreadable},
		{"list that unpacks to 1 TB", wrap(content, packedHeader(methodLZMA, hugeWindow, len(content), 1<<40)), ErrUnreadable},
		{"window of 4 GB", wrap(content, packedHeader(methodLZMA, hugeWindow, len(content), 1<<20)), ErrUnreadable},
		{"list with a password", wrap(content, packedHeader(methodAES, []byte{0}, len(content), 100)), ErrEncrypted},
		{"too many files", wrap(nil, slices.Concat([]byte{tagHeader, tagFiles}, number(1<<40))), ErrUnreadable},
		{"files without names", wrap(nil, slices.Concat([]byte{tagHeader, tagFiles}, number(maxSevenZipFiles), []byte{tagEnd})), ErrUnreadable},
		{"too many folders", wrap(nil, slices.Concat([]byte{tagHeader, tagMainStreams, tagUnpackInfo, tagFolder}, number(1<<60))), ErrUnreadable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			listed, _, err := listBytes(test.data)
			runtime.ReadMemStats(&after)
			if !errors.Is(err, test.want) {
				t.Errorf("listing = %+v, err = %v, want %s", listed, err, test.want)
			}
			if used := after.TotalAlloc - before.TotalAlloc; used > 64<<20 {
				t.Errorf("used %d MB", used>>20)
			}
		})
	}
}

func TestSevenZipEntryStaysClosed(t *testing.T) {
	data, err := os.ReadFile("testdata/small.7z")
	if err != nil {
		t.Fatal(err)
	}
	bucket := &fakeBucket{data: data}
	if _, _, err := ReadEntry(context.Background(), bucket.object(SevenZip), 0, Limits{}); !errors.Is(err, ErrUnreadable) || bucket.reads != 0 {
		t.Errorf("err = %v after %d reads", err, bucket.reads)
	}
}

func FuzzListSevenZip(f *testing.F) {
	for _, name := range []string{"small", "packed"} {
		data, err := os.ReadFile(fmt.Sprintf("testdata/%s.7z", name))
		if err != nil {
			f.Fatal(err)
		}
		header, err := readSevenZipHeader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(header)
	}
	f.Fuzz(func(t *testing.T, header []byte) {
		// The start block is made valid, so the fuzzer reaches the list itself.
		listing, _, err := listBytes(wrap(nil, header))
		if err == nil && len(listing.Entries) > listing.Total {
			t.Errorf("%d entries of %d", len(listing.Entries), listing.Total)
		}
	})
}
