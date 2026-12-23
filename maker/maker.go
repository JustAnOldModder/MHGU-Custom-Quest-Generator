package main

// Building a quest: a template (a game quest of the same kind and star, or the quest being edited) with the fields the
// editor manages overwritten, resources picked from the game's / DE's quests, text in all 7 languages, written as DE
// writes its quests: the quest archive and its loose questData / questLink / GMD files.

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Spec struct {
	ID           int    `json:"id"` // 0 = a new quest
	Star         int    `json:"star"`
	Objective    string `json:"objective"` // hunt, all (slay: an earlier version's hunt)
	Spawn        int    `json:"spawn"`     // multi-monster: spawn type (0 one at a time, 8 two at a time, 5 two then one)
	Stage        int    `json:"stage"`
	Start        int    `json:"start"` // 0 base camp, 1 random
	Minutes      int    `json:"minutes"`
	Carts        int    `json:"carts"`
	Requirement  int    `json:"requirement"` // the game's requirements (questData +0x1a, +0x1b): both must be met
	Requirement2 int    `json:"requirement2"`
	Fee          int    `json:"fee"`
	Reward       int    `json:"reward"`
	HRP          int    `json:"hrp"`
	Bosses       []Boss `json:"bosses"`
	Small        bool   `json:"small"`
	Zako         [3]int `json:"zako"`
	Title        string `json:"title"`
	Client       string `json:"client"`
	Description  string `json:"description"`
	RewardFrom   int    `json:"rewardFrom"` // the quest whose rewards to give (0 = picked for the monsters)
}

type Maker struct {
	in    *Install
	ix    *Index
	names *Names
	cat   *Catalog
	none  map[string][]string // a game quest's text with "None" as other monsters and subquest
}

func objectiveOf(q *QD) string {
	switch {
	case q.Type() == 5 && q.Obj1() == 3:
		return "all"
	case (q.Type() == 0 || q.Type() == 1) && q.Obj1() == 1: // Slay: a hunt of a monster that cannot be captured
		return "hunt"
	}
	return "other"
}

// the quest type the game shows on the board: 5 a multi-monster quest; a hunt is a Slay quest (1) when the game's own
// quests only ever slay the target, else a Hunt quest (0)
func (m *Maker) questType(s *Spec) int {
	if s.Objective == "all" {
		return 5
	}
	if len(s.Bosses) > 0 && m.cat.slayOnly(s.Bosses[0].Em) {
		return 1
	}
	return 0
}

