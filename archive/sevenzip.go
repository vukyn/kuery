package archive

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"unicode/utf16"

	"github.com/ulikunitz/xz/lzma"
)

// Only the list of a 7z archive is read. Its files are packed together, so opening
// one can mean unpacking all those before it.
//
// The format is described in 7zFormat.txt of the 7-Zip sources. Every number below
// comes from an upload: check it before it sizes anything.

const (
	sevenZipStartSize = 32

	// maxSevenZipList bounds the list, also after unpacking.
	maxSevenZipList  = 16 << 20
	maxSevenZipFiles = 1_000_000
	maxSevenZipParts = 64
)

const (
	tagEnd              = 0x00
	tagHeader           = 0x01
	tagArchiveInfo      = 0x02
	tagMainStreams      = 0x04
	tagFiles            = 0x05
	tagPackInfo         = 0x06
	tagUnpackInfo       = 0x07
	tagSubStreams       = 0x08
	tagSize             = 0x09
	tagCRC              = 0x0A
	tagFolder           = 0x0B
	tagUnpackSize       = 0x0C
	tagUnpackStreamsNum = 0x0D
	tagEmptyStream      = 0x0E
	tagEmptyFile        = 0x0F
	tagNames            = 0x11
	tagPackedHeader     = 0x17
)

var (
	sevenZipSignature = []byte{'7', 'z', 0xBC, 0xAF, 0x27, 0x1C}

	methodCopy = []byte{0x00}
	methodLZMA = []byte{0x03, 0x01, 0x01}
	methodAES  = []byte{0x06, 0xF1, 0x07, 0x01}

	errSevenZip       = errors.New("not a valid 7z archive")
	errSevenZipMethod = errors.New("the 7z archive uses a feature that is not supported")
	errSevenZipSize   = errors.New("the 7z archive lists too much")
)

// packedFolder is a group of files packed as one.
type packedFolder struct {
	method    []byte
	settings  []byte
	parts     int
	size      uint64
	hasCRC    bool
	encrypted bool
}

type packedFile struct {
	size      uint64
	encrypted bool
}

type sevenZipStreams struct {
	packStart uint64
	packSizes []uint64
	folders   []packedFolder
	files     []packedFile
}

func listSevenZip(source io.ReaderAt, size int64, limit int) (Listing, error) {
	header, err := readSevenZipHeader(source, size)
	if err != nil {
		return Listing{}, err
	}
	if len(header) == 0 {
		return Listing{Entries: []Entry{}}, nil
	}
	list := &sevenZipReader{data: header}
	if list.byte() != tagHeader {
		return Listing{}, errSevenZip
	}
	return list.listing(limit)
}

// readSevenZipHeader returns the list, unpacked when needed.
func readSevenZipHeader(source io.ReaderAt, size int64) ([]byte, error) {
	start := make([]byte, sevenZipStartSize)
	if size < sevenZipStartSize {
		return nil, errSevenZip
	}
	if _, err := source.ReadAt(start, 0); err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(start, sevenZipSignature) || crc32.ChecksumIEEE(start[12:]) != binary.LittleEndian.Uint32(start[8:]) {
		return nil, errSevenZip
	}
	header, err := readPart(source, size, binary.LittleEndian.Uint64(start[12:]), binary.LittleEndian.Uint64(start[20:]))
	if err != nil {
		return nil, err
	}
	if crc32.ChecksumIEEE(header) != binary.LittleEndian.Uint32(start[28:]) {
		return nil, errSevenZip
	}
	if len(header) == 0 || header[0] != tagPackedHeader {
		return header, nil
	}

	packed := &sevenZipReader{data: header[1:]}
	streams := packed.streams()
	if packed.err != nil {
		return nil, packed.err
	}
	if len(streams.folders) != 1 || len(streams.packSizes) == 0 {
		return nil, errSevenZipMethod
	}
	folder := streams.folders[0]
	if folder.encrypted {
		return nil, ErrEncrypted
	}
	if folder.parts != 1 {
		return nil, errSevenZipMethod
	}
	if folder.size > maxSevenZipList {
		return nil, errSevenZipSize
	}
	content, err := readPart(source, size, streams.packStart, streams.packSizes[0])
	if err != nil {
		return nil, err
	}
	return unpackHeader(folder, content)
}

