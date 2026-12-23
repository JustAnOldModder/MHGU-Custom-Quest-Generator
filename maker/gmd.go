package main

// GMD text files: 'GMD\0', u32 version, u32 language, u32 unk, u64 0, u32 strings, u32 labels, u32 string bytes,
// u32 name length, name\0, (label tables), then the NUL-terminated UTF-8 strings at the end of the file.

import (
	"bytes"
	"encoding/binary"
	"errors"
)

func gmdStrings(b []byte) ([]string, error) {
	if len(b) < 0x28 || string(b[:4]) != "GMD\x00" {
		return nil, errors.New("not a GMD file")
	}
	sc := int(binary.LittleEndian.Uint32(b[0x18:]))
	ss := int(binary.LittleEndian.Uint32(b[0x20:]))
	if ss > len(b) {
		return nil, errors.New("GMD strings cut short")
	}
	parts := bytes.Split(b[len(b)-ss:], []byte{0})
	out := make([]string, 0, sc)
	for i := 0; i < sc && i < len(parts); i++ {
		out = append(out, string(parts[i]))
	}
	for len(out) < sc {
		out = append(out, "")
	}
	return out, nil
}

func gmdUnk(b []byte) uint32 {
	if len(b) < 0x10 {
		return 0
	}
	return binary.LittleEndian.Uint32(b[0xc:])
}

// a quest text GMD: no labels, as the game's own quest GMDs
func gmdBuild(name string, strs []string, unk uint32) []byte {
	var body bytes.Buffer
	for _, s := range strs {
		body.WriteString(s)
		body.WriteByte(0)
	}
	h := make([]byte, 0x28)
	copy(h, "GMD\x00")
	binary.LittleEndian.PutUint32(h[4:], 0x10302)
	binary.LittleEndian.PutUint32(h[0xc:], unk)
	binary.LittleEndian.PutUint32(h[0x18:], uint32(len(strs)))
	binary.LittleEndian.PutUint32(h[0x20:], uint32(body.Len()))
	binary.LittleEndian.PutUint32(h[0x24:], uint32(len(name)))
	out := append(h, name...)
	out = append(out, 0)
	return append(out, body.Bytes()...)
}
