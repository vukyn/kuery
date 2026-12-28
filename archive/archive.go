// Package archive looks inside a zip or 7z file that is stored elsewhere, without
// downloading it: the list of its files sits near the end, so a few range reads are
// enough.
//
// It is made for archives that strangers upload. Every request is bounded by
// Limits, and a size the archive claims is never trusted. One call can still use a
// few tens of MB: a small server should also bound how many run at once.
package archive

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
)

var (
	// ErrUnreadable means the archive is damaged, of another format, or needs more
	// than the limits allow. Trying again gives the same answer.
	ErrUnreadable = errors.New("archive: cannot be read")
	// ErrEncrypted means a password protects the file, or the list of files.
	ErrEncrypted = errors.New("archive: protected by a password")
	// ErrEntryNotFound means there is no file at that index.
	ErrEntryNotFound = errors.New("archive: no such file")
	// ErrEntryTooLarge means the file unpacks to more than Limits.EntryBytes.
	ErrEntryTooLarge = errors.New("archive: the file is too large to unpack")
)

// Format is the kind of an archive.
type Format int

const (
	Zip Format = iota + 1
	// SevenZip archives can be listed, but their files cannot be opened: these are
	// packed together, so one can mean unpacking all those before it.
	SevenZip
)

// Limits bounds what one call may use. A field that is not positive takes its
// default.
type Limits struct {
	// EntryBytes is the largest file ReadEntry unpacks. Default 5 MB.
	EntryBytes int64
	// Entries is how many files and folders a listing holds. Default 10,000.
	Entries int
	// ReadBytes is how much one call reads from the store. Default 16 MB.
	ReadBytes int64
}

const (
	defaultEntryBytes = 5 << 20
	defaultEntries    = 10_000
	defaultReadBytes  = 16 << 20

	// readWindow is how much one range read fetches.
	readWindow = 256 << 10

	flagEncrypted = 0x1
)

func (l Limits) withDefaults() Limits {
	if l.EntryBytes <= 0 {
		l.EntryBytes = defaultEntryBytes
	}
	if l.Entries <= 0 {
		l.Entries = defaultEntries
	}
	if l.ReadBytes <= 0 {
		l.ReadBytes = defaultReadBytes
	}
	return l
}

// Object is a stored archive.
type Object struct {
	Format Format
	Size   int64
	// ReadRange returns length bytes from offset. Its errors come back unchanged,
	// so a store that failed can be told from an archive that is broken.
	ReadRange func(ctx context.Context, offset int64, length int64) ([]byte, error)
}

// Entry is one file or folder in an archive.
type Entry struct {
	// Index is the position in the archive. Names can repeat, or not be valid text.
	Index int
	// Path has plain slashes, none at either end, and no dot segments.
	Path      string
	Size      int64
	IsDir     bool
	Encrypted bool
}

// Listing holds the entries in archive order, without the files macOS adds.
type Listing struct {
	Entries []Entry
	// Total also counts what was left out of a listing that is too long.
	Total int
	// NamesOnly is true when the files in the archive cannot be opened.
	NamesOnly bool
}

func (l *Listing) add(entry Entry, limit int) {
	if entry.Path == "" || isSystemFile(entry.Path) {
		return
	}
	l.Total++
	if len(l.Entries) < limit {
		l.Entries = append(l.Entries, entry)
	}
}

// List returns what is in the archive.
func List(ctx context.Context, object Object, limits Limits) (Listing, error) {
	limits = limits.withDefaults()
	source := &objectSource{ctx: ctx, object: object, limit: limits.ReadBytes}
	if object.Format == SevenZip {
		listing, err := listSevenZip(source, object.Size, limits.Entries)
		if err != nil {
			return Listing{}, source.explain(err)
		}
		return listing, nil
	}

	archive, err := openZip(source)
	if err != nil {
		return Listing{}, source.explain(err)
	}
	listing := Listing{Entries: []Entry{}}
	for index, file := range archive.File {
		listing.add(Entry{
			Index:     index,
			Path:      cleanName(file.Name),
			Size:      listedSize(file.UncompressedSize64),
			IsDir:     isDir(file),
			Encrypted: file.Flags&flagEncrypted != 0,
		}, limits.Entries)
	}
	return listing, nil
}