func crlf(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n")
}
func uncrlf(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// an installed quest of ours, as the editor shows it
func (m *Maker) load(id int) (*Spec, error) {
	r := m.ix.Mine[id]
	if r == nil {
		return nil, fmt.Errorf("quest %d is not in this mod", id)
	}
	q := r.QD
	s := &Spec{ID: id, Star: q.Star(), Objective: objectiveOf(q), Spawn: q.Rush(), Stage: q.Stage(), Start: q.u8(0x15),
		Minutes: q.u8(0x16), Carts: q.u8(0x17), Requirement: q.u8(0x1a), Requirement2: q.u8(0x1b), Fee: q.Fee(),
		Reward: q.Reward(), HRP: q.HRP(),
		Bosses: q.Bosses(), Small: r.Link[5] != "z_m00d_000" && r.Link[5] != "",
		Zako: [3]int{q.u8(0xa5), q.u8(0xa6), q.u8(0xa7)}}
	if s.Objective == "hunt" { // the target first
		for i, b := range s.Bosses {
			if b.Em == q.Target1() && i > 0 {
				s.Bosses[0], s.Bosses[i] = s.Bosses[i], s.Bosses[0]
			}
		}
	}
	if txt, _, err := questTexts(r.File, id); err == nil && txt["eng"] != nil {
		s.Title, s.Client, s.Description = uncrlf(txt["eng"][0]), uncrlf(txt["eng"][1]), uncrlf(txt["eng"][2])
	}
	return s, nil
}

func (m *Maker) freeID(star int) (int, error) {
	lo, hi := 0, 199
	if star >= 11 {
		lo, hi = 200, 699
	}
	used := map[int]bool{}
	for id := range m.ix.Mine {
		if s, _, ok := slotOf(id); ok {
			used[s] = true
		}
	}
	for s := lo; s <= hi; s++ {
		if used[s] || isFile(m.questPath(eventIDOf(s))) {
			continue
		}
		return eventIDOf(s), nil
	}
	return 0, fmt.Errorf("no free quest slot left (%d quests of this rank)", hi-lo+1)
}

func (m *Maker) questPath(id int) string {
	return filepath.Join(m.in.OutDir, "loc", "arc", "quest", fmt.Sprintf("q%07d.arc", id))
}

// a quest's serial (the plugin starts its clear and NEW flags over when the quest at an ID changes): every save gives
// the quest a new random one, so a new or edited quest starts uncleared; quests made before serials have none (0)
func (m *Maker) serialPath(id int) string {
	return filepath.Join(m.in.OutDir, "loc", "arc", "quest", fmt.Sprintf("q%07d.cqid", id))
}

func (m *Maker) serial(id int) uint32 {
	b, err := os.ReadFile(m.serialPath(id))
	if err != nil || len(b) < 8 || string(b[:4]) != "CQID" {
		return 0
	}
	return binary.LittleEndian.Uint32(b[4:])
}

func newSerial() uint32 {
	var b [4]byte
	for {
		rand.Read(b[:])
		if v := binary.LittleEndian.Uint32(b[:]); v != 0 {
			return v
		}
	}
}

func (m *Maker) questFiles(id int) []string {
	sid := fmt.Sprintf("%07d", id)
	out := []string{m.questPath(id), m.serialPath(id),
		filepath.Join(m.in.OutDir, "loc", "quest", "questData", "questData_"+sid+".ext"),
		filepath.Join(m.in.OutDir, "loc", "quest", "questLink", "questLink_"+sid+".qdl")}
	for _, l := range langs {
		out = append(out, filepath.Join(m.in.OutDir, l, "quest", "questData", "questData_"+sid+"_"+l+".gmd"))
	}
	return out
}

func (m *Maker) delete(id int) error {
	if !ourID(id) {
		return fmt.Errorf("%d is not a Custom Quest ID", id)
	}
	var errs []string
	for _, f := range m.questFiles(id) {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			errs = append(errs, err.Error())
		}
	}
	m.ix.rescanMine(m.in)
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

// the game quest a new quest starts from: a Hub quest of the same kind, the target's own first (its music and
// settings), at the star or the nearest one in the rank
func (c *Catalog) template(objective string, star, em int) *QuestRec {
	kind := 0 // a hunt: the game's Hunt quests, its Slay quests for a monster that cannot be captured
	if objective == "slay" || objective == "hunt" && c.slayOnly(em) {
		kind = 1
	}
	ok := func(q *QD) bool {
		if objective == "all" {
			return multiAll(q)
		}
		return q.Type() == kind && singleTarget(q) && q.Obj1() == 1
	}
	pick := func(sameEm, sameRank bool) *QuestRec {
		var best *QuestRec
		bd := 999
		for _, r := range c.ix.Quests {
			q := r.QD
			if f := q.u16(0x16f); r.Src != "game" || !ok(q) || q.u8(0x18) != 0 || !hub10(q) || f != 0x300 && f != 0x308 {
				continue // (flags: bit 0 = an urgent quest, 3 = a key quest; harvest tours, arena and event quests differ)
			}
			if sameRank && rankOfStar(q.Star()) != rankOfStar(star) {
				continue
			}
			if sameEm {
				if objective == "all" && q.Boss(0).Em != em || objective != "all" && q.Target1() != em {
					continue
				}
			} else if objective != "all" && len(q.Bosses()) != 1 {
				continue
			}
			d := q.Star() - star
			if d < 0 {
				d = -d
			}
			if d < bd || d == bd && best != nil && q.ID() < best.QD.ID() {
				best, bd = r, d
			}
		}
		return best
	}
	for _, try := range [][2]bool{{true, true}, {true, false}, {false, true}, {false, false}} {
		if r := pick(try[0], try[1]); r != nil {
			return r
		}
	}
	if objective != "plain" && (objective != "hunt" || kind != 0) {
		return c.template("plain", star, em) // (any monster's Hunt quest)
	}
	return nil
}

func mostCommon(v []string, avoid map[string]bool) string {
	cnt := map[string]int{}
	for _, x := range v {
		cnt[x]++
	}
	keys := sortedKeys(cnt)
	sort.SliceStable(keys, func(i, j int) bool { return cnt[keys[i]] > cnt[keys[j]] })
	for _, k := range keys {
		if !avoid[k] {
			return k
		}
	}
	if len(keys) > 0 {
		return keys[0]
	}
	return ""
}

// a boss's spawn (setEmMain) on a map: one the game's quests use for this monster there, else for the monster a DE
// monster stands in for, else any of that map's
func (c *Catalog) pickSet(stage, em int, used map[string]bool) (string, string) {
	if v := c.sets[stage][em]; len(v) > 0 {
		return mostCommon(v, used), ""
	}
	if s, ok := c.standin[em]; ok {
		if v := c.sets[stage][s]; len(v) > 0 {
			return mostCommon(v, used), ""
		}
	}
	if v := c.setsAny[stage]; len(v) > 0 {
		return mostCommon(v, used), "spawn point borrowed from another monster on this map"
	}
	return "", "no spawn point on this map"
}

// the small monsters of a map at a rank: the emSetList the game's quests use most, and a quest that uses it (its text
// names the small monsters)
func (c *Catalog) pickESL(stage, rank int) (string, *QuestRec) {
	recs := c.esl[[2]int{stage, rank}]
	if len(recs) == 0 {
		for _, rk := range []int{1, 3, 5} {
			recs = append(recs, c.esl[[2]int{stage, rk}]...)
		}
	}
	var names []string
	for _, r := range recs {
		names = append(names, r.Link[5])
	}
	n := mostCommon(names, nil)
	var src *QuestRec
	for _, r := range recs { // its text lists the small monsters: a quest without other large monsters first
		if r.Link[5] == n && (src == nil || len(r.QD.Bosses()) < len(src.QD.Bosses())) {
			src = r
		}
	}
	if src == nil {
		return "", nil
	}
	return n, src
}

// a Special Permit level as the Hub star it is closest to (I..X: High Rank, G1..G5 and EX: G Rank)
func hubStar(star int) int {
	switch {
	case star >= 111:
		return min(14, star-100)
	case star >= 101:
		return 4 + (star-101)*3/9
	}
	return star
}

// the quest whose rewards a monster's quest gives: a quest with that target at the rank, the Hub's and the nearest
// star first, then the Special Permits', the villages' and DE's
func (c *Catalog) rewardSource(em, star int) (*QuestRec, string) {
	rank := rankOfStar(star)
	try := func(rk int) *QuestRec {
		var best *QuestRec
		bd := 1 << 30
		for _, s := range c.rewards[[2]int{em, rk}] {
			q := s.rec.QD
			if s.rec.Link[8] == "" || s.rec.Link[8] == "rem_000000" {
				continue
			}
			d := hubStar(s.star) - hubStar(star)
			if d < 0 {
				d = -d
			}
			if star > 100 && s.star == star {
				d = 0 // the same Special Permit level (EX: the EX quest of this monster)
			} else {
				d++
				if !hub10(q) {
					d += 20 // Special Permits, villages and the rest after the Hub's board
				}
			}
			if s.rec.Src != "game" {
				d += 5
			}
			if d < bd || d == bd && q.ID() < best.QD.ID() {
				best, bd = s.rec, d
			}
		}
		return best
	}
	if r := try(rank); r != nil {
		return r, ""
	}
	for _, rk := range map[int][]int{1: {3, 5}, 3: {5, 1}, 5: {3, 1}}[rank] {
		if r := try(rk); r != nil {
			return r, "no quest of this rank has this monster as its target: rewards of another rank's quest"
		}
	}
	return nil, "no quest has this monster as its target: the template's rewards"
}

type built struct {
	id    int
	files map[string][]byte // path under OutDir -> data
	notes []string
}

// requirement r of the game's table (main 0x1753ec8: {kind, -, p1, p2}, 50 rows; the text is questMessage 48 + r)
type reqRule struct{ kind, p1, p2 int }

var reqTable = func() []reqRule {
	t := []reqRule{{0, 0, 0}}
	for _, hr := range []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 20, 25, 30, 45, 50, 60, 100} {
		t = append(t, reqRule{1, hr, 999}) // 1..19: HR hr and up
	}
	for _, w := range []int{7, 14, 8, 18, 10, 16, 9, 19, 15, 21, 20, 13, 11, 17} {
		t = append(t, reqRule{3, 0, w}) // 20..33: one weapon type (GS, LS, SnS, DB, Lance, GL, Hammer, HH, SA, CB, IG, LBG, HBG, Bow)
	}
	t = append(t, reqRule{3, 1, 1}, reqRule{3, 2, 1}) // 34 Blademasters, 35 Gunners
	for _, st := range []int{0, 1, 2, 3, 5, 4} {
		t = append(t, reqRule{4, 0, st}) // 36..41: one Hunting Style
	}
	t = append(t, reqRule{5, 0, 0}, reqRule{5, 1, 0}, reqRule{3, 3, 0}, reqRule{2, 0, 0}, reqRule{7, 0, 0}) // 42 No Prowlers,
	// 43 Prowlers only, 44 RARE 1 weapons only, 45 No armor/talismans, 46 On-site items only
	return append(t, reqRule{6, 0, 1}, reqRule{6, 0, 2}, reqRule{6, 0, 3}) // 47..49: one, two, three players max
}()

