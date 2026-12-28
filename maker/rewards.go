package main

import (
	"encoding/binary"
	"fmt"
)

// The game has no G Rank quest without a large monster, so a G Rank quest whose monsters have no rewards at that rank
// (Bulldrome and the like) has no game table of plain items to borrow, and another monster's would give that monster's
// materials. It gets a table of the maker's own: items any G Rank quest may give.
const ownRem = "rem_own" // (in a subquest option: build puts the quest's own table's name)

var plainG = []struct{ item, count, pct int }{
	{350, 1, 20}, // Heavy Armor Sphere
	{351, 1, 15}, // King Armor Sphere
	{352, 1, 25}, // True Armor Sphere
	{356, 1, 10}, // Enduring Charm
	{355, 1, 5},  // Timeworn Charm
	{416, 1, 15}, // Monster Toughbone
	{417, 1, 10}, // Monster Slogbone
}

func ownRemName(id int) string { return fmt.Sprintf("rem_q%07d", id) }

// the table: a game table's head (a G Rank one's), these items
func (m *Maker) plainTable(like *QuestRec) ([]byte, error) {
	d, err := entryOf(like.File, linkPath(8, like.Link[8]))
	if err != nil {
		return nil, err
	}
	const first = 24
	if len(d) < first+4*(len(plainG)+1) {
		return nil, fmt.Errorf("reward table %s is too short", like.Link[8])
	}
	out := make([]byte, len(d))
	copy(out, d[:first])
	o := first
	for _, e := range plainG {
		binary.LittleEndian.PutUint16(out[o:], uint16(e.item))
		out[o+2], out[o+3] = byte(e.count), byte(e.pct)
		o += 4
	}
	out[o+3] = 0xff
	return out, nil
}
