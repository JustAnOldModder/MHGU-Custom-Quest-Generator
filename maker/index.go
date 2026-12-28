package main

// The game's and DE's quests, read once at start: every quest archive's questData and questLink, and where each
// resource the quests use can be found (an archive path per resource).

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

type QuestRec struct {
	Src   string // "game", "de", "mine", "mod"
	Mod   string // the mod's folder (Src "mod")
	File  string
	QD    *QD
	Link  Link
	Title string // English title
}

// placeholder quests the game keeps (titles "dummy", "@"; the 9xxxx block)
func dummyQuest(r *QuestRec) bool {
	t := strings.ToLower(strings.TrimSpace(r.Title))
	id := r.QD.ID()
	return id >= 90000 && id <= 99999 || t == "" || t == "@" || strings.HasPrefix(t, "dummy")
}

func validText(s string) bool {
	t := strings.ToLower(strings.TrimSpace(s))
	return t != "" && t != "@" && !strings.HasPrefix(t, "dummy")
}

type Index struct {
	Quests []*QuestRec       // game + DE
	ByID   map[int]*QuestRec // game + DE
	Res    map[string]string // resource arc path -> an archive that holds it
	Mine   map[int]*QuestRec // our own quests (the mod folder)
	Camp   map[int]*QuestRec // our campaigns' quests (campaign.go), in the mod folder too
	mu     sync.Mutex
	Mod    []*QuestRec // the other mods' quests (mods.go)
	ModBad []string    // ones that could not be read
}

var questFile = regexp.MustCompile(`^q(\d{7})\.arc$`)

func scanQuestDir(dir, src string, ix *Index, mine bool) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, e := range ents {
		m := questFile.FindStringSubmatch(strings.ToLower(e.Name()))
		if m == nil || e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name())
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			rec, res := readQuestRec(path, src)
			if rec == nil || !mine && dummyQuest(rec) {
				return
			}
			ix.mu.Lock()
			defer ix.mu.Unlock()
			if mine {
				ix.Mine[rec.QD.ID()] = rec
				return
			}
			ix.Quests = append(ix.Quests, rec)
			if old, ok := ix.ByID[rec.QD.ID()]; !ok || old.Src == "game" {
				ix.ByID[rec.QD.ID()] = rec
			}
			for _, r := range res {
				if _, ok := ix.Res[r]; !ok || src == "game" {
					ix.Res[r] = path
				}
			}
		}()
	}
	wg.Wait()
}