// ReadEntry unpacks one file of a zip archive and returns its base name and bytes.
func ReadEntry(ctx context.Context, object Object, index int, limits Limits) (string, []byte, error) {
	limits = limits.withDefaults()
	source := &objectSource{ctx: ctx, object: object, limit: limits.ReadBytes}
	archive, err := openZip(source)
	if err != nil {
		return "", nil, source.explain(err)
	}
	if index < 0 || index >= len(archive.File) || isDir(archive.File[index]) {
		return "", nil, ErrEntryNotFound
	}

	file := archive.File[index]
	if file.Flags&flagEncrypted != 0 {
		return "", nil, ErrEncrypted
	}
	if file.UncompressedSize64 > uint64(limits.EntryBytes) {
		return "", nil, ErrEntryTooLarge
	}

	content, err := file.Open()
	if err != nil {
		return "", nil, source.explain(err)
	}
	defer content.Close()

	// The size above is what the archive claims, so the limit holds here as well.
	data, err := io.ReadAll(io.LimitReader(content, limits.EntryBytes))
	if err != nil {
		return "", nil, source.explain(err)
	}
	// Only at the end does the reader compare the size and checksum.
	if extra, err := io.ReadFull(content, make([]byte, 1)); extra > 0 {
		return "", nil, ErrEntryTooLarge
	} else if err != nil && !errors.Is(err, io.EOF) {
		return "", nil, source.explain(err)
	}
	return path.Base(cleanName(file.Name)), data, nil
}

func openZip(source *objectSource) (*zip.Reader, error) {
	if source.object.Format != Zip {
		return nil, zip.ErrFormat
	}
	archive, err := zip.NewReader(source, source.object.Size)
	// Unsafe names only matter to code that writes the files to disk.
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, err
	}
	return archive, nil
}

// objectSource gives random access to a stored object. It keeps the last window
// read, as the zip reader asks for many small pieces in a row.
type objectSource struct {
	ctx    context.Context
	object Object
	limit  int64

	window      []byte
	windowStart int64
	readBytes   int64
	// failure is the first error of the store itself, not of the archive.
	failure error
}

func (s *objectSource) ReadAt(target []byte, offset int64) (int, error) {
	copied := 0
	for copied < len(target) {
		position := offset + int64(copied)
		if position < 0 || position >= s.object.Size {
			return copied, io.EOF
		}
		if position < s.windowStart || position >= s.windowStart+int64(len(s.window)) {
			if err := s.load(position); err != nil {
				return copied, err
			}
		}
		copied += copy(target[copied:], s.window[position-s.windowStart:])
	}
	return copied, nil
}

func (s *objectSource) load(position int64) error {
	// Near the end the window reaches back instead: that is where the list is.
	start := min(position, max(s.object.Size-readWindow, 0))
	length := min(readWindow, s.object.Size-start)
	if s.readBytes+length > s.limit {
		return errReadLimit
	}
	window, err := s.object.ReadRange(s.ctx, start, length)
	if err != nil {
		s.failure = err
		return err
	}
	if int64(len(window)) != length {
		return io.ErrUnexpectedEOF
	}
	s.window, s.windowStart = window, start
	s.readBytes += length
	return nil
}

// explain tells a store that failed, worth a retry, from an archive that cannot be
// read, which never will be.
func (s *objectSource) explain(err error) error {
	if s.failure != nil {
		return s.failure
	}
	if errors.Is(err, ErrEncrypted) {
		return err
	}
	return fmt.Errorf("%w: %w", ErrUnreadable, err)
}

var errReadLimit = errors.New("it needs too much reading")

func listedSize(size uint64) int64 {
	return int64(min(size, 1<<62))
}

func isDir(file *zip.File) bool {
	return strings.HasSuffix(file.Name, "/") || strings.HasSuffix(file.Name, `\`)
}

// cleanName returns the path with plain separators and no empty or dot segments.
func cleanName(name string) string {
	name = strings.ToValidUTF8(strings.ReplaceAll(name, `\`, "/"), "\uFFFD")
	segments := strings.Split(name, "/")
	kept := segments[:0]
	for _, segment := range segments {
		if segment != "" && segment != "." && segment != ".." {
			kept = append(kept, segment)
		}
	}
	return strings.Join(kept, "/")
}

// isSystemFile matches what macOS adds to every archive it makes.
func isSystemFile(name string) bool {
	return name == "__MACOSX" || strings.HasPrefix(name, "__MACOSX/") || path.Base(name) == ".DS_Store"
}
