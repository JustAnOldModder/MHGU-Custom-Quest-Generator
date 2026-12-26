package main

// Each large monster's base HP: the u32 at +0x38 of its enemy\data\emXXX_YY_dttune, in arc/enemy/emXXX_YY.arc. A quest's
// monster gets base x the HP multiplier of its stat row (em_nando_tbl), cut to a whole number (main 0xc04d8). Its
// variance byte (Boss.Diff, 0..2) is how many rows around the quest's row the game may roll.

import (
	"encoding/binary"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var emArc = regexp.MustCompile(`^em(\d{3})_(\d{2})\.arc$`)

// the dttune entry of an enemy archive, reading only its table and that entry
func arcBaseHP(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()
	head := make([]byte, 12)
	if _, err := io.ReadFull(f, head); err != nil || string(head[:4]) != "ARC\x00" {
		return 0
	}
	table := make([]byte, 12+0x50*int(binary.LittleEndian.Uint16(head[6:])))
	copy(table, head)
	if _, err := io.ReadFull(f, table[12:]); err != nil {
		return 0
	}
	toc, err := arcTable(table)
	if err != nil {
		return 0
	}
	for _, t := range toc {
		if !strings.HasSuffix(t.Path, "_dttune") || t.CSize > 1<<20 {
			continue
		}
		raw := make([]byte, t.CSize)
		if _, err := f.ReadAt(raw, int64(t.Off)); err != nil {
			return 0
		}
		t.Off = 0
		if d, err := t.read(raw); err == nil && len(d) >= 0x3c && string(d[:4]) == "DTT\x00" {
			return int(binary.LittleEndian.Uint32(d[0x38:]))
		}
	}
	return 0
}

// base HP by monster ID (variant<<8 | em): the game's files, then DE's, then the other switched-on mods'
func loadBaseHP(in *Install) map[int]int {
	out := map[int]int{}
	scan := func(root string) {
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			m := emArc.FindStringSubmatch(strings.ToLower(d.Name()))
			if m == nil || !strings.EqualFold(filepath.Base(filepath.Dir(p)), "enemy") {
				return nil
			}
			if hp := arcBaseHP(p); hp > 0 {
				em, _ := strconv.Atoi(m[1])
				variant, _ := strconv.Atoi(m[2])
				out[variant<<8|em] = hp
			}
			return nil
		})
	}
	scan(filepath.Join(in.GameDir, "arc"))
	if in.DEDir != "" {
		scan(in.DEDir)
	}
	mods := filepath.Join(in.Root, "mods")
	ents, _ := os.ReadDir(mods)
	off := modsOff(in.Root)
	for _, e := range ents {
		name := e.Name()
		if strings.HasPrefix(name, ".") || strings.EqualFold(name, in.DEName) || off[strings.ToLower(name)] {
			continue
		}
		scan(filepath.Join(mods, name))
	}
	return out
}