// requirements the maker offers: every rule of the game's table but Prowlers only (these are hunter quests)
func reqOffered(r int) bool { return r >= 0 && r < len(reqTable) && r != 43 }

// gunner weapon types (the table's weapon type numbers): LBG, HBG, Bow
var gunnerTypes = map[int]bool{13: true, 11: true, 17: true}

// the weapon types a weapon rule allows (nil: any)
func weaponsOf(r reqRule) map[int]bool {
	if r.kind != 3 || r.p1 == 3 {
		return nil
	}
	all := []int{7, 14, 8, 18, 10, 16, 9, 19, 15, 21, 20, 13, 11, 17}
	out := map[int]bool{}
	for _, w := range all {
		if r.p1 == 0 && w == r.p2 || r.p1 == 1 && !gunnerTypes[w] || r.p1 == 2 && gunnerTypes[w] {
			out[w] = true
		}
	}
	return out
}

// the two requirements together: the game wants both, so two of one kind must not exclude each other
func reqConflict(a, b int) string {
	if a == 0 || b == 0 {
		return ""
	}
	if a == b {
		return "the two requirements are the same"
	}
	ra, rb := reqTable[a], reqTable[b]
	if ra.kind != rb.kind {
		return ""
	}
	switch ra.kind {
	case 1:
		return "choose one Hunter Rank requirement"
	case 4:
		return "a quest can ask for one Hunting Style only"
	case 6:
		return "choose one player limit"
	case 3:
		wa, wb := weaponsOf(ra), weaponsOf(rb)
		if wa == nil || wb == nil {
			return ""
		}
		for w := range wa {
			if wb[w] {
				return ""
			}
		}
		return "no weapon meets both requirements"
	}
	return ""
}

