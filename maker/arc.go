package main

// MT Framework ARC archives as MHGU uses them (version 0x11): 'ARC\0', u16 version, u16 count, u32 0, then count x 0x50
// entries {char path[64] (backslashes, no extension), u32 type hash, u32 compressed size, u32 size | flags << 29,
// u32 offset}, then the zlib streams. GU writes flags 2 on every entry and starts the data at the header size rounded
// up to 0x8000.

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync"
)

type ArcEntry struct {
	Path string
	Type uint32
	Data []byte
}

type arcTOC struct {
	Path       string
	Type       uint32
	Off, CSize uint32
	Size       uint32
}

func arcTable(b []byte) ([]arcTOC, error) {
	if len(b) < 12 || string(b[:4]) != "ARC\x00" {
		return nil, errors.New("not an ARC file")
	}
	n := int(binary.LittleEndian.Uint16(b[6:]))
	if 12+0x50*n > len(b) {
		return nil, errors.New("ARC table cut short")
	}
	out := make([]arcTOC, n)
	for i := 0; i < n; i++ {
		e := b[12+0x50*i:]
		name := e[:64]
		if k := bytes.IndexByte(name, 0); k >= 0 {
			name = name[:k]
		}
		out[i] = arcTOC{string(name), binary.LittleEndian.Uint32(e[64:]), binary.LittleEndian.Uint32(e[76:]),
			binary.LittleEndian.Uint32(e[68:]), binary.LittleEndian.Uint32(e[72:]) & 0x1fffffff}
	}
	return out, nil
}

func (t arcTOC) read(b []byte) ([]byte, error) {
	if int(t.Off)+int(t.CSize) > len(b) {
		return nil, fmt.Errorf("%s: data past the end of the archive", t.Path)
	}
	raw := b[t.Off : t.Off+t.CSize]
	if t.CSize == t.Size && (len(raw) == 0 || raw[0] != 0x78) {
		return append([]byte(nil), raw...), nil
	}
	r, err := zlibReader(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", t.Path, err)
	}
	defer zlibReaders.Put(r)
	d := make([]byte, 0, min(t.Size+1, 1<<20)) // (a damaged table's size: no huge buffer)
	w := bytes.NewBuffer(d)
	if _, err := w.ReadFrom(r); err != nil {
		return nil, fmt.Errorf("%s: %v", t.Path, err)
	}
	d = w.Bytes()
	if uint32(len(d)) != t.Size {
		return nil, fmt.Errorf("%s: %d bytes, the table says %d", t.Path, len(d), t.Size)
	}
	return d, nil
}

// the compressors and decompressors, kept: making one costs more than a quest file does
var (
	zlibWriters = sync.Pool{New: func() any { w, _ := zlib.NewWriterLevel(nil, zlib.BestCompression); return w }}
	zlibReaders sync.Pool
)

func zlibReader(raw []byte) (io.ReadCloser, error) {
	if r, ok := zlibReaders.Get().(io.ReadCloser); ok {
		if err := r.(zlib.Resetter).Reset(bytes.NewReader(raw), nil); err != nil {
			return nil, err
		}
		return r, nil
	}
	return zlib.NewReader(bytes.NewReader(raw))
}

func readArc(b []byte) ([]ArcEntry, error) {
	toc, err := arcTable(b)
	if err != nil {
		return nil, err
	}
	out := make([]ArcEntry, len(toc))
	for i, t := range toc {
		d, err := t.read(b)
		if err != nil {
			return nil, err
		}
		out[i] = ArcEntry{t.Path, t.Type, d}
	}
	return out, nil
}

func buildArc(ents []ArcEntry) ([]byte, error) {
	n := len(ents)
	hdr := 12 + 0x50*n
	start := (hdr + 0x7fff) / 0x8000 * 0x8000
	table := make([]byte, 0, 0x50*n)
	var blobs bytes.Buffer
	off := start
	for _, e := range ents {
		if len(e.Path) >= 64 {
			return nil, fmt.Errorf("path too long for an ARC entry: %s", e.Path)
		}
		var z bytes.Buffer
		w := zlibWriters.Get().(*zlib.Writer)
		w.Reset(&z)
		w.Write(e.Data)
		w.Close()
		zlibWriters.Put(w)
		rec := make([]byte, 0x50)
		copy(rec, e.Path)
		binary.LittleEndian.PutUint32(rec[64:], e.Type)
		binary.LittleEndian.PutUint32(rec[68:], uint32(z.Len()))
		binary.LittleEndian.PutUint32(rec[72:], uint32(len(e.Data))|2<<29)
		binary.LittleEndian.PutUint32(rec[76:], uint32(off))
		table = append(table, rec...)
		blobs.Write(z.Bytes())
		off += z.Len()
	}
	out := make([]byte, start, start+blobs.Len())
	copy(out, "ARC\x00")
	binary.LittleEndian.PutUint16(out[4:], 0x11)
	binary.LittleEndian.PutUint16(out[6:], uint16(n))
	copy(out[12:], table)
	return append(out, blobs.Bytes()...), nil
}

// the size of an archive with its data right after its table (as the plugin packs it into an online image)
func packedSize(b []byte) int {
	toc, err := arcTable(b)
	if err != nil {
		return len(b)
	}
	n := 12 + 0x50*len(toc)
	for _, t := range toc {
		n += int(t.CSize)
	}
	return n
}
