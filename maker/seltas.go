package main

import (
	"errors"
	"fmt"
	"slices"
)

// Seltas Queen never comes without a Seltas: the same kind, at the same moment and in the same area, as in the game's
// quests for it. In a Hunt or Capture of the Queen the Seltas comes back when it falls (the game's quests: 5 times),
// in a Hunt-A-Thon too; in a Hunt all it comes once, as one more monster to hunt. A Seltas without a Queen is an
// ordinary monster. The maker adds the Seltas (build) and leaves it out of the list it shows (load).
var queenMate = map[int]int{0x45: 0x4c, 0x145: 0x14c} // Seltas Queen, Desert Seltas Queen

const mateRestore = 5 // (the game's: 628, 925, 10605...)

func queenAt(bs []Boss) int {
	return slices.IndexFunc(bs, func(b Boss) bool { _, ok := queenMate[b.Em]; return ok })
}

// the Seltas the maker adds for the Queen b
func newMate(b Boss) Boss {
	b.Em = queenMate[b.Em]
	b.Aura, b.Hyper, b.Enraged, b.Frenzy, b.Area = 0, false, false, 0, 0
	b.Size, b.SizeTbl, b.Restore = 100, 0, 1
	return b
}

// whether a quest's Seltas is just as the maker would add it (then the editor need not list it)
func plainMate(queen, b Boss) bool {
	m := newMate(queen)
	return b.Em == m.Em && b.HP == m.HP && b.Atk == m.Atk && b.Oth == m.Oth && b.Sub == m.Sub && !b.Hyper && !b.Enraged && b.Frenzy == 0 && b.Size == 100
}

// the Queen's limits: one Queen a quest, a place for its Seltas, and no monster that needs the same moment or places
func (m *Maker) checkQueen(s *Spec) error {
	i := queenAt(s.Bosses)
	if i < 0 {
		return nil
	}
	em := s.Bosses[i].Em
	name := m.names.monster(em, "eng")
	places := len(s.Bosses)
	if !slices.ContainsFunc(s.Bosses, func(b Boss) bool { return b.Em == queenMate[em] }) {
		places++
	}
	if places > 5 {
		return fmt.Errorf("a quest with %s has at most 4 monsters: its %s takes the fifth place", name, m.names.monster(queenMate[em], "eng"))
	}
	for k, b := range s.Bosses {
		if _, ok := queenMate[b.Em]; ok && k != i {
			return errors.New("a quest can have one Seltas Queen")
		}
		mi := m.cat.Monsters[b.Em]
		if _, ok := companion[b.Em]; ok || mi != nil && (mi.AtStart || mi.Extra > 0) {
			return fmt.Errorf("%s can't be in a quest with %s", name, m.names.monster(b.Em, "eng"))
		}
	}
	return nil
}

// the quest's monsters with the Queen's Seltas right after it. In a Hunt all the two are also put in a group of the
// spawn order that comes in together (changing the spawn order if it has none; on a map with one area, to one where
// only they do)
func (m *Maker) withSeltas(s *Spec) ([]Boss, int) {
	i := queenAt(s.Bosses)
	if i < 0 {
		return s.Bosses, s.Spawn
	}
	queen := s.Bosses[i]
	mate := newMate(queen)
	var others []Boss
	at := i // (the Queen's place among the others)
	taken := false
	for k, b := range s.Bosses {
		switch {
		case k == i:
		case b.Em == mate.Em && !taken: // a Seltas of the user's: the Queen's, its stats as given
			mate, taken = b, true
			if k < i {
				at--
			}
		default:
			others = append(others, b)
		}
	}
	mate.mate, mate.Area, mate.Restore = true, queen.Area, 1
	switch {
	case s.Objective == "huntathon":
		mate.Restore = maxRestore
	case s.Objective != "all" && i == 0:
		mate.Restore = mateRestore
	}
	pair := []Boss{queen, mate}
	if s.Objective != "all" {
		return slices.Insert(others, at, pair...), s.Spawn
	}
	oneArea := len(m.cat.stageAreas(s.Stage)) < 2
	n := len(others) + 2
	for _, v := range []int{s.Spawn, 1, 2, 3, 4, 5, 6, 7, 8} {
		pos, big := -1, 0
		k := 0
		for _, w := range arrivals(v, n) {
			if len(w) >= 2 {
				big++
				if pos < 0 || abs(k-at) < abs(pos-at) {
					pos = k
				}
			}
			k += len(w)
		}
		if pos >= 0 && k == n && (!oneArea || big == 1) {
			return slices.Insert(others, pos, pair...), v
		}
	}
	return slices.Insert(others, at, pair...), s.Spawn
}