func (m *Maker) validate(s *Spec) error {
	if s.Objective == "slay" { // an earlier version's Slay: the same objective
		s.Objective = "hunt"
	}
	okStar := s.Star >= 1 && s.Star <= 7 || s.Star >= 11 && s.Star <= 14 || s.Star == exStar
	if old := m.ix.Mine[s.ID]; !okStar && s.ID != 0 && old != nil && old.QD.Star() == s.Star && s.Star > 100 {
		okStar = true // a Special Permit level kept (the Deviant EX quests)
	}
	if !okStar {
		return fmt.Errorf("star %d: Low Rank is 1-3, High Rank 4-7, G Rank 11-14 (G1-G4) and %d (EX)", s.Star, exStar)
	}
	switch s.Objective {
	case "hunt":
		if len(s.Bosses) < 1 || len(s.Bosses) > 5 {
			return errors.New("a hunt quest has one target monster (and at most 4 others)")
		}
	case "all":
		if len(s.Bosses) < 2 || len(s.Bosses) > 5 {
			return errors.New("a multi-monster quest has 2 to 5 monsters")
		}
		if s.Spawn < 0 || s.Spawn > 8 {
			return errors.New("unknown spawn order")
		}
	default:
		return errors.New("unknown objective " + s.Objective)
	}
	if m.names.stage(s.Stage, "eng") == "" {
		return fmt.Errorf("unknown map %d", s.Stage)
	}
	for _, b := range s.Bosses {
		if m.cat.Monsters[b.Em] == nil {
			return fmt.Errorf("unknown monster %#x", b.Em)
		}
		if b.HP < 0 || b.HP > 140 || b.Atk < 0 || b.Atk > 140 || b.Oth < 0 || b.Oth > 140 {
			return errors.New("stat rows go from 0 to 140")
		}
		if b.Size < 50 || b.Size > 200 {
			return errors.New("size goes from 50 to 200 %")
		}
	}
	if s.Minutes < 1 || s.Minutes > 99 {
		return errors.New("time limit: 1 to 99 minutes")
	}
	if s.Carts < 1 || s.Carts > 9 {
		return errors.New("faints: 1 to 9")
	}
	if !reqOffered(s.Requirement) || !reqOffered(s.Requirement2) {
		return errors.New("unknown requirement")
	}
	if e := reqConflict(s.Requirement, s.Requirement2); e != "" {
		return errors.New("requirements: " + e)
	}
	if s.Fee < 0 || s.Reward < 0 || s.HRP < 0 || s.Fee > 999999 || s.Reward > 9999999 || s.HRP > 99999 {
		return errors.New("money and points out of range")
	}
	if strings.TrimSpace(s.Title) == "" {
		return errors.New("the quest needs a title")
	}
	return nil
}

