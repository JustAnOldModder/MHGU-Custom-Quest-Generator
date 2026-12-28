package main

// The campaign being played, in the game. Campaigns are kept in the mod's "campaigns" folder (the store: the same
// layout as romfs/nativeNX, their quests under their own IDs); the one being played is copied into the romfs at the
// custom quest IDs kept for campaigns, with its campaigns.txt for the plugin:
//   HR1..HR7     quest n -> slot 60 + n            1090060..1090199
//   G1..G4, EX   quest n -> slot 600 + n - 140     1060000..1060099
//   Arena        the k-th, by place -> slot 750+k  1020150..1020199
// (n = rank x 20 + place). Custom quests get the other slots: 60 Low / High Rank, 400 G Rank, 50 Arena. The IDs depend
// only on the places, so players with the same campaign have the same ones.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	campLowSlot   = 60             // HR1..HR7's first slot
	campGSlot     = 600            // G1..G4 and EX's
	campArenaSlot = arenaSlot + 50 // Arena quests'
	campArenaMax  = arenaSlot + 100 - campArenaSlot
	campLowPer    = 7 * campPer
)

// whether a custom quest slot is kept for campaigns
func campSlotKept(s int) bool {
	return s >= campLowSlot && s < 200 || s >= campGSlot && s < arenaSlot || s >= campArenaSlot && s < arenaSlot+100
}

func campKept(id int) bool { s, _, ok := slotOf(id); return ok && campSlotKept(s) }

// the custom quests' slots of a range (0 Low / High Rank, 1 G Rank, 2 Arena)
func customSlots(r int) (lo, hi int) {
	switch r {
	case 1:
		return 200, campGSlot - 1
	case 2:
		return arenaSlot, campArenaSlot - 1
	}
	return 0, campLowSlot - 1
}

// the IDs a campaign's quests have in the game, by their own
func playIDs(c *Campaign) (map[int]int, error) {
	ids := map[int]int{}
	var arenas []int
	for _, e := range c.quests() {
		s, n, ok := campPlace(e.ID)
		switch {
		case !ok || s != c.Slot: // (a custom quest listed by hand: it stays where it is)
		case campArena(e.ID):
			arenas = append(arenas, e.ID)
		case n < campLowPer:
			ids[e.ID] = eventIDOf(campLowSlot + n)
		default:
			ids[e.ID] = eventIDOf(campGSlot + n - campLowPer)
		}
	}
	slices.SortFunc(arenas, func(a, b int) int { _, x, _ := campPlace(a); _, y, _ := campPlace(b); return x - y })
	var err error
	for k, id := range arenas {
		if k >= campArenaMax {
			err = fmt.Errorf("a campaign can have %d Arena quests in the game: the others are left out", campArenaMax)
			break
		}
		ids[id] = eventIDOf(campArenaSlot + k)
	}
	return ids, err
}

// -- the record of what is in the game -------------------------------------------------------------------------------

func inGamePath(in *Install) string { return filepath.Join(in.StoreDir, "in-game.txt") }

// the quest IDs the campaign being played has in the romfs
func readInGame(in *Install) map[int]bool {
	ids := map[int]bool{}
	b, err := os.ReadFile(inGamePath(in))
	if err != nil {
		return ids
	}
	for _, w := range strings.Fields(string(b)) {
		if id, err := strconv.Atoi(w); err == nil && campKept(id) {
			ids[id] = true
		}
	}
	return ids
}

