package main

// A campaign quest never pays a Hyper material or Hyper Hunter ticket before the game itself would: before the star of
// the first Hyper quest of the Hub that rewards it (HR6, HR7, G2, G3 or G4; event quests aside). A reward table holding
// one that comes later is copied for the quest without it: the other items of that reward box share its chance.

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// the Hyper materials and Hyper Hunter tickets by the star they come at first: the free shop's own table (its Palico
// scraps are in no quest's rewards, so they are not here)
var hyperItems = []struct {
	star  int
	items []int
}{
	{6, []int{ // HR6
		473, 475, 480, 485, 490, 492, 494, 496, 498, 504, 508, 510, 512, 514, 695, 705, 722, 743, 787, 799,
		823, 833, 853, 869, 928, 951, 967, 983, 1001, 1060, 1115, 1136, 1186, 1837,
	}},
	{7, []int{ // HR7
		476, 481, 488, 500, 502, 506, 516, 891, 909, 1033, 1093, 1107, 1200, 1216, 1230, 1258, 1292, 1315,
		1340, 1366, 1392, 1422, 1464, 1504, 1524, 1838, 1839,
	}},
	{12, []int{ // G2
		474, 477, 482, 486, 491, 495, 509, 696, 706, 800, 854, 929, 984, 1840,
	}},
	{13, []int{ // G3
		478, 483, 493, 497, 499, 505, 511, 513, 515, 723, 773, 788, 824, 834, 870, 952, 968, 1002, 1014, 1046,
		1116, 1137, 1162, 1187, 1841,
	}},
	{14, []int{ // G4
		479, 484, 487, 489, 501, 503, 507, 517, 744, 892, 910, 1034, 1061, 1094, 1108, 1155, 1171, 1201, 1217,
		1231, 1259, 1293, 1316, 1341, 1367, 1393, 1423, 1435, 1465, 1505, 1525, 1842,
	}},
}

var hyperStar = func() map[int]int { // item -> that star
	out := map[int]int{}
	for _, t := range hyperItems {
		for _, i := range t.items {
			out[i] = t.star
		}
	}
	return out
}()

// a reward table: {f32, u32}, 8 x {u8, u8} (one pair a reward box), 40 x {u16 item, u8 count, u8 chance}; each box's
// rows end with {0, 0, 0, 255}
const (
	remPairs = 8
	remFirst = 8 + 2*remPairs
	remSize  = remFirst + 4*40
)

type remBox struct {
	pair [2]byte
	rows [][4]byte
}

func parseRem(d []byte) ([]remBox, bool) {
	if len(d) != remSize {
		return nil, false
	}
	var out []remBox
	var rows [][4]byte
	for o := remFirst; o < remSize; o += 4 {
		r := [4]byte(d[o : o+4])
		if r != [4]byte{0, 0, 0, 255} {
			rows = append(rows, r)
			continue
		}
		if len(out) == remPairs {
			return nil, false
		}
		p := 8 + 2*len(out)
		out = append(out, remBox{[2]byte{d[p], d[p+1]}, rows})
		rows = nil
	}
	for _, r := range rows {
		if r != [4]byte{} { // (rows after the last end mark: not this layout)
			return nil, false
		}
	}
	return out, true
}

func remItem(r [4]byte) int { return int(binary.LittleEndian.Uint16(r[:2])) }

// the chances of the rows left, raised in proportion to make up the box's total again (largest remainders first)
func shareChances(rows [][4]byte, total int) {
	rest := 0
	for _, r := range rows {
		rest += int(r[3])
	}
	left := total
	over := make([]int, len(rows))
	order := make([]int, len(rows))
	for i := range rows {
		v := int(rows[i][3]) * total
		rows[i][3], over[i], order[i] = byte(v/rest), v%rest, i
		left -= v / rest
	}
	sort.SliceStable(order, func(a, b int) bool { return over[order[a]] > over[order[b]] })
	for _, i := range order[:left] {
		rows[i][3]++
	}
}

// a reward table without the items drop names; a box left with none goes. boxes: how many are left; changed: whether
// anything went (else out is d)
func remWithout(d []byte, drop func(item int) bool) (out []byte, boxes int, changed bool) {
	in, ok := parseRem(d)
	if !ok {
		return d, 0, false
	}
	out = make([]byte, remSize)
	copy(out, d[:8])
	o := remFirst
	for _, b := range in {
		total, rest := 0, 0
		var kept [][4]byte
		for _, r := range b.rows {
			total += int(r[3])
			if drop(remItem(r)) {
				changed = true
				continue
			}
			rest += int(r[3])
			kept = append(kept, r)
		}
		if rest == 0 {
			continue
		}
		if len(kept) < len(b.rows) {
			shareChances(kept, total)
		}
		out[8+2*boxes], out[9+2*boxes] = b.pair[0], b.pair[1]
		for _, r := range kept {
			o += copy(out[o:], r[:])
		}
		out[o+3] = 255
		o += 4
		boxes++
	}
	if !changed {
		return d, len(in), false
	}
	return out, boxes, true
}