func (m *Maker) build(s *Spec) (*built, error) {
	if err := m.validate(s); err != nil {
		return nil, err
	}
	out := &built{files: map[string][]byte{}}
	note := func(f string, a ...any) { out.notes = append(out.notes, fmt.Sprintf(f, a...)) }
	rank := rankOfStar(s.Star)
	// the ID: kept, unless the quest moves between the G Rank range and the Low / High Rank one
	old := m.ix.Mine[s.ID]
	id := s.ID
	if slot, current, ok := slotOf(id); ok && !current && gID(id) == (s.Star >= 11) {
		id = eventIDOf(slot) // an earlier version's ID: this slot's event ID
	}
	if id == 0 || !ourID(id) || gID(id) != (s.Star >= 11) {
		var err error
		if id, err = m.freeID(s.Star); err != nil {
			return nil, err
		}
	}
	out.id = id
	// the base: the quest being edited (keeps what the editor does not manage), else a game template
	tpl := m.cat.template(s.Objective, s.Star, s.Bosses[0].Em)
	if tpl == nil {
		return nil, errors.New("no game quest of this kind to start from")
	}
	var base *QD
	var oldLink Link
	if old != nil {
		base, oldLink = old.QD.Clone(), old.Link
	} else {
		base = tpl.QD.Clone()
		for o := 0xa8; o < 0xd6; o++ { // no small-monster set conditions, appear conditions or intruders
			base.set8(o, 0)
		}
		for o := 0x55; o < 0x64; o++ {
			base.set8(o, 0)
		}
		base.set16(0x16f, 0x300) // a regular quest: not key, not urgent
		base.set8(0x58, 1)       // the supply deliveries most of the game's quests have
		base.set8(0x59, 1)
		base.set8(0x5e, 4)
		base.set8(0x5f, 4)
	}
	if r := faintReward(s.Reward, s.Carts); r != s.Reward {
		note("reward %d z set to %d z: the game gives one more faint unless the reward is a multiple of 100 z x faints", s.Reward, r)
		s.Reward = r
	}
	q := base
	typ := m.questType(s)
	q.set32(0xc, id)
	q.set8(0x10, typ)
	q.set8(0x11, 10)
	q.set8(0x12, s.Star)
	q.set8(0x13, rank)
	q.set8(0x14, s.Stage)
	q.set8(0x15, s.Start)
	q.set8(0x16, s.Minutes)
	q.set8(0x17, s.Carts)
	q.set8(0x18, 0)   // no arena equipment
	q.set32(0x16b, 0) // (set only by the Hub's special boards)
	q.set8(0x1a, s.Requirement)
	if old == nil || objectiveOf(old.QD) != s.Objective || old.QD.Target1() != s.Bosses[0].Em {
		for o := 0x1b; o < 0x2e; o++ {
			q.set8(o, 0)
		}
		if s.Objective == "all" {
			q.set8(0x1f, 3)
		} else {
			q.set8(0x1f, 1)
			q.set16(0x20, s.Bosses[0].Em)
			q.set16(0x22, 1)
		}
		q.set32(0x3d, 0) // no subquest: no sub reward
		q.set32(0x49, 0)
		q.set32(0x51, 0)
	}
	q.set8(0x1b, s.Requirement2)
	q.set8(0x1c, 0) // both requirements must be met (main 0x3a3514: 0 and, 1 or)
	if old == nil || rankTier(old.QD) != rank {
		for i := 0; i < 3; i++ {
			q.set8(0x2e+i, tpl.QD.u8(0x2e+i))
		}
	}
	q.set32(0x31, s.Fee)
	q.set32(0x39, s.Reward)
	q.set32(0x41, m.cat.academy(s.Star, s.Reward))
	q.set32(0x4d, s.HRP)
	for k := 0; k < 5; k++ {
		if k < len(s.Bosses) {
			q.SetBoss(k, s.Bosses[k])
		} else {
			q.SetBoss(k, Boss{})
		}
	}
	q.set8(0xa5, s.Zako[0])
	q.set8(0xa6, s.Zako[1])
	q.set8(0xa7, s.Zako[2])
	if s.Objective == "all" {
		q.set8(0xb2, s.Spawn)
	} else {
		q.set8(0xb2, 0)
	}
	icons := []int{}
	seen := map[int]bool{}
	for i, b := range s.Bosses {
		if s.Objective != "all" && i > 0 {
			break
		}
		ic := m.cat.icon(b.Em, b.Aura)
		if ic != 0 && !seen[ic] {
			icons = append(icons, ic)
			seen[ic] = true
		}
	}
	for k := 0; k < 5; k++ {
		v := 0
		if k < len(icons) {
			v = icons[k]
		}
		q.set8(0xd6+k, v)
	}
	q.SetMessages(id)

	// resources
	var link Link
	keep := old != nil && old.QD.Stage() == s.Stage
	used := map[string]bool{}
	for k := 0; k < 5; k++ {
		link[k] = "b_m00em000_00"
		if k >= len(s.Bosses) {
			continue
		}
		if keep && k < len(old.QD.Bosses()) && old.QD.Boss(k).Em == s.Bosses[k].Em && oldLink[k] != "" {
			link[k] = oldLink[k]
		} else {
			n, why := m.cat.pickSet(s.Stage, s.Bosses[k].Em, used)
			if n == "" {
				return nil, fmt.Errorf("%s: %s", m.names.monster(s.Bosses[k].Em, "eng"), why)
			}
			if why != "" {
				note("%s: %s", m.names.monster(s.Bosses[k].Em, "eng"), why)
			}
			link[k] = n
		}
		used[link[k]] = true
	}
	link[5], link[6], link[7] = "z_m00d_000", "z_m00d_000", "z_m00d_000"
	var eslSrc *QuestRec
	if s.Small {
		oldSmall := old != nil && oldLink[5] != "z_m00d_000" && oldLink[5] != ""
		if keep && oldSmall {
			link[5], link[6], link[7] = oldLink[5], oldLink[6], oldLink[7]
		} else if n, src := m.cat.pickESL(s.Stage, rank); n != "" {
			link[5], eslSrc = n, src
		} else {
			note("no small monsters known for this map")
		}
	}
	// rewards
	sameRewards := old != nil && s.RewardFrom == 0 && rankTier(old.QD) == rank && len(old.QD.Bosses()) > 0 &&
		old.QD.Boss(0).Em == s.Bosses[0].Em && (len(s.Bosses) < 2 || len(old.QD.Bosses()) > 1 && old.QD.Boss(1).Em == s.Bosses[1].Em)
	if sameRewards {
		copy(link[8:14], oldLink[8:14])
	} else {
		var src, src2 *QuestRec
		if s.RewardFrom != 0 {
			src = m.ix.ByID[s.RewardFrom]
			if src == nil {
				return nil, fmt.Errorf("quest %d (rewards) not found", s.RewardFrom)
			}
		} else {
			var why string
			src, why = m.cat.rewardSource(s.Bosses[0].Em, s.Star)
			if why != "" {
				note("rewards: %s", why)
			}
			if s.Objective == "all" && len(s.Bosses) > 1 {
				src2, _ = m.cat.rewardSource(s.Bosses[1].Em, s.Star)
			}
		}
		if src == nil {
			src = tpl
		}
		link[8], link[9], link[10], link[11] = src.Link[8], src.Link[9], src.Link[10], src.Link[11]
		if src2 != nil && src2.Link[8] != "" {
			link[9] = src2.Link[8]
		}
		link[12] = "rem_000000"
		link[13] = src.Link[13]
		if link[13] == "" || link[13] == "supp_0000000" || rankTier(src.QD) != rank {
			link[13] = tpl.Link[13]
		}
	}
	if keep && oldLink[14] != "" {
		link[14] = oldLink[14]
	} else if v := m.cat.plus[s.Stage]; len(v) > 0 {
		link[14] = mostCommon(v, nil)
	} else {
		link[14] = "0000"
	}
	var ents []ArcEntry
	have := map[string]bool{}
	for k := 0; k < linkSlots; k++ {
		p := linkPath(k, link[k])
		if have[p] {
			continue
		}
		have[p] = true
		var d []byte
		var err error
		if old != nil {
			d, err = entryOf(old.File, p)
		}
		if d == nil {
			d, err = m.ix.resource(p)
		}
		if err != nil {
			return nil, fmt.Errorf("resource %s not found in the game's or DE's quests", p)
		}
		ents = append(ents, ArcEntry{p, linkTypes[k], d})
	}

	// text
	gmds, err := m.texts(s, old, tpl, eslSrc, id)
	if err != nil {
		return nil, err
	}
	sid := fmt.Sprintf("%07d", id)
	ents = append(ents, ArcEntry{`loc\quest\questLink\questLink_` + sid, typeLink, link.Bytes()})
	for _, l := range langs {
		ents = append(ents, ArcEntry{l + `\quest\questData\questData_` + sid + "_" + l, typeGMD, gmds[l]})
	}
	ents = append(ents, ArcEntry{`loc\quest\questData\questData_` + sid, typeQD, q.Bytes()})
	arc, err := buildArc(ents)
	if err != nil {
		return nil, err
	}
	out.files[filepath.Join("loc", "arc", "quest", "q"+sid+".arc")] = arc
	if eventID(id) { // online, the game sends the quest as one image of 0x1c00 bytes: {id, size, the packed archive}
		if n := packedSize(arc); 8+n > 0x1c00 {
			note("the quest is %d bytes packed, %d too many to share online: shorten its texts", n, 8+n-0x1c00)
		}
	}
	serial := newSerial() // a new or edited quest: its clear mark starts over
	if serial != 0 {
		b := make([]byte, 8)
		copy(b, "CQID")
		binary.LittleEndian.PutUint32(b[4:], serial)
		out.files[filepath.Join("loc", "arc", "quest", "q"+sid+".cqid")] = b
	}
	out.files[filepath.Join("loc", "quest", "questData", "questData_"+sid+".ext")] = q.Bytes()
	out.files[filepath.Join("loc", "quest", "questLink", "questLink_"+sid+".qdl")] = link.Bytes()
	for _, l := range langs {
		out.files[filepath.Join(l, "quest", "questData", "questData_"+sid+"_"+l+".gmd")] = gmds[l]
	}
	return out, nil
}

