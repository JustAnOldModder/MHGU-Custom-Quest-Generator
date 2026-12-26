package main

// The supply box, edited by hand: a custom quest shows the usual supplies (those of the game's quest it takes them
// from, with the capture items or the Paw Pass Ticket), and you may change them: what is in the camp box from the
// start, and what each delivery brings during the quest. A changed box goes into the quest's own supply table
// (maker.go), and is kept beside the quest in q<ID>.supply with the table it was made from, so that saving again
// starts from that.

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

const (
	subquestDelivery = 4 // a delivery's label is its condition: 1 timed, 2 a hunt, 4 the subquest
	suppSlots        = 40
	maxSupplyCount   = 99
)

// the supply items no loadout's pouch takes: Map, Guild Flag, Paw Pass Ticket
var supplyOnly = map[int]bool{0x6b3: true, 0x844: true, pawPass: true}

type SupplyItem struct {
	Item  int `json:"item"`
	Count int `json:"count"`
}

type SupplyGroup struct {
	Label int          `json:"label"` // 0: in the box from the start; else the delivery (questData +0x58)
	Items []SupplyItem `json:"items"`
}

type supplySide struct {
	Table  string        `json:"table"` // the game's supply table it comes from
	Base   []byte        `json:"base"`  // that table, before your changes
	Groups []SupplyGroup `json:"groups"`
}

func (m *Maker) supplyPath(id int) string {
	return filepath.Join(m.in.OutDir, "loc", "arc", "quest", fmt.Sprintf("q%07d.supply", id))
}

func (m *Maker) supplyRead(id int) *supplySide {
	b, err := os.ReadFile(m.supplyPath(id))
	if err != nil {
		return nil
	}
	s := &supplySide{}
	if json.Unmarshal(b, s) != nil {
		return nil
	}
	return s
}

// a supply table with nothing in it (float 1.0, u32 1, 40 empty entries)
func emptySupp() []byte {
	b := make([]byte, 8+4*suppSlots)
	binary.LittleEndian.PutUint32(b, 0x3f800000)
	binary.LittleEndian.PutUint32(b[4:], 1)
	return b
}

type suppEnt struct{ item, count, mark int }

// a table's entries, split at the delivery marks: the box at the start (label 0) first
func suppBlocks(b []byte) (labels []int, blocks map[int][]suppEnt, last int) {
	labels, blocks = []int{0}, map[int][]suppEnt{}
	label := 0
	last = -1 // where the last mark is
	for i := 0; i < suppSlots && 8+4*i+4 <= len(b); i++ {
		o := 8 + 4*i
		e := suppEnt{int(binary.LittleEndian.Uint16(b[o:])), int(b[o+2]), int(b[o+3])}
		if e.mark != 0 {
			label, last = e.mark, i
			if !slices.Contains(labels, label) {
				labels = append(labels, label)
			}
		}
		if e.item != 0 || e.mark != 0 {
			blocks[label] = append(blocks[label], e)
		}
	}
	return
}

// entries as the list shown: a row for each slot of the box
func listOf(es []suppEnt) []SupplyItem {
	out := []SupplyItem{}
	for _, e := range es {
		if e.item != 0 {
			out = append(out, SupplyItem{e.item, e.count})
		}
	}
	return out
}

// the most one slot holds: what a hunter carries of the item (a bigger stack can't be picked up)
func (m *Maker) slotMax(item int) int {
	if m.gear != nil && item >= 0 && item < len(m.gear.itemMax) && m.gear.itemMax[item] > 0 {
		return min(m.gear.itemMax[item], maxSupplyCount)
	}
	return maxSupplyCount
}

func emptyBox(b []byte) bool {
	for _, g := range groupsOf(b) {
		if len(g.Items) > 0 {
			return false
		}
	}
	return true
}

