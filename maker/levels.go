package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The levels a quest's monsters are carved and its ores and fish gathered at: questData +0x2E mHagiLv (the carve
// tables, enemy\hagi\hagi_sN: 1 Low, 2 High, 4 G), +0x2F mPickLv and +0x30 mFishingLv, as the game names them.
// Almost all of the game's quests have these values for their rank. A quest started from a template of another rank
// (a monster the game has no quest of at this rank: Nakarkos, a G Rank monster in a Low Rank quest, ...) used to keep
// the template's, and gave that rank's materials.
var rankLevels = map[int][3]int{1: {1, 1, 1}, 3: {2, 2, 2}, 5: {4, 9, 4}}

// the rank tier a quest's levels are of (0: no one tier)
func levelTier(q *QD) int {
	for tier, lv := range rankLevels {
		if q.u8(0x2e) == lv[0] && q.u8(0x30) == lv[2] {
			return tier
		}
	}
	return 0
}

// give q the levels of rank tier rank: the template's own when they are of that rank (a map's own gathering level),
// else the usual ones
func setLevels(q, tpl *QD, rank int) {
	lv := rankLevels[rank]
	if tpl != nil && levelTier(tpl) == rank {
		lv = [3]int{tpl.u8(0x2e), tpl.u8(0x2f), tpl.u8(0x30)}
	}
	for i, v := range lv {
		q.set8(0x2e+i, v)
	}
}

// quests saved with another rank's levels get their own rank's: custom and campaign quests, their hidden online
// copies too. Each file is copied to campaigns/before-levels before it changes. Serials stay, so clear marks do
func (m *Maker) fixLevels() (fixed []int, err error) {
	var errs []string
	var ids []int
	for _, id := range sortedKeys(m.ix.Mine) {
		if _, current, ok := slotOf(id); ok && current {
			ids = append(ids, id)
		}
	}
	ids = append(ids, sortedKeys(m.ix.Camp)...)
	for _, id := range ids {
		changed := false
		for _, p := range []string{m.questPath(id), m.surprisePath(id)} {
			c, e := m.levelArc(id, p)
			if e != nil {
				errs = append(errs, fmt.Sprintf("%d: %v", id, e))
			}
			changed = changed || c
		}
		if changed {
			fixed = append(fixed, id)
		}
	}
	if len(fixed) > 0 {
		m.ix.rescanMine(m.in)
	}
	if len(errs) > 0 {
		err = errors.New("some quests' carve ranks could not be fixed: " + strings.Join(errs, "; "))
	}
	return fixed, err
}

// one archive of quest id; true if its levels changed. Arena quests keep theirs
func (m *Maker) levelArc(id int, path string) (bool, error) {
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
	for i, e := range ents {
		if e.Type != typeQD {
			continue
		}
		q, err := parseQD(e.Data)
		if err != nil {
			return false, err
		}
		rank := rankTier(q)
		if arenaID(id) || q.u8(0x18) != 0 || levelTier(q) == rank {
			return false, nil
		}
		setLevels(q, nil, rank)
		ents[i].Data = q.Bytes()
		arc, err := buildArc(ents)
		if err != nil {
			return false, err
		}
		keep := filepath.Join(m.in.StoreDir, "before-levels", filepath.Base(path))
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
			loose := filepath.Join(m.root(id), "loc", "quest", "questData", fmt.Sprintf("questData_%07d.ext", id))
			if isFile(loose) {
				if err := writeFileAtomic(loose, ents[i].Data); err != nil {
					return false, err
				}
			}
		}
		return true, nil
	}
	return false, nil
}