// readPart reads a part of the archive whose place is counted from its start block.
func readPart(source io.ReaderAt, size int64, offset uint64, length uint64) ([]byte, error) {
	if length > maxSevenZipList {
		return nil, errSevenZipSize
	}
	room := uint64(size - sevenZipStartSize)
	if offset > room || length > room-offset {
		return nil, errSevenZip
	}
	part := make([]byte, length)
	if _, err := source.ReadAt(part, sevenZipStartSize+int64(offset)); err != nil {
		return nil, err
	}
	return part, nil
}

func unpackHeader(folder packedFolder, content []byte) ([]byte, error) {
	if bytes.Equal(folder.method, methodCopy) {
		return content, nil
	}
	if !bytes.Equal(folder.method, methodLZMA) || len(folder.settings) != 5 {
		return nil, errSevenZipMethod
	}
	// A .lzma file starts with the same settings followed by the size. The window
	// never has to be larger than what is unpacked, whatever the archive asks for.
	head := bytes.Clone(folder.settings)
	window := min(uint64(binary.LittleEndian.Uint32(head[1:])), max(folder.size, lzma.MinDictCap))
	binary.LittleEndian.PutUint32(head[1:], uint32(window))
	head = binary.LittleEndian.AppendUint64(head, folder.size)

	config := lzma.ReaderConfig{DictCap: max(int(window), lzma.MinDictCap)}
	reader, err := config.NewReader(io.MultiReader(bytes.NewReader(head), bytes.NewReader(content)))
	if err != nil {
		return nil, err
	}
	header := make([]byte, folder.size)
	if _, err := io.ReadFull(reader, header); err != nil {
		return nil, err
	}
	return header, nil
}

// sevenZipReader reads the list front to back. After the first error it returns
// zeros, and err says what went wrong.
type sevenZipReader struct {
	data []byte
	err  error
}

func (r *sevenZipReader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
	r.data = nil
}

func (r *sevenZipReader) byte() byte {
	part := r.bytes(1)
	if part == nil {
		return 0
	}
	return part[0]
}

func (r *sevenZipReader) bytes(count uint64) []byte {
	if count > uint64(len(r.data)) {
		r.fail(errSevenZip)
		return nil
	}
	part := r.data[:count]
	r.data = r.data[count:]
	return part
}

// number reads 1 to 9 bytes: the leading ones of the first tell how many follow.
func (r *sevenZipReader) number() uint64 {
	first := r.byte()
	var value uint64
	for i := range 8 {
		mask := byte(0x80) >> i
		if first&mask == 0 {
			return value | uint64(first&(mask-1))<<(8*i)
		}
		value |= uint64(r.byte()) << (8 * i)
	}
	return value
}

// count reads a number of things that are walked one by one.
func (r *sevenZipReader) count(limit uint64) int {
	value := r.number()
	if value > limit {
		r.fail(errSevenZipSize)
		return 0
	}
	return int(value)
}

func (r *sevenZipReader) expect(tag byte) {
	if r.byte() != tag {
		r.fail(errSevenZip)
	}
}

// inline refuses data kept outside the list, which no known program writes.
func (r *sevenZipReader) inline() {
	if r.byte() != 0 {
		r.fail(errSevenZipMethod)
	}
}

// checksums skips a block of checksums and returns which of them are there.
func (r *sevenZipReader) checksums(count int) bitList {
	var present bitList
	if r.byte() == 0 {
		present = r.bytes(uint64(count+7) / 8)
	} else {
		present = bytes.Repeat([]byte{0xFF}, (count+7)/8)
	}
	found := 0
	for i := range count {
		if present.at(i) {
			found++
		}
	}
	r.bytes(uint64(found) * 4)
	return present
}