// the quest's 7 GMDs: title, client, description (the editor's text in every language, unless unchanged), other
// monsters, objective, failure, subquest (the game's own wording, from quests that have it)
func (m *Maker) texts(s *Spec, old *QuestRec, tpl *QuestRec, eslSrc *QuestRec, id int) (map[string][]byte, error) {
	tplTxt, tplUnk, err := questTexts(tpl.File, tpl.QD.ID())
	if err != nil || tplTxt["eng"] == nil {
		return nil, errors.New("the template quest's text could not be read")
	}
	var oldTxt map[string][]string
	if old != nil {
		oldTxt, _, _ = questTexts(old.File, old.QD.ID())
	}
	none := m.noneText()
	obj := m.objectiveText(s)
	var other map[string][]string
	if s.Small && eslSrc != nil {
		other, _, _ = questTexts(eslSrc.File, eslSrc.QD.ID())
	}
	sameObjective := old != nil && objectiveOf(old.QD) == s.Objective && old.QD.Type() == m.questType(s) &&
		len(old.QD.Bosses()) == len(s.Bosses) && old.QD.Boss(0).Em == s.Bosses[0].Em
	sameSmall := old != nil && old.QD.Stage() == s.Stage && (old.Link[5] != "z_m00d_000") == s.Small
	out := map[string][]byte{}
	for _, l := range langs {
		t := make([]string, 7)
		pick := func(src map[string][]string, i int) string {
			if v := src[l]; len(v) > i && validText(v[i]) {
				return v[i]
			}
			eng := ""
			if v := src["eng"]; len(v) > i && validText(v[i]) {
				eng = v[i]
			}
			if (i == 3 || i == 6) && (eng == "" || eng == "None") { // "None" in this language
				if v := none[l]; len(v) > i && validText(v[i]) {
					return v[i]
				}
			}
			return eng
		}
		user := []string{s.Title, s.Client, s.Description}
		for i := 0; i < 3; i++ {
			t[i] = crlf(user[i])
			if oldTxt != nil && oldTxt["eng"] != nil && uncrlf(oldTxt["eng"][i]) == user[i] && len(oldTxt[l]) > i {
				t[i] = oldTxt[l][i] // unchanged: the quest's own translation stays
			}
		}
		switch {
		case sameSmall && oldTxt != nil:
			t[3] = pick(oldTxt, 3)
		case other != nil:
			t[3] = pick(other, 3)
		default:
			t[3] = pick(none, 3)
		}
		if sameObjective && oldTxt != nil {
			t[4] = pick(oldTxt, 4)
		} else {
			t[4] = obj[l]
		}
		t[5] = pick(tplTxt, 5)
		if oldTxt != nil {
			t[5] = pick(oldTxt, 5)
		}
		t[6] = pick(none, 6)
		if oldTxt != nil && sameObjective {
			t[6] = pick(oldTxt, 6)
		}
		unk := tplUnk[l]
		out[l] = gmdBuild(fmt.Sprintf("questData_%07d", id), t, unk)
	}
	return out, nil
}