// a quest archive's questData + questLink (and the resource paths it holds)
func readQuestRec(path, src string) (*QuestRec, []string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	toc, err := arcTable(b)
	if err != nil || len(toc) < 9 {
		return nil, nil
	}
	rec := &QuestRec{Src: src, File: path}
	var res []string
	for _, t := range toc {
		switch {
		case t.Type == typeQD && strings.HasPrefix(t.Path, `loc\quest\questData\`):
			d, err := t.read(b)
			if err != nil {
				return nil, nil
			}
			if rec.QD, err = parseQD(d); err != nil {
				return nil, nil
			}
		case t.Type == typeLink:
			d, err := t.read(b)
			if err != nil {
				return nil, nil
			}
			if rec.Link, err = parseLink(d); err != nil {
				return nil, nil
			}
		case t.Type == typeGMD && strings.HasPrefix(t.Path, `eng\`):
			if d, err := t.read(b); err == nil {
				if strs, err := gmdStrings(d); err == nil && len(strs) > 0 {
					rec.Title = strings.ReplaceAll(strs[0], "\r\n", " ")
				}
			}
		case strings.HasPrefix(t.Path, `quest\`):
			res = append(res, t.Path)
		}
	}
	if rec.QD == nil {
		return nil, nil
	}
	return rec, res
}

func buildIndex(in *Install) *Index {
	ix := &Index{ByID: map[int]*QuestRec{}, Res: map[string]string{}, Mine: map[int]*QuestRec{}, Camp: map[int]*QuestRec{}}
	scanQuestDir(filepath.Join(in.GameDir, "loc", "arc", "quest"), "game", ix, false)
	if in.DEDir != "" {
		scanQuestDir(filepath.Join(in.DEDir, "loc", "arc", "quest"), "de", ix, false)
	}
	sort.Slice(ix.Quests, func(i, j int) bool {
		a, b := ix.Quests[i], ix.Quests[j]
		if a.Src != b.Src {
			return a.Src == "game"
		}
		return a.QD.ID() < b.QD.ID()
	})
	scanModQuests(in, ix)
	ix.rescanMine(in)
	return ix
}

// our quests: the custom ones in the romfs (the campaign being played has copies there: not those), the campaigns' in
// their store
func (ix *Index) rescanMine(in *Install) {
	ix.mu.Lock()
	ix.Mine = map[int]*QuestRec{}
	ix.mu.Unlock()
	scanQuestDir(filepath.Join(in.StoreDir, "loc", "arc", "quest"), "mine", ix, true)
	ix.mu.Lock()
	ix.Camp = map[int]*QuestRec{}
	for id, r := range ix.Mine {
		if campIDOK(id) {
			ix.Camp[id] = r
		}
	}
	ix.Mine = map[int]*QuestRec{}
	ix.mu.Unlock()
	scanQuestDir(filepath.Join(in.OutDir, "loc", "arc", "quest"), "mine", ix, true)
	inGame := readInGame(in)
	ix.mu.Lock()
	for id := range ix.Mine {
		if !ourID(id) || inGame[id] {
			delete(ix.Mine, id)
		}
	}
	ix.mu.Unlock()
}

// one of the maker's quests, custom or campaign
func (ix *Index) rec(id int) *QuestRec {
	if r := ix.Mine[id]; r != nil {
		return r
	}
	return ix.Camp[id]
}

// our IDs (the plugin's ranges): 1090000..1090199 Low / High Rank; 1080000.., 1070000.., 1060000.. G Rank;
// 1020100..1020199 Arena quests.
// Our quest IDs, by slot: 0..199 Low and High Rank, 200..699 G Rank, 700..799 Arena quests (any rank). Quests are
// event quests to the game (so it sends them to the other players online): hunter event IDs 10D 0 0|1 NN with D 6..9
// (1 1xxxxx would be a Prowler quest), and 10 2 01 NN for Arena quests (10 2xxxx: a challenge quest, with fixed
// loadouts). Earlier versions used Hub IDs (10800 + s, 11500 + s - 200) and test 21 used 1190000 + s - 200
// (Prowler-only): the maker moves those to their slot's event ID.
const arenaSlot = 700

func eventIDOf(s int) int {
	if s >= arenaSlot {
		return 1020100 + s - arenaSlot
	}
	if s < 200 {
		return 1090000 + s
	}
	g := s - 200
	return 1080000 - g/200*10000 + g%200
}

// the slot of one of our IDs, and whether the ID is the slot's current (event) one
func slotOf(id int) (slot int, current, ok bool) {
	switch {
	case id >= 1090000 && id <= 1090199:
		return id - 1090000, true, true
	case id >= 1080000 && id <= 1080199:
		return 200 + id - 1080000, true, true
	case id >= 1070000 && id <= 1070199:
		return 400 + id - 1070000, true, true
	case id >= 1060000 && id <= 1060099:
		return 600 + id - 1060000, true, true
	case id >= 1020100 && id <= 1020199:
		return arenaSlot + id - 1020100, true, true
	case id >= 10800 && id <= 10999:
		return id - 10800, false, true
	case id >= 11500 && id <= 11999:
		return 200 + id - 11500, false, true
	case id >= 1190000 && id <= 1190499:
		return 200 + id - 1190000, false, true
	}
	return 0, false, false
}

func ourID(id int) bool { _, _, ok := slotOf(id); return ok }

// a G Rank ID
func gID(id int) bool { s, _, ok := slotOf(id); return ok && s >= 200 && s < arenaSlot }

// an Arena quest's ID (a custom quest's or a campaign quest's)
func arenaID(id int) bool { s, _, ok := slotOf(id); return ok && s >= arenaSlot || campArena(id) }

// the ID range a quest belongs in (0 Low / High Rank, 1 G Rank, 2 Arena), by slot and by spec
func rangeOfSlot(s int) int {
	switch {
	case s >= arenaSlot:
		return 2
	case s >= 200:
		return 1
	}
	return 0
}
func rangeOfSpec(s *Spec) int {
	switch {
	case s.Arena != 0:
		return 2
	case s.Star >= 11:
		return 1
	}
	return 0
}

// an event-range ID
func eventID(id int) bool { return id >= 1000000 }

// the Hub's own quests (GU 10101..11499 with 5 digits): the reference for balance
func hubID(id int) bool { return id >= 10101 && id <= 11499 }

// a quest of the Hub's quest board (board 10; the Hub's other boards hold special quests)
func hub10(q *QD) bool { return hubID(q.ID()) && q.u8(0x11) == 10 }

// the rank tier, village Low Rank (0) as Low Rank
func rankTier(q *QD) int {
	if r := q.Rank(); r == 3 || r == 5 {
		return r
	}
	return 1
}

// a resource's bytes (by arc path), read from an archive that holds it
func (ix *Index) resource(path string) ([]byte, error) {
	f, ok := ix.Res[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return entryOf(f, path)
}

func entryOf(file, path string) ([]byte, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	toc, err := arcTable(b)
	if err != nil {
		return nil, err
	}
	for _, t := range toc {
		if t.Path == path {
			return t.read(b)
		}
	}
	return nil, os.ErrNotExist
}

// a quest's 7 text tables (lang -> 7 strings) and each GMD's header word
func questTexts(file string, id int) (map[string][]string, map[string]uint32, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	toc, err := arcTable(b)
	if err != nil {
		return nil, nil, err
	}
	txt, unk := map[string][]string{}, map[string]uint32{}
	for _, t := range toc {
		if t.Type != typeGMD {
			continue
		}
		for _, l := range langs {
			if strings.HasSuffix(t.Path, "_"+l) && strings.Contains(t.Path, fmt.Sprintf("questData_%07d", id)) {
				d, err := t.read(b)
				if err != nil {
					continue
				}
				s, err := gmdStrings(d)
				if err != nil {
					continue
				}
				for len(s) < 7 {
					s = append(s, "")
				}
				txt[l], unk[l] = s, gmdUnk(d)
			}
		}
	}
	return txt, unk, nil
}
