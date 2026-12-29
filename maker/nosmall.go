package main

// Maps without small monsters (rules.go noSmallStage: the arenas and F. Slayground). A quest made before its map was
// on that list still has them: they are taken out when the maker starts, from custom and campaign quests and their
// hidden copies for online. The quest info's "other monsters" line then reads None. Serials stay, so clear marks do;
// each archive is copied to campaigns/before-small before it changes.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const noESL = "z_m00d_000"

func (m *Maker) fixSmall() (fixed []int, err error) {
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
			c, e := m.smallArc(id, p)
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
		err = errors.New("small monsters could not be taken out of some quests: " + strings.Join(errs, "; "))
	}
	return fixed, err
}

// one archive of quest id; true if it had small monsters on a map without them. A Surprise quest's loose hidden texts
// go with its hidden archive
func (m *Maker) smallArc(id int, path string) (bool, error) {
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
	var link Link
	at := -1
	for i, e := range ents {
		switch e.Type {
		case typeQD:
			if q, err = parseQD(e.Data); err != nil {
				return false, err
			}
		case typeLink:
			if link, err = parseLink(e.Data); err != nil {
				return false, err
			}
			at = i
		}
	}
	small := func(n string) bool { return n != "" && n != noESL }
	if q == nil || at < 0 || !noSmallStage[q.Stage()] || !(small(link[5]) || small(link[6]) || small(link[7])) {
		return false, nil
	}
	link[5], link[6], link[7] = noESL, noESL, noESL
	none, err := m.ix.resource(linkPath(5, noESL))
	if err != nil {
		return false, fmt.Errorf("resource %s not found in the game's quests", noESL)
	}
	texts := m.noneText()
	line := func(lang string) string {
		if v := texts[lang]; len(v) > 3 && validText(v[3]) {
			return v[3]
		}
		return "None"
	}
	// (name and header word as the text has them: only the "other monsters" line changes)
	retext := func(d []byte, lang string) ([]byte, error) {
		s, err := gmdStrings(d)
		if err != nil || len(s) < 7 {
			return nil, fmt.Errorf("the %s text could not be read", lang)
		}
		s[3] = line(lang)
		return gmdBuild(fmt.Sprintf("questData_%07d", id), s, gmdUnk(d)), nil
	}
	sid := fmt.Sprintf("%07d", id)
	var out []ArcEntry
	loose := map[string][]byte{}
	placed := false
	for i, e := range ents {
		switch {
		case e.Type == typeESL: // the empty list once, where the first list was
			if !placed {
				out = append(out, ArcEntry{linkPath(5, noESL), typeESL, none})
				placed = true
			}
			continue
		case i == at:
			e.Data = link.Bytes()
		case e.Type == typeGMD:
			if e.Data, err = retext(e.Data, e.Path[strings.LastIndex(e.Path, "_")+1:]); err != nil {
				return false, err
			}
		}
		if path == m.questPath(id) && (i == at || e.Type == typeGMD) {
			loose[filepath.Join(m.root(id), looseFile(sid, e))] = e.Data
		}
		out = append(out, e)
	}
	if !placed {
		out = append([]ArcEntry{{linkPath(5, noESL), typeESL, none}}, out...)
	}
	if path == m.surprisePath(id) {
		for _, l := range langs {
			p := filepath.Join(m.root(id), hiddenGMD(l, sid))
			d, err := os.ReadFile(p)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return false, err
			}
			if loose[p], err = retext(d, l); err != nil {
				return false, err
			}
		}
	}
	arc, err := buildArc(out)
	if err != nil {
		return false, err
	}
	keep := filepath.Join(m.in.StoreDir, "before-small", filepath.Base(path))
	if !isFile(keep) {
		if err := os.MkdirAll(filepath.Dir(keep), 0o755); err != nil {
			return false, err
		}
		if err := writeFileAtomic(keep, b); err != nil {
			return false, err
		}
	}
	for _, p := range sortedKeys(loose) { // (the loose files the game reads beside the archive)
		if !isFile(p) {
			continue
		}
		if err := writeFileAtomic(p, loose[p]); err != nil {
			return false, err
		}
	}
	return true, writeFileAtomic(path, arc) // (last: a start that stops half way does it again)
}
