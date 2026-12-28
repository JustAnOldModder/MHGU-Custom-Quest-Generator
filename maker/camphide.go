package main

// A Surprise campaign's quests stay as made, with a hidden copy beside them that the plugin shows until the hunter
// has played the quest (won, lost or given up): its type and its number in the rank ("Hunt 3"), a ? icon and its type
// as the objective, with no monster named in its texts. The hidden copy is q%07d.secret (an archive like q%07d.arc)
// and its texts, loose too, as questData_s<the ID's last 6 digits>_<language>.gmd.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const surpriseDesc = "The details are a secret.\r\nGood luck, hunter!"

func (m *Maker) secretPath(id int) string {
	return filepath.Join(m.root(id), "loc", "arc", "quest", fmt.Sprintf("q%07d.secret", id))
}

// the hidden texts' name in place of the quest ID: 7 characters too, as the game takes the language folder from the
// 9th character of <name>_<language>
func secretName(id int) string { return fmt.Sprintf("s%06d", id%1000000) }

func (m *Maker) secretGMDPath(l string, id int) string {
	return filepath.Join(m.root(id), l, "quest", "questData", "questData_"+secretName(id)+"_"+l+".gmd")
}

func (m *Maker) secretFiles(id int) []string {
	out := []string{m.secretPath(id)}
	for _, l := range langs {
		out = append(out, m.secretGMDPath(l, id))
	}
	return out
}

func surpriseType(q *QD) string {
	switch objectiveOf(q) {
	case "hunt":
		return "Hunt"
	case "capture":
		return "Capture"
	case "huntathon":
		return "Hunt-A-Thon"
	case "all":
		return "Hunt All"
	}
	return "Quest"
}

func surpriseTitle(q *QD, n int) string { return fmt.Sprintf("%s %d", surpriseType(q), n) }

// the loose file the game also wants for a quest archive's entry ("": none)
func looseFile(sid string, e ArcEntry) string {
	switch e.Type {
	case typeQD:
		return filepath.Join("loc", "quest", "questData", "questData_"+sid+".ext")
	case typeLink:
		return filepath.Join("loc", "quest", "questLink", "questLink_"+sid+".qdl")
	case typeGMD:
		lang := e.Path[strings.LastIndex(e.Path, "_")+1:]
		return filepath.Join(lang, "quest", "questData", "questData_"+sid+"_"+lang+".gmd")
	}
	return ""
}

// a quest's entries as the hidden copy of a Surprise campaign's quest number n
func (m *Maker) secretEntries(id int, ents []ArcEntry, n int) ([]ArcEntry, error) {
	var q *QD
	for _, e := range ents {
		if e.Type == typeQD {
			var err error
			if q, err = parseQD(e.Data); err != nil {
				return nil, err
			}
		}
	}
	if q == nil {
		return nil, errors.New("no quest data")
	}
	hq := q.Clone()
	for k, one := 0, true; k < 5; k++ { // one ? icon, however many monsters
		if q.u8(0xd6+k) != 0 && one {
			hq.set8(0xd6+k, 0)
			hq.set8(0xd6, surpriseIcon)
			one = false
		} else {
			hq.set8(0xd6+k, 0)
		}
	}
	hq.setMessageNames(secretName(id))
	out := slices.Clone(ents)
	for i, e := range out {
		switch e.Type {
		case typeQD:
			out[i].Data = hq.Bytes()
		case typeGMD:
			lang := e.Path[strings.LastIndex(e.Path, "_")+1:]
			strs, err := gmdStrings(e.Data)
			if err != nil || len(strs) < 7 {
				return nil, fmt.Errorf("the %s text could not be read", lang)
			}
			strs = slices.Clone(strs)
			// 0 title, 1 client, 2 description, 3 small monsters, 4 objective, 5 failure, 6 subquest
			strs[0], strs[2], strs[4] = surpriseTitle(q, n), surpriseDesc, surpriseType(q)
			for _, b := range q.Bosses() {
				strs[5] = stripName(strs[5], m.names.monster(b.Em, lang), lang)
				strs[5] = stripName(strs[5], m.names.monster(b.Em, "eng"), lang)
			}
			if t := q.u8(0x29); t == subHunt || t == subWound {
				strs[6] = verbOnly(strs[6], lang)
			}
			out[i].Path = lang + `\quest\questData\questData_` + secretName(id) + "_" + lang
			out[i].Data = gmdBuild("questData_"+secretName(id), strs, gmdUnk(e.Data))
		}
	}
	return out, nil
}