// the reward tables of campaign quest id (questLink 8-12) without the Hyper items that come after its star. A new table
// goes by its content's name (rem_h...), and is returned by arc path; link gets the names. table reads a table the link
// names; like: the quest whose table head a plain table of the maker's own takes (rewards.go)
func (m *Maker) holdHyper(id, star int, link *Link, table func(string) ([]byte, error),
	like *QuestRec) (made map[string][]byte, changed bool, err error) {
	drop := func(item int) bool { return hyperStar[item] > star } // (not one: 0)
	made = map[string][]byte{}
	for k := 8; k < 13; k++ {
		if link[k] == "" || link[k] == "rem_000000" {
			continue
		}
		d, err := table(linkPath(k, link[k]))
		if err != nil {
			return nil, false, fmt.Errorf("reward table %s: %w", link[k], err)
		}
		out, boxes, held := remWithout(d, drop)
		if !held {
			continue
		}
		changed = true
		switch {
		case boxes > 0:
			link[k] = fmt.Sprintf("rem_h%08x", crc32.ChecksumIEEE(out))
			made[linkPath(k, link[k])] = out
		case k == 8 || k == 12: // (the main reward or the subquest's: plain items instead)
			if p := m.cat.plainRewards(star); p != nil {
				link[k] = p.Link[8]
				break
			}
			if like == nil {
				link[k] = "rem_000000"
				break
			}
			link[k] = ownRemName(id)
			t, err := m.plainTable(like)
			if err != nil {
				return nil, false, err
			}
			made[linkPath(k, link[k])] = t
		default:
			link[k] = "rem_000000"
		}
	}
	return made, changed, nil
}

// campaign quests made before this rule (an earlier maker's, or an imported campaign's) get the same reward tables.
// Their serials stay, so their clear marks do too; each file is copied to campaigns/before-hyper before it changes
func (m *Maker) holdCampaignLoot() (held []int, err error) {
	var errs []string
	for _, id := range sortedKeys(m.ix.Camp) {
		changed := false
		for _, p := range []string{m.questPath(id), m.surprisePath(id)} { // (and its hidden version for online)
			c, e := m.holdArc(id, p)
			if e != nil {
				errs = append(errs, fmt.Sprintf("%d: %v", id, e))
			}
			changed = changed || c
		}
		if changed {
			held = append(held, id)
		}
	}
	if len(held) > 0 {
		m.ix.rescanMine(m.in)
	}
	if len(errs) > 0 {
		err = fmt.Errorf("some campaign rewards could not be changed: %s", strings.Join(errs, "; "))
	}
	return held, err
}

// one archive of campaign quest id: the reward tables replaced, and the loose questLink with the quest's own
func (m *Maker) holdArc(id int, path string) (bool, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	ents, err := readArc(b)
	if err != nil {
		return false, err
	}
	var q *QD
	at := -1
	have := map[string][]byte{}
	for i, e := range ents {
		have[e.Path] = e.Data
		switch e.Type {
		case typeQD:
			if q, err = parseQD(e.Data); err != nil {
				return false, err
			}
		case typeLink:
			at = i
		}
	}
	if q == nil || at < 0 {
		return false, nil
	}
	link, err := parseLink(ents[at].Data)
	if err != nil {
		return false, err
	}
	table := func(p string) ([]byte, error) {
		if d := have[p]; d != nil {
			return d, nil
		}
		return m.ix.resource(p)
	}
	made, changed, err := m.holdHyper(id, q.Star(), &link, table, m.cat.template("hunt", q.Star(), q.Boss(0).Em))
	if err != nil || !changed {
		return false, err
	}
	named := map[string]bool{}
	for k := 0; k < linkSlots; k++ {
		named[linkPath(k, link[k])] = true
	}
	var add []ArcEntry // (the tables now named that the archive has not: before the questLink)
	for k := 8; k < 13; k++ {
		p := linkPath(k, link[k])
		if have[p] != nil {
			continue
		}
		d := made[p]
		if d == nil {
			if d, err = m.ix.resource(p); err != nil {
				return false, fmt.Errorf("reward table %s: %w", link[k], err)
			}
		}
		add = append(add, ArcEntry{p, typeRem, d})
		have[p] = d
	}
	var out []ArcEntry
	for i, e := range ents {
		if i == at {
			out = append(out, add...)
			e.Data = link.Bytes()
		} else if e.Type == typeRem && !named[e.Path] {
			continue
		}
		out = append(out, e)
	}
	arc, err := buildArc(out)
	if err != nil {
		return false, err
	}
	keep := filepath.Join(m.in.StoreDir, "before-hyper", filepath.Base(path))
	if !isFile(keep) {
		if err := os.MkdirAll(filepath.Dir(keep), 0o755); err != nil {
			return false, err
		}
		if err := writeFileAtomic(keep, b); err != nil {
			return false, err
		}
	}
	if err := writeFileAtomic(path, arc); err != nil {
		return false, err
	}
	if path == m.questPath(id) {
		loose := filepath.Join(m.root(id), "loc", "quest", "questLink", fmt.Sprintf("questLink_%07d.qdl", id))
		if isFile(loose) {
			if err := writeFileAtomic(loose, link.Bytes()); err != nil {
				return false, err
			}
		}
	}
	return true, nil
}