func writeInGame(in *Install, ids map[int]bool) error {
	p := inGamePath(in)
	if len(ids) == 0 {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	var b strings.Builder
	for _, id := range sortedKeys(ids) {
		fmt.Fprintln(&b, id)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return writeFileAtomic(p, []byte(b.String()))
}

// -- into the game ---------------------------------------------------------------------------------------------------

// the first line of the campaigns.txt in the game (the store's, and earlier versions', differ)
const inGameHeader = "# Custom Quest Maker: the campaign being played"

func (m *Maker) inGameListPath() string {
	return filepath.Join(m.in.OutDir, "loc", "arc", "quest", "campaigns.txt")
}

func formatInGame(c *Campaign, ids map[int]int) []byte {
	var b bytes.Buffer
	b.WriteString(inGameHeader + ", at its quest IDs in the game (edit campaigns in the maker).\n")
	fmt.Fprintf(&b, "campaign %s\nslot %d\nactive\n", c.Name, c.Slot)
	if c.Surprise {
		b.WriteString("surprise\n")
	}
	for r, q := range c.Ranks {
		n0 := b.Len()
		b.WriteString(campRankNames[r])
		for _, e := range q {
			to, ok := ids[e.ID]
			s, n, own := campPlace(e.ID)
			if !ok && own && s == c.Slot { // (not put in: an Arena quest past the 50th, or its place is taken)
				continue
			}
			b.WriteByte(' ')
			switch e.Kind {
			case questKey:
				b.WriteByte('K')
			case questUrgent:
				b.WriteByte('U')
			}
			if ok {
				fmt.Fprintf(&b, "%d@%d", to, n)
			} else {
				b.WriteString(strconv.Itoa(e.ID))
			}
		}
		if b.Len() == n0+len(campRankNames[r]) { // (no quests)
			b.Truncate(n0)
			continue
		}
		b.WriteByte('\n')
	}
	return b.Bytes()
}

// a quest file of the store as it is in the game, at its ID there
func (m *Maker) inGameFile(p string, from, to int) string {
	rel, err := filepath.Rel(m.in.StoreDir, p)
	if err != nil {
		return ""
	}
	rel = strings.ReplaceAll(rel, fmt.Sprintf("%07d", from), fmt.Sprintf("%07d", to))
	return filepath.Join(m.in.OutDir, strings.ReplaceAll(rel, secretName(from), secretName(to)))
}

// put the campaign being played into the game, in place of the one there (none: take it out)
func (m *Maker) deploy() error {
	var errs []string
	fail := func(err error) {
		if err != nil {
			errs = append(errs, err.Error())
		}
	}
	list, err := m.campaigns()
	if err != nil {
		return err
	}
	_, err = m.freeKeptSlots()
	fail(err)
	var c *Campaign
	if i := slices.IndexFunc(list, func(c *Campaign) bool { return c.Active }); i >= 0 {
		c = list[i]
	}
	// its files as they go in
	files := map[string][]byte{}
	now := map[int]bool{}
	var ids map[int]int
	if c != nil {
		var err error
		ids, err = playIDs(c)
		fail(err)
		held := 0
		for _, from := range sortedKeys(ids) {
			to := ids[from]
			if m.ix.Mine[to] != nil { // (a custom quest still there: not overwritten, nor listed as the campaign's)
				delete(ids, from)
				held++
				continue
			}
			now[to] = true
			for _, p := range m.questFiles(from) {
				if p == m.supplyPath(from) || p == m.realPath(from) || p == m.surKeepPath(from) { // (the maker's own)
					continue
				}
				b, err := os.ReadFile(p)
				if os.IsNotExist(err) {
					continue
				}
				if err == nil {
					b, err = moveQuestFile(p, b, from, to)
				}
				if err != nil {
					errs = append(errs, fmt.Sprintf("%s: %v", filepath.Base(p), err))
					continue
				}
				files[m.inGameFile(p, from, to)] = b
			}
		}
		if held > 0 {
			errs = append(errs, fmt.Sprintf("%d of its quests are left out, because your own quests are in their places. Your own quests have 60 Low / High Rank, 400 G Rank and 50 Arena places: delete some of them, then press Play this campaign", held))
		}
	}
	// the record first, so that nothing of ours is ever taken for a custom quest
	all := readInGame(m.in)
	for id := range now {
		all[id] = true
	}
	if err := writeInGame(m.in, all); err != nil {
		return err
	}
	for _, p := range sortedKeys(files) {
		fail(writeIfChanged(p, files[p]))
	}
	for _, id := range sortedKeys(all) { // whatever else is at its IDs, or at the last campaign's
		for _, p := range m.questFiles(id) {
			if _, ok := files[p]; ok {
				continue
			}
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				now[id] = true // (tried again next time)
				fail(err)
			}
		}
	}
	for id := range now {
		if isFile(m.questPath(id)) {
			_, err := m.restoreQuest(id) // (the game waits for ever on a missing loose file)
			fail(err)
		}
	}
	if c != nil {
		fail(writeIfChanged(m.inGameListPath(), formatInGame(c, ids)))
	} else if err := os.Remove(m.inGameListPath()); err != nil && !os.IsNotExist(err) {
		fail(err)
	}
	fail(writeInGame(m.in, now))
	m.ix.rescanMine(m.in)
	if len(errs) > 0 {
		return errors.New("Not all of the campaign is in the game: " + strings.Join(errs, "; "))
	}
	return nil
}

// -- custom quests in the campaigns' slots ----------------------------------------------------------------------------

// a free custom slot of a range, as its ID (0: none)
func (m *Maker) freeCustom(r int) int {
	lo, hi := customSlots(r)
	used := map[int]bool{}
	for id := range m.ix.Mine {
		if s, _, ok := slotOf(id); ok {
			used[s] = true
		}
	}
	for s := lo; s <= hi; s++ {
		if !used[s] && !isFile(m.questPath(eventIDOf(s))) {
			return eventIDOf(s)
		}
	}
	return 0
}

// every file of a quest moved to another ID
func (m *Maker) relocate(from, to int) error {
	old, dst := m.questFiles(from), m.questFiles(to) // (in the same order)
	out := map[string][]byte{}
	for i, p := range old {
		b, err := os.ReadFile(p)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if b, err = moveQuestFile(p, b, from, to); err != nil {
			return err
		}
		out[dst[i]] = b
	}
	for _, p := range sortedKeys(out) {
		if err := writeIfChanged(p, out[p]); err != nil {
			return err
		}
	}
	m.removeFiles(from)
	return nil
}

// custom quests in the slots now kept for campaigns (saved by earlier versions) move to free custom slots; a copy of
// a campaign's own quest left there (its record lost) goes
func (m *Maker) freeKeptSlots() (moved []string, err error) {
	var kept []int
	for _, id := range sortedKeys(m.ix.Mine) {
		if campKept(id) {
			kept = append(kept, id)
		}
	}
	if list, e := m.campaigns(); e != nil || len(list) == 0 || len(kept) == 0 {
		return nil, e // (no campaigns: nothing needs their places)
	}
	ours := map[uint32]bool{}
	for id := range m.ix.Camp {
		if v := m.serial(id); v != 0 {
			ours[v] = true
		}
	}
	var errs []string
	to := map[int]int{}
	for _, id := range kept {
		if ours[m.serial(id)] {
			m.removeFiles(id)
			m.ix.rescanMine(m.in)
			continue
		}
		s, _, _ := slotOf(id)
		new := m.freeCustom(rangeOfSlot(s))
		if new == 0 { // (it stays: deploy says what the campaign then lacks)
			continue
		}
		if e := m.relocate(id, new); e != nil {
			errs = append(errs, fmt.Sprintf("%d: %v", id, e))
			continue
		}
		to[id] = new
		moved = append(moved, fmt.Sprintf("%d -> %d", id, new))
		m.ix.rescanMine(m.in)
	}
	if len(to) > 0 { // (a campaign can list a custom quest)
		list, e := m.campaigns()
		if e == nil {
			for _, c := range list {
				for r := range c.Ranks {
					for i := range c.Ranks[r] {
						if v, ok := to[c.Ranks[r][i].ID]; ok {
							c.Ranks[r][i].ID = v
						}
					}
				}
			}
			if len(list) > 0 {
				e = m.writeCampaigns(list)
			}
		}
		if e != nil {
			errs = append(errs, e.Error())
		}
	}
	if len(errs) > 0 {
		err = errors.New("your quests in the places kept for campaigns: " + strings.Join(errs, "; "))
	}
	return moved, err
}

// -- campaigns of earlier versions ------------------------------------------------------------------------------------

// Their campaigns.txt and quests (under their own IDs) were in the romfs: move them to the store. Theirs showed the
// first campaign when none was marked.
func (m *Maker) migrateCampaigns() (moved []string, err error) {
	var errs []string
	old := m.inGameListPath()
	b, e := os.ReadFile(old)
	var list []*Campaign
	if e == nil && !strings.HasPrefix(strings.TrimPrefix(string(b), "\ufeff"), inGameHeader) {
		list = parseCampaigns(string(b))
		if len(list) > 0 && !slices.ContainsFunc(list, func(c *Campaign) bool { return c.Active }) {
			list[0].Active = true
		}
	} else if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	// every campaign quest file in the romfs, to the same place in the store
	found := map[int]bool{}
	ents, _ := os.ReadDir(filepath.Join(m.in.OutDir, "loc", "arc", "quest"))
	for _, ent := range ents {
		if g := questFile.FindStringSubmatch(strings.ToLower(ent.Name())); g != nil {
			if id, err := strconv.Atoi(g[1]); err == nil && campIDOK(id) {
				found[id] = true
			}
		}
	}
	n := 0
	for _, id := range sortedKeys(found) {
		if isFile(m.questPath(id)) { // (the store's own: what is in the romfs is left)
			errs = append(errs, fmt.Sprintf("%d is in the campaigns folder already: the copy in romfs is left", id))
			continue
		}
		var failed bool
		for _, p := range m.questFiles(id) {
			rel, err := filepath.Rel(m.in.StoreDir, p)
			if err != nil {
				continue
			}
			from := filepath.Join(m.in.OutDir, rel)
			if !isFile(from) {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err == nil {
				err = os.Rename(from, p)
			}
			if err != nil {
				errs = append(errs, err.Error())
				failed = true
			}
		}
		if !failed {
			n++
		}
	}
	if n > 0 {
		moved = append(moved, fmt.Sprintf("%d campaign quests moved to the campaigns folder", n))
	}
	if list != nil {
		// a copy of the old list, then into the store's
		if err := os.MkdirAll(m.in.StoreDir, 0o755); err != nil {
			return moved, err
		}
		if err := os.WriteFile(filepath.Join(m.in.StoreDir, "campaigns.before-update.txt"), b, 0o644); err != nil {
			return moved, err
		}
		now, err := m.campaigns()
		if err != nil {
			return moved, err
		}
		for _, c := range list {
			if slices.ContainsFunc(now, func(o *Campaign) bool { return o.Slot == c.Slot || strings.EqualFold(o.Name, c.Name) }) {
				errs = append(errs, fmt.Sprintf("the old campaign %q was not taken over: one of its name or number is there already", c.Name))
				continue
			}
			if c.Active && slices.ContainsFunc(now, func(o *Campaign) bool { return o.Active }) {
				c.Active = false
			}
			now = append(now, c)
		}
		if err := m.writeCampaigns(now); err != nil {
			return moved, err
		}
		if err := os.Remove(old); err != nil && !os.IsNotExist(err) {
			errs = append(errs, err.Error())
		}
	}
	m.ix.rescanMine(m.in)
	if len(errs) > 0 {
		err = errors.New("campaigns of the earlier version: " + strings.Join(errs, "; "))
	}
	return moved, err
}