type bitList []byte

func (b bitList) at(index int) bool {
	return index/8 < len(b) && b[index/8]&(0x80>>(index%8)) != 0
}

func (r *sevenZipReader) streams() sevenZipStreams {
	var streams sevenZipStreams
	tag := r.byte()
	if tag == tagPackInfo {
		r.packInfo(&streams)
		tag = r.byte()
	}
	if tag == tagUnpackInfo {
		r.unpackInfo(&streams)
		tag = r.byte()
	}
	if tag == tagSubStreams {
		r.subStreams(&streams)
		tag = r.byte()
	} else {
		for _, folder := range streams.folders {
			streams.files = append(streams.files, packedFile{size: folder.size, encrypted: folder.encrypted})
		}
	}
	if tag != tagEnd {
		r.fail(errSevenZip)
	}
	return streams
}

func (r *sevenZipReader) packInfo(streams *sevenZipStreams) {
	streams.packStart = r.number()
	count := r.count(maxSevenZipFiles)
	for r.err == nil {
		switch r.byte() {
		case tagEnd:
			return
		case tagSize:
			for i := 0; i < count && r.err == nil; i++ {
				streams.packSizes = append(streams.packSizes, r.number())
			}
		case tagCRC:
			r.checksums(count)
		default:
			r.fail(errSevenZip)
		}
	}
}

func (r *sevenZipReader) unpackInfo(streams *sevenZipStreams) {
	r.expect(tagFolder)
	count := r.count(maxSevenZipFiles)
	r.inline()
	var outputs, mainOutputs []int
	for i := 0; i < count && r.err == nil; i++ {
		folder, output, mainOutput := r.folder()
		streams.folders = append(streams.folders, folder)
		outputs = append(outputs, output)
		mainOutputs = append(mainOutputs, mainOutput)
	}
	r.expect(tagUnpackSize)
	for i := range streams.folders {
		for output := range outputs[i] {
			size := r.number()
			if output == mainOutputs[i] {
				streams.folders[i].size = size
			}
		}
	}
	tag := r.byte()
	if tag == tagCRC {
		present := r.checksums(len(streams.folders))
		for i := range streams.folders {
			streams.folders[i].hasCRC = present.at(i)
		}
		tag = r.byte()
	}
	if tag != tagEnd {
		r.fail(errSevenZip)
	}
}

// folder also returns how many outputs its parts have, and which of them is the
// result: the one no other part takes in.
func (r *sevenZipReader) folder() (folder packedFolder, outputs int, mainOutput int) {
	folder.parts = r.count(maxSevenZipParts)
	inputs := 0
	for i := 0; i < folder.parts && r.err == nil; i++ {
		flags := r.byte()
		method := r.bytes(uint64(flags & 0x0F))
		partInputs, partOutputs := 1, 1
		if flags&0x10 != 0 {
			partInputs, partOutputs = r.count(maxSevenZipParts), r.count(maxSevenZipParts)
		}
		var settings []byte
		if flags&0x20 != 0 {
			settings = r.bytes(r.number())
		}
		if flags&0x80 != 0 {
			r.fail(errSevenZipMethod)
		}
		inputs += partInputs
		outputs += partOutputs
		folder.method, folder.settings = method, settings
		folder.encrypted = folder.encrypted || bytes.Equal(method, methodAES)
	}
	if outputs == 0 || inputs < outputs-1 {
		r.fail(errSevenZip)
		return folder, 0, 0
	}

	used := make([]bool, outputs)
	for range outputs - 1 {
		r.number()
		if output := r.number(); output < uint64(outputs) {
			used[output] = true
		}
	}
	if packed := inputs - (outputs - 1); packed > 1 {
		for range packed {
			r.number()
		}
	}
	for mainOutput < outputs-1 && used[mainOutput] {
		mainOutput++
	}
	return folder, outputs, mainOutput
}

