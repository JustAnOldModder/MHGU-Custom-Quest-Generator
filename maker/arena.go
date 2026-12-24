package main

// Arena quests: the hunters take one of 5 fixed loadouts, made in the maker (loadout.go) from scratch. An Arena quest
// of ours has an ID with a 2 in its ten-thousands digit (1020100..1020199: a hunter challenge quest to the game, main
// 0x3b5af0); its quest data starts from the game's own Arena quest nearest in rank (20001.. on the Hub, flags 0x42)
// for what the maker doesn't set, and its loadouts go to q%07d.ace beside its archive: 'CQAE', u32 1, u32 0, u32
// size, the entry (cAcPlayerEquip, 942 bytes), then 'CQAX' and the talismans' slots. The plugin gives the entry to
// the game (main 0x3a998) and online sends it with the quest.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

var errNoArena = errors.New("the game's Arena quests (20001 and on) were not found in its quest archives: Arena quests can't be made")

// the game's Arena quests on the Hub: the templates of ours
func arenaTemplates(ix *Index) []*QuestRec {
	var out []*QuestRec
	for id := 20001; id < 20100; id++ {
		if q := ix.ByID[id]; q != nil && q.QD.u16(0x16f) == 0x42 {
			out = append(out, q)
		}
	}
	return out
}

// an Arena quest's template: the game's Arena quest nearest to its star
func (m *Maker) arenaTemplate(star int) *QuestRec {
	var best *QuestRec
	for _, q := range m.arenaTpl {
		if best == nil || abs(q.QD.Star()-star) < abs(best.QD.Star()-star) {
			best = q
		}
	}
	return best
}

// the maps of the game's Arena quests
func (m *Maker) arenaStages() []int {
	seen := map[int]bool{}
	out := []int{}
	for _, q := range m.arenaTpl {
		if st := q.QD.Stage(); !seen[st] {
			seen[st] = true
			out = append(out, st)
		}
	}
	sort.Ints(out)
	return out
}

func (m *Maker) acePath(id int) string {
	return filepath.Join(m.in.OutDir, "loc", "arc", "quest", fmt.Sprintf("q%07d.ace", id))
}

// a quest's .ace: its loadouts as the game's entry, then the talismans' slots
func aceFile(id int, l *Loadout) []byte {
	base := make([]byte, aceEntry)
	base[4] = 2 // (as every game entry has it)
	e := encodeEntry(base, id, l)
	b := make([]byte, 16, 16+len(e)+9)
	copy(b, "CQAE")
	binary.LittleEndian.PutUint32(b[4:], 1)
	binary.LittleEndian.PutUint32(b[12:], uint32(len(e)))
	b = append(b, e...)
	b = append(b, "CQAX"...)
	for _, x := range l.Sets {
		b = append(b, byte(x.Charm.Slots))
	}
	return b
}

// an Arena quest of ours: its entry and its talismans' slots (nil: a file from before the loadout editor), or nil
func (m *Maker) aceRead(id int) ([]byte, []byte) {
	b, err := os.ReadFile(m.acePath(id))
	if err != nil || len(b) < 16 || string(b[:4]) != "CQAE" {
		return nil, nil
	}
	n := int(binary.LittleEndian.Uint32(b[12:]))
	if n != aceEntry || len(b) < 16+n {
		return nil, nil
	}
	e, rest := b[16:16+n], b[16+n:]
	if len(rest) >= 9 && string(rest[:4]) == "CQAX" {
		return e, rest[4:9]
	}
	return e, nil
}