// a game quest whose other monsters and subquest read "None"
func (m *Maker) noneText() map[string][]string {
	if m.none != nil {
		return m.none
	}
	for _, r := range m.ix.Quests {
		if r.Src != "game" || !hub10(r.QD) {
			continue
		}
		t, _, err := questTexts(r.File, r.QD.ID())
		if err != nil || t["eng"] == nil || t["eng"][3] != "None" || t["eng"][6] != "None" {
			continue
		}
		good := true
		for _, l := range langs {
			if v := t[l]; len(v) < 7 || !validText(v[3]) || !validText(v[6]) {
				good = false
			}
		}
		if good {
			m.none = t
			return t
		}
	}
	m.none = map[string][]string{"eng": {"", "", "", "None", "", "", "None"}}
	return m.none
}

// the main objective in every language: the game's own line for this objective and monster when a quest has it, else
// another monster's line with the name changed
func (m *Maker) objectiveText(s *Spec) map[string]string {
	out := map[string]string{}
	em := s.Bosses[0].Em
	var want func(q *QD) bool
	kind := m.questType(s)
	switch s.Objective {
	case "all":
		want = func(q *QD) bool { return multiAll(q) }
	default: // the game's own line for a Hunt quest, or for a Slay quest of a monster that cannot be captured; not
		// from a quest that also clears on a repel (+0x1e: its line adds "or repel it"), as ours never do
		want = func(q *QD) bool { return q.Type() == kind && singleTarget(q) && q.Obj1() == 1 && q.u8(0x1e) == 0 }
	}
	fill := func(t map[string][]string, from int) bool {
		if t["eng"] == nil || !validText(t["eng"][4]) {
			return false
		}
		for _, l := range langs {
			if v := t[l]; len(v) > 4 && v[4] != "" && !validText(v[4]) {
				return false
			}
		}
		for _, l := range langs {
			line := t["eng"][4]
			if v := t[l]; len(v) > 4 && v[4] != "" {
				line = v[4]
			}
			if from != 0 && from != em {
				a, b := m.names.monster(from, l), m.names.monster(em, l)
				if a == "" || b == "" || !strings.Contains(line, a) {
					return false
				}
				line = strings.Replace(line, a, b, 1)
			}
			out[l] = line
		}
		return true
	}
	var cands []*QuestRec
	for _, r := range m.ix.Quests {
		if want(r.QD) {
			cands = append(cands, r)
		}
	}
	if s.Objective == "all" {
		for _, r := range cands {
			if r.Src != "game" {
				continue
			}
			if t, _, err := questTexts(r.File, r.QD.ID()); err == nil && t["eng"] != nil && t["eng"][4] == "Hunt all large monsters" && fill(t, 0) {
				return out
			}
		}
	} else {
		for pass := 0; pass < 2; pass++ {
			for _, r := range cands {
				same := r.QD.Target1() == em
				if same != (pass == 0) || pass == 1 && r.Src != "game" {
					continue
				}
				t, _, err := questTexts(r.File, r.QD.ID())
				if err != nil {
					continue
				}
				if pass == 0 && fill(t, 0) || pass == 1 && fill(t, r.QD.Target1()) {
					return out
				}
			}
		}
	}
	verb := map[string]string{"hunt": "Hunt", "all": "Hunt all large monsters"}[s.Objective]
	if kind == 1 {
		verb = "Slay"
	}
	for _, l := range langs {
		if s.Objective == "all" {
			out[l] = verb
		} else {
			out[l] = verb + " " + m.names.monster(em, "eng")
		}
	}
	return out
}