func (r *sevenZipReader) subStreams(streams *sevenZipStreams) {
	counts := make([]int, len(streams.folders))
	for i := range counts {
		counts[i] = 1
	}
	tag := r.byte()
	if tag == tagUnpackStreamsNum {
		total := 0
		for i := range counts {
			counts[i] = r.count(uint64(maxSevenZipFiles - total))
			total += counts[i]
		}
		tag = r.byte()
	}

	hasSizes := tag == tagSize
	unchecked := 0
	for i, folder := range streams.folders {
		// The size of the last file is what the others leave.
		left := folder.size
		for file := 0; file < counts[i] && r.err == nil; file++ {
			size := left
			if file < counts[i]-1 {
				if !hasSizes {
					r.fail(errSevenZip)
				}
				size = r.number()
			}
			if size > left {
				r.fail(errSevenZip)
			}
			left -= min(size, left)
			streams.files = append(streams.files, packedFile{size: size, encrypted: folder.encrypted})
		}
		if counts[i] != 1 || !folder.hasCRC {
			unchecked += counts[i]
		}
	}
	if hasSizes {
		tag = r.byte()
	}
	if tag == tagCRC {
		r.checksums(unchecked)
		tag = r.byte()
	}
	if tag != tagEnd {
		r.fail(errSevenZip)
	}
}

func (r *sevenZipReader) listing(limit int) (Listing, error) {
	listing := Listing{Entries: []Entry{}, NamesOnly: true}
	tag := r.byte()
	if tag == tagArchiveInfo {
		for r.err == nil && r.byte() != tagEnd {
			r.bytes(r.number())
		}
		tag = r.byte()
	}
	var streams sevenZipStreams
	if tag == tagMainStreams {
		streams = r.streams()
		tag = r.byte()
	}
	if r.err != nil {
		return Listing{}, r.err
	}
	if tag == tagEnd {
		return listing, nil
	}
	if tag != tagFiles {
		return Listing{}, errSevenZipMethod
	}

	count := r.count(maxSevenZipFiles)
	var withoutContent, emptyFiles bitList
	var names []byte
	for r.err == nil {
		tag := r.byte()
		if tag == tagEnd {
			break
		}
		block := &sevenZipReader{data: r.bytes(r.number())}
		switch tag {
		case tagEmptyStream:
			withoutContent = block.data
		case tagEmptyFile:
			emptyFiles = block.data
		case tagNames:
			block.inline()
			names = block.data
			r.err = errors.Join(r.err, block.err)
		}
	}
	if r.err != nil {
		return Listing{}, r.err
	}

	nextFile, nextEmpty := 0, 0
	for index := range count {
		var rawName []byte
		var found bool
		rawName, names, found = cutName(names)
		if !found {
			return Listing{}, errSevenZip
		}
		entry := Entry{Index: index}
		if withoutContent.at(index) {
			// What has no content is a folder, unless marked as an empty file.
			entry.IsDir = !emptyFiles.at(nextEmpty)
			nextEmpty++
		} else {
			if nextFile >= len(streams.files) {
				return Listing{}, errSevenZip
			}
			file := streams.files[nextFile]
			nextFile++
			entry.Size, entry.Encrypted = listedSize(file.size), file.encrypted
		}
		entry.Path = cleanName(decodeName(rawName))
		listing.add(entry, limit)
	}
	return listing, nil
}

// cutName splits off the first name; each ends with a two-byte zero.
func cutName(names []byte) (name []byte, rest []byte, found bool) {
	for i := 0; i+1 < len(names); i += 2 {
		if names[i] == 0 && names[i+1] == 0 {
			return names[:i], names[i+2:], true
		}
	}
	return nil, nil, false
}

func decodeName(raw []byte) string {
	units := make([]uint16, len(raw)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(raw[2*i:])
	}
	return string(utf16.Decode(units))
}
