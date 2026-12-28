package main

// Quests of earlier versions (Hub IDs, which the game never shares online, and test 21's Prowler-only IDs) move to
// their slot's event ID when the maker starts: the same quest, data and texts, under the new ID. The plugin keeps
// clears by slot and the serial file moves too, so clears stay.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// a quest's files: archive, serial, loose questData / questLink / texts
func (m *Maker) filesOf(id int) []string { return m.questFiles(id) }

// quest `from` rewritten as `to`: the ID changes in the paths of its questData, questLink and texts, in the questData
// (ID, text references) and in the text tables' names (same length: byte for byte otherwise)
func (m *Maker) moveQuest(from, to int) error {
	b, err := os.ReadFile(m.questPath(from))
	if err != nil {
		return err
	}
	ents, err := readArc(b)
	if err != nil {
		return err
	}
	oldS, newS := fmt.Sprintf("%07d", from), fmt.Sprintf("%07d", to)
	out := map[string][]byte{}
	for i := range ents {
		e := &ents[i]
		if e.Type == typeQD || e.Type == typeLink || e.Type == typeGMD { // (resources keep their names: a supply
			e.Path = strings.ReplaceAll(e.Path, oldS, newS) // box may carry the old ID, as the questLink says)
		}
		switch e.Type {
		case typeQD:
			q, err := parseQD(e.Data)
			if err != nil {
				return err
			}
			q.set32(0xc, to)
			q.SetMessages(to)
			e.Data = q.Bytes()
			out[filepath.Join("loc", "quest", "questData", "questData_"+newS+".ext")] = e.Data
		case typeLink:
			out[filepath.Join("loc", "quest", "questLink", "questLink_"+newS+".qdl")] = e.Data
		case typeGMD:
			e.Data = bytes.ReplaceAll(e.Data, []byte("questData_"+oldS), []byte("questData_"+newS))
			lang := e.Path[strings.LastIndex(e.Path, "_")+1:]
			out[filepath.Join(lang, "quest", "questData", "questData_"+newS+"_"+lang+".gmd")] = e.Data
		}
	}
	arc, err := buildArc(ents)
	if err != nil {
		return err
	}
	out[filepath.Join("loc", "arc", "quest", "q"+newS+".arc")] = arc
	if c, err := os.ReadFile(m.serialPath(from)); err == nil {
		out[filepath.Join("loc", "arc", "quest", "q"+newS+".cqid")] = c
	}
	for rel, data := range out {
		p := filepath.Join(m.in.OutDir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return err
		}
	}
	m.removeFiles(from)
	return nil
}

func (m *Maker) removeFiles(id int) {
	for _, f := range m.questFiles(id) {
		os.Remove(f)
	}
}

// every quest of ours under an earlier ID: moved to its slot's event ID (or dropped when that ID already has the
// quest, as a new package brings it)
func (m *Maker) migrate() (moved []string, err error) {
	var errs []string
	for _, id := range sortedKeys(m.ix.Mine) {
		slot, current, ok := slotOf(id)
		if !ok || current {
			continue
		}
		to := eventIDOf(slot)
		if campSlotKept(slot) { // (a slot kept for campaigns now: a free custom one)
			if to = m.freeCustom(rangeOfSlot(slot)); to == 0 {
				errs = append(errs, fmt.Sprintf("%d: no free custom slot of its kind", id))
				continue
			}
		}
		if isFile(m.questPath(to)) {
			m.removeFiles(id)
			moved = append(moved, fmt.Sprintf("%d: already there as %d (old files removed)", id, to))
			continue
		}
		if e := m.moveQuest(id, to); e != nil {
			errs = append(errs, fmt.Sprintf("%d: %v", id, e))
			continue
		}
		moved = append(moved, fmt.Sprintf("%d -> %d", id, to))
		m.ix.rescanMine(m.in)
	}
	m.ix.rescanMine(m.in)
	if len(errs) > 0 {
		err = fmt.Errorf("some quests could not be moved: %s", strings.Join(errs, "; "))
	}
	return moved, err
}

// Quests of earlier versions whose reward the game splits into one more faint than they have (main 0x3abc00: the
// limit is the number of penalties of reward / faints the reward holds): the reward is rounded to a multiple of
// 100 z per faint, in the archive and the loose questData. Nothing else changes, the serial included, so clears stay.
func (m *Maker) fixRewards() (fixed []string, err error) {
	var errs []string
	for _, id := range sortedKeys(m.ix.Mine) {
		if _, current, ok := slotOf(id); !ok || !current {
			continue
		}
		b, e := os.ReadFile(m.questPath(id))
		if e != nil {
			continue
		}
		ents, e := readArc(b)
		if e != nil {
			continue
		}
		var q *QD
		k := -1
		for i := range ents {
			if ents[i].Type == typeQD {
				if q, e = parseQD(ents[i].Data); e != nil {
					q = nil
				}
				k = i
			}
		}
		if q == nil {
			continue
		}
		carts, reward := q.u8(0x17), q.Reward()
		if carts < 1 || faintsOf(reward, carts) == carts {
			continue
		}
		r := faintReward(reward, carts)
		q.set32(0x39, r)
		ents[k].Data = q.Bytes()
		arc, e := buildArc(ents)
		if e != nil {
			errs = append(errs, fmt.Sprintf("%d: %v", id, e))
			continue
		}
		sid := fmt.Sprintf("%07d", id)
		if e := os.WriteFile(m.questPath(id), arc, 0o644); e != nil {
			errs = append(errs, fmt.Sprintf("%d: %v", id, e))
			continue
		}
		loose := filepath.Join(m.in.OutDir, "loc", "quest", "questData", "questData_"+sid+".ext")
		if e := os.WriteFile(loose, ents[k].Data, 0o644); e != nil {
			errs = append(errs, fmt.Sprintf("%d: %v", id, e))
			continue
		}
		fixed = append(fixed, fmt.Sprintf("%d (%d faints): %d z -> %d z", id, carts, reward, r))
	}
	if len(fixed) > 0 {
		m.ix.rescanMine(m.in)
	}
	if len(errs) > 0 {
		err = fmt.Errorf("some rewards could not be fixed: %s", strings.Join(errs, "; "))
	}
	return fixed, err
}