func (m *Maker) save(s *Spec) (*built, error) {
	s.Title, s.Client = strings.TrimSpace(s.Title), strings.TrimSpace(s.Client)
	s.Description = strings.TrimRight(strings.ReplaceAll(s.Description, "\r\n", "\n"), " \n")
	keep := false // the quest's own description, unchanged: as it is
	if old := m.ix.Mine[s.ID]; s.ID != 0 && old != nil {
		if t, _, err := questTexts(old.File, s.ID); err == nil && t["eng"] != nil && uncrlf(t["eng"][2]) == s.Description {
			keep = true
		}
	}
	if !keep {
		s.Description = wrapText(s.Description, descWidth)
	}
	b, err := m.build(s)
	if err != nil {
		return nil, err
	}
	for rel, data := range b.files {
		p := filepath.Join(m.in.OutDir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, err
		}
		tmp := p + ".tmp"
		if err := os.WriteFile(tmp, data, 0o644); err != nil {
			return nil, err
		}
		if err := os.Rename(tmp, p); err != nil {
			os.Remove(tmp)
			return nil, err
		}
	}
	if s.ID != 0 && s.ID != b.id && m.ix.Mine[s.ID] != nil { // moved to the other ID range
		m.delete(s.ID)
	}
	m.ix.rescanMine(m.in)
	return b, nil
}