// a box for a quest whose own source supplies nothing (the game's EX Deviant quests): that of the game's hunts of
// the rank (G Rank for EX and Musou)
func (m *Maker) fallbackSupp(objective string, star, em int) (string, []byte) {
	rank := rankOfStar(star)
	if star > 100 {
		star = 14
	}
	var names []string
	if t := m.cat.template(objective, star, em); t != nil {
		names = append(names, t.Link[13])
	}
	if t := m.cat.template("hunt", star, em); t != nil {
		names = append(names, t.Link[13])
	}
	for _, name := range append(names, m.cat.capSupp[rank]...) {
		if d, err := m.ix.resource(linkPath(13, name)); err == nil && !emptyBox(d) {
			return name, d
		}
	}
	return "", nil
}

// the groups that can reach the hunters of a quest without a subquest
func shownGroups(g []SupplyGroup) []SupplyGroup {
	return slices.DeleteFunc(g, func(x SupplyGroup) bool { return x.Label == subquestDelivery })
}

func groupsOf(b []byte) []SupplyGroup {
	labels, blocks, _ := suppBlocks(b)
	var out []SupplyGroup
	for _, l := range labels {
		out = append(out, SupplyGroup{l, listOf(blocks[l])})
	}
	return out
}

// your list, checked: empty rows dropped, each slot's count within what a hunter carries
func (m *Maker) checkSupply(in []SupplyGroup) ([]SupplyGroup, error) {
	out := []SupplyGroup{}
	for _, g := range in {
		var es []suppEnt
		for _, e := range g.Items {
			if e.Item == 0 {
				continue
			}
			if m.gear != nil && m.gear.item[e.Item] == nil && !supplyOnly[e.Item] {
				return nil, fmt.Errorf("supply box: item %d can't go in a supply box", e.Item)
			}
			es = append(es, suppEnt{e.Item, clampInt(e.Count, 1, m.slotMax(e.Item)), 0})
		}
		out = append(out, SupplyGroup{g.Label, listOf(es)})
	}
	return out, nil
}

// the usual table with your list: a group left as it was keeps the game's own entries (unless they don't all fit)
func customSupp(usual []byte, groups []SupplyGroup) ([]byte, error) {
	labels, blocks, last := suppBlocks(usual)
	pinned := labels[len(labels)-1]
	want := map[int][]suppEnt{}
	for _, g := range groups {
		l := g.Label
		if !slices.Contains(labels, l) {
			labels = append(labels, l)
		}
		for _, e := range g.Items {
			want[l] = append(want[l], suppEnt{e.Item, e.Count, 0})
		}
	}
	build := func(keep bool) []suppEnt {
		var out []suppEnt
		for _, l := range labels {
			if l != 0 && len(want[l]) == 0 { // (a delivery with nothing in it takes no slot)
				continue
			}
			es := blocks[l]
			if !keep || !slices.Equal(listOf(es), listOf(want[l])) {
				es = nil
				for _, e := range listOf(want[l]) {
					es = append(es, suppEnt{e.Item, e.Count, 0})
				}
				if l != 0 {
					es[0].mark = l
				}
			}
			// (the last delivery at entry 32, where the game's tables had it, when the rest fits before it)
			if l != 0 && l == pinned && last == 32 && len(out) <= 32 && 32+len(es) <= suppSlots {
				out = append(out, make([]suppEnt, 32-len(out))...)
			}
			out = append(out, es...)
		}
		return out
	}
	es := build(true)
	if len(es) > suppSlots {
		es = build(false)
	}
	if len(es) > suppSlots {
		return nil, fmt.Errorf("the supply box has %d slots in all and yours needs %d: remove some", suppSlots, len(es))
	}
	b := append([]byte(nil), usual[:8]...)
	for _, e := range append(es, make([]suppEnt, suppSlots-len(es))...) {
		b = binary.LittleEndian.AppendUint16(b, uint16(e.item))
		b = append(b, byte(e.count), byte(e.mark))
	}
	return b, nil
}