// write a file only when it is not already that
func writeIfChanged(p string, data []byte) error {
	if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, data) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return writeFileAtomic(p, data)
}

// a campaign quest's hidden copy: as a Surprise campaign's quest number n, or none (n 0)
func (m *Maker) setSecret(id, n int) error {
	if n == 0 {
		var errs []error
		for _, f := range m.secretFiles(id) {
			if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}
	b, err := os.ReadFile(m.questPath(id))
	if err != nil {
		return err
	}
	ents, err := readArc(b)
	if err != nil {
		return err
	}
	hidden, err := m.secretEntries(id, ents, n)
	if err != nil {
		return err
	}
	for _, e := range hidden {
		if e.Type == typeGMD {
			lang := e.Path[strings.LastIndex(e.Path, "_")+1:]
			if err := writeIfChanged(m.secretGMDPath(lang, id), e.Data); err != nil {
				return err
			}
		}
	}
	arc, err := buildArc(hidden)
	if err != nil {
		return err
	}
	return writeIfChanged(m.secretPath(id), arc) // (last: the plugin goes by it)
}

// bring these ranks' hidden copies to what the campaign shows: a Surprise campaign's quests numbered as they are
// listed
func (m *Maker) showRank(c *Campaign, ranks ...int) error {
	var errs []string
	for _, r := range ranks {
		for i, e := range c.Ranks[r] {
			n := 0
			if c.Surprise {
				n = i + 1
			}
			if m.ix.rec(e.ID) == nil { // (missing: the campaign view says so)
				continue
			}
			if err := m.setSecret(e.ID, n); err != nil {
				errs = append(errs, fmt.Sprintf("%s quest %d: %v", campRankNames[r], i+1, err))
			}
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

// -- test 11 hid a Surprise campaign's quests for good ------------------------------------------------------------

// It wrote the hidden copy over the quest's own files and kept the quest as made in q%07d.real (its own online
// version in q%07d.realsur): put those back.
func (m *Maker) realPath(id int) string {
	return filepath.Join(m.root(id), "loc", "arc", "quest", fmt.Sprintf("q%07d.real", id))
}

func (m *Maker) surKeepPath(id int) string {
	return filepath.Join(m.root(id), "loc", "arc", "quest", fmt.Sprintf("q%07d.realsur", id))
}

// a quest's archive and the loose files that go with it
func (m *Maker) putArc(id int, arc []byte) error {
	ents, err := readArc(arc)
	if err != nil {
		return err
	}
	sid := fmt.Sprintf("%07d", id)
	for _, e := range ents {
		if rel := looseFile(sid, e); rel != "" {
			if err := writeIfChanged(filepath.Join(m.root(id), rel), e.Data); err != nil {
				return err
			}
		}
	}
	return writeFileAtomic(m.questPath(id), arc)
}

func (m *Maker) unhide(id int) error {
	b, err := os.ReadFile(m.realPath(id))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := m.putArc(id, b); err != nil {
		return err
	}
	if isFile(m.surKeepPath(id)) {
		if err := os.Rename(m.surKeepPath(id), m.surprisePath(id)); err != nil {
			return err
		}
	}
	return os.Remove(m.realPath(id))
}

// at startup: the quests test 11 hid come back, and every campaign's hidden copies are as they should be
func (m *Maker) syncCampaigns() error {
	list, err := m.campaigns()
	if err != nil {
		return err
	}
	var errs []string
	changed := false
	for _, id := range sortedKeys(m.ix.Camp) {
		if isFile(m.realPath(id)) {
			changed = true
			if err := m.unhide(id); err != nil {
				errs = append(errs, fmt.Sprintf("%d: %v", id, err))
			}
		}
	}
	if changed {
		m.ix.rescanMine(m.in)
	}
	ranks := make([]int, campRanks)
	for r := range ranks {
		ranks[r] = r
	}
	for _, c := range list {
		if err := m.showRank(c, ranks...); err != nil {
			errs = append(errs, c.Name+": "+err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}
