package main

// Building a quest: a template (a game quest of the same kind and star, or the quest being edited) with the fields the
// editor manages overwritten, resources picked from the game's / DE's quests, text in all 7 languages, written as DE
// writes its quests: the quest archive and its loose questData / questLink / GMD files.

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type Spec struct {
	ID           int           `json:"id"` // 0 = a new quest
	Star         int           `json:"star"`
	Objective    string        `json:"objective"` // hunt, all (slay: an earlier version's hunt)
	Spawn        int           `json:"spawn"`     // multi-monster: spawn type (0 one at a time, 8 two at a time, 5 two then one)
	Stage        int           `json:"stage"`
	Start        int           `json:"start"` // 0 base camp, 1 random
	Minutes      int           `json:"minutes"`
	Carts        int           `json:"carts"`
	Requirement  int           `json:"requirement"` // the game's requirements (questData +0x1a, +0x1b): both must be met
	Requirement2 int           `json:"requirement2"`
	Fee          int           `json:"fee"`
	Reward       int           `json:"reward"`
	HRP          int           `json:"hrp"`
	Bosses       []Boss        `json:"bosses"`
	Small        bool          `json:"small"`
	Zako         [3]int        `json:"zako"`
	Title        string        `json:"title"`
	Client       string        `json:"client"`
	Description  string        `json:"description"`
	RewardFrom   int           `json:"rewardFrom"`        // the quest whose rewards to give (0 = picked for the monsters)
	Arena        int           `json:"arena"`             // an Arena quest (not 0): the hunters take one of its 5 loadouts
	Loadout      *Loadout      `json:"loadout,omitempty"` // an Arena quest's loadouts
	Kills        int           `json:"kills"`             // a Hunt-A-Thon: the kills that bring the Paw Pass Ticket to the supply box
	Surprise     bool          `json:"surprise"`          // other hunters online see ? icons and the objective without the monster
	Supply       []SupplyGroup `json:"supply"`            // your supply box (supply.go), null: the usual one
	Sub          *SubQuest     `json:"sub"`               // the subquest (sub.go), null: none
	subText      map[string]string
	campID       int // a campaign's quest: its ID (campaign.go)
}

type Maker struct {
	in       *Install
	ix       *Index
	names    *Names
	cat      *Catalog
	none     map[string][]string // a game quest's text with "None" as other monsters and subquest
	arenaTpl []*QuestRec         // the game's Arena quests: templates of ours (arena.go)
	arenaErr error
	gear     *Gear // the game's gear, for the loadout editor (gear.go)
	gearErr  error
}

func objectiveOf(q *QD) string {
	switch {
	case q.Type() == 5 && q.Obj1() == 3:
		return "all"
	case (q.Type() == 0 || q.Type() == 1) && q.Obj1() == 1: // Slay: a hunt of a monster that cannot be captured
		return "hunt"
	case q.Type() == 2 && q.Obj1() == 2:
		return "capture"
	case q.Type() == 4 && q.Obj1() == 7 && q.Obj2() == 1: // a Hunt-a-thon: deliver a Paw Pass Ticket or hunt them all
		return "huntathon"
	}
	return "other"
}

// the quest type the game shows on the board: 5 a multi-monster quest; a hunt is a Slay quest (1) when the game's own
// quests only ever slay the target, else a Hunt quest (0)
func (m *Maker) questType(s *Spec) int {
	if s.Objective == "all" {
		return 5
	}
	if s.Objective == "capture" { // (also a monster the game never captures: the user's choice, warned)
		return 2
	}
	if s.Objective == "huntathon" { // (the game's Hunt-a-thons: "hunt N" quests)
		return 4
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
	r := m.ix.rec(id)
	if r == nil {
		return nil, fmt.Errorf("quest %d is not in this mod", id)
	}
	q := r.QD
	s := &Spec{ID: id, Star: m.shownStar(id, q), Objective: objectiveOf(q), Spawn: q.Rush(), Stage: q.Stage(), Start: q.u8(0x15),
		Minutes: q.u8(0x16), Carts: q.u8(0x17), Requirement: q.u8(0x1a), Requirement2: q.u8(0x1b), Fee: q.Fee(),
		Reward: q.Reward(), HRP: q.HRP(),
		Bosses: q.Bosses(), Small: r.Link[5] != "z_m00d_000" && r.Link[5] != "",
		Zako: [3]int{q.u8(0xa5), q.u8(0xa6), q.u8(0xa7)}}
	for k := range s.Bosses { // its start area, when not the usual one (areas.go)
		a := m.cat.setArea(r.Link[k])
		if a == 0 { // (a spawn file of the quest's own)
			if d, err := entryOf(r.File, linkPath(0, r.Link[k])); err == nil && len(d) >= 0x20 {
				a = int(binary.LittleEndian.Uint32(d[0xc:]))
			}
		}
		if a > 0 && a != m.cat.usualArea(s.Stage, s.Bosses[k].Em) {
			s.Bosses[k].Area = a
		}
	}
	if s.Objective == "hunt" || s.Objective == "capture" { // the target first
		for i, b := range s.Bosses {
			if b.Em == q.Target1() && i > 0 {
				s.Bosses[0], s.Bosses[i] = s.Bosses[i], s.Bosses[0]
			}
		}
	}
	// the Queen's Seltas (seltas.go), right after it
	if i := queenAt(s.Bosses); i >= 0 && i+1 < len(s.Bosses) && plainMate(s.Bosses[i], s.Bosses[i+1]) {
		s.Bosses = slices.Delete(s.Bosses, i+1, i+2)
	}
	// Dalamadur's tail half, Ahtal-Neset, a mod monster's second body: the maker adds them (build)
	extra := map[int]bool{}
	for _, b := range s.Bosses {
		if p, ok := partnerOf(b.Em); ok {
			extra[p] = true
		}
	}
	if len(extra) > 0 {
		var keep []Boss
		for _, b := range s.Bosses {
			if !extra[b.Em] {
				keep = append(keep, b)
			}
		}
		s.Bosses = keep
	}
	if txt, _, err := questTexts(r.File, id); err == nil && txt["eng"] != nil {
		s.Title, s.Client, s.Description = uncrlf(txt["eng"][0]), uncrlf(txt["eng"][1]), uncrlf(txt["eng"][2])
	}
	if arenaID(id) {
		s.Arena = 1
		if e, slots := m.aceRead(id); e != nil && m.gear != nil {
			s.Loadout = m.gear.fromGame(e, slots) // (talismans of test builds' files made legal)
		}
	}
	if s.Objective == "huntathon" {
		s.Kills = huntathonKills(q)
	}
	s.Surprise = isFile(m.surprisePath(id))
	if t := q.u8(0x29); s.Arena == 0 && (t == subHunt || t == subWound || t == subMount) {
		s.Sub = &SubQuest{t, q.u16(0x2a), q.u16(0x2c), q.u32(0x3d), q.u32(0x49), q.u32(0x51)}
	}
	if side := m.supplyRead(id); side != nil {
		s.Supply = side.Groups
		if s.Objective != "huntathon" {
			s.Supply = noHuntDelivery(s.Supply)
		}
		for _, g := range s.Supply { // (an earlier build's stacks bigger than a hunter carries)
			for i := range g.Items {
				g.Items[i].Count = clampInt(g.Items[i].Count, 1, m.slotMax(g.Items[i].Item))
			}
		}
	}
	return s, nil
}

// a Hunt-a-thon's kills for its Paw Pass Ticket: the supply delivery of label 2 on hunting the target (questData
// +0x58 / +0x5e: {u8 label, u8 type, u16 target, u16 count}; type 2 = that many of the target hunted)
func huntathonKills(q *QD) int {
	for _, o := range []int{0x58, 0x5e} {
		if q.u8(o) == 2 && q.u8(o+1) == 2 {
			return q.u16(o + 4)
		}
	}
	return 2
}

// the quest's hidden version for the other hunters online (a Surprise quest): the archive with ? icons and the
// objective without the monster's name; the plugin sends it in place of the quest's own
func (m *Maker) surprisePath(id int) string {
	return filepath.Join(m.root(id), "loc", "arc", "quest", fmt.Sprintf("q%07d.sur", id))
}

// where a quest's files are kept: a campaign's in its store, a custom quest's in the romfs
func (m *Maker) root(id int) string {
	if campIDOK(id) {
		return m.in.StoreDir
	}
	return m.in.OutDir
}

func (m *Maker) freeID(s *Spec) (int, error) {
	lo, hi := customSlots(rangeOfSpec(s)) // (the others are kept for campaigns: deploy.go)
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
	return 0, fmt.Errorf("no free quest slot left: your own quests have %d places of this kind (delete some)", hi-lo+1)
}

func (m *Maker) questPath(id int) string {
	return filepath.Join(m.root(id), "loc", "arc", "quest", fmt.Sprintf("q%07d.arc", id))
}

// a quest's serial (the plugin starts its clear and NEW flags over when the quest at an ID changes): every save gives
// the quest a new random one, so a new or edited quest starts uncleared; quests made before serials have none (0)
func (m *Maker) serialPath(id int) string {
	return filepath.Join(m.root(id), "loc", "arc", "quest", fmt.Sprintf("q%07d.cqid", id))
}

func (m *Maker) serial(id int) uint32 {
	b, err := os.ReadFile(m.serialPath(id))
	if err != nil || len(b) < 8 || string(b[:4]) != "CQID" {
		return 0
	}
	return binary.LittleEndian.Uint32(b[4:])
}

// the tier a quest was saved with ('CQT1' after its serial): Musou (117) or none (0); known = false for quests
// saved before (maker 1.5 test 8 knew Musou by its rows)
func (m *Maker) savedTier(id int) (tier int, known bool) {
	b, err := os.ReadFile(m.serialPath(id))
	if err != nil || len(b) < 16 || string(b[:4]) != "CQID" || string(b[8:12]) != "CQT1" {
		return 0, false
	}
	return int(binary.LittleEndian.Uint32(b[12:])), true
}

// the star the maker shows for one of its quests: Musou for an EX quest saved as Musou
func (m *Maker) shownStar(id int, q *QD) int {
	if q.Star() != exStar {
		return q.Star()
	}
	if t, known := m.savedTier(id); known {
		if t == musouStar {
			return musouStar
		}
		return exStar
	}
	return shownStar(q)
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
	out := []string{m.questPath(id), m.realPath(id), m.serialPath(id), m.acePath(id), m.surprisePath(id), m.surKeepPath(id),
		filepath.Join(m.root(id), "loc", "quest", "questData", "questData_"+sid+".ext"),
		filepath.Join(m.root(id), "loc", "quest", "questLink", "questLink_"+sid+".qdl"), m.supplyPath(id)}
	for _, l := range langs {
		out = append(out, filepath.Join(m.root(id), l, "quest", "questData", "questData_"+sid+"_"+l+".gmd"))
	}
	return append(append(out, m.hiddenGMDPaths(id)...), m.secretFiles(id)...)
}

// a Surprise quest's hidden texts as loose files (<lang>/quest/questData/questData_<ID>_<lang>_hidden.gmd): online,
// the plugin loads them (sResource, rGUIMessage) and the game sends them in the quest's data message in place of the
// quest's own texts, which the other hunters' games show
func hiddenGMD(l, sid string) string {
	return filepath.Join(l, "quest", "questData", "questData_"+sid+"_"+l+"_hidden.gmd")
}

func (m *Maker) hiddenGMDPaths(id int) []string {
	var out []string
	for _, l := range langs {
		out = append(out, filepath.Join(m.root(id), hiddenGMD(l, fmt.Sprintf("%07d", id))))
	}
	return out
}

func (m *Maker) delete(id int) error {
	if !ourID(id) && !campIDOK(id) {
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
	// Nakarkos: the game's High Rank quest for it at any rank (the stats are the quest's own). Its quests are all
	// Urgent ones, which the search below leaves out, and a quest built from another monster's leaves it stuck at 1 HP
	if r := c.ix.ByID[questNakarkos]; em == emNakarkos && r != nil && r.Src == "game" {
		return r
	}
	kind := 0 // a hunt: the game's Hunt quests, its Slay quests for a monster that cannot be captured
	if objective == "slay" || objective == "hunt" && c.slayOnly(em) {
		kind = 1
	}
	ok := func(q *QD) bool {
		switch objective {
		case "all":
			return multiAll(q)
		case "capture":
			return q.Type() == 2 && singleTarget(q) && q.Obj1() == 2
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
	var modded []string // (a mod's map has only its own monsters' points)
	for _, v := range c.sets[stage] {
		modded = append(modded, v...)
	}
	if len(modded) > 0 {
		return mostCommon(modded, used), "spawn point borrowed from another monster on this map"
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

// whether a quest of the game's (DE's, a mod's) with this monster as its target gives rewards at this rank. Rewards are
// only ever of the quest's own rank.
func (c *Catalog) hasRewards(em, star int) bool {
	return slices.ContainsFunc(c.rewards[[2]int{em, rankOfStar(star)}], func(s rewardSrc) bool { return usableRewards(s.rec) })
}

func usableRewards(r *QuestRec) bool { return r.Link[8] != "" && r.Link[8] != "rem_000000" }

// rewards with no large monster's materials: those of a quest of the game's for the rank that has no large monster
// (gathering and small monsters), the Hub's and the nearest star first
func (c *Catalog) plainRewards(star int) *QuestRec {
	var best *QuestRec
	bd := 1 << 30
	for _, r := range c.ix.Quests {
		q := r.QD
		if r.Src != "game" || q.ID() >= 1000000 || rankTier(q) != rankOfStar(star) || len(q.Bosses()) != 0 || q.Target1() == 0 ||
			!usableRewards(r) || strings.HasPrefix(r.Link[8], "rem_31") {
			continue
		}
		d := abs(hubStar(q.Star()) - hubStar(star))
		if !hub10(q) {
			d += 20
		}
		if d < bd || d == bd && q.ID() < best.QD.ID() {
			best, bd = r, d
		}
	}
	return best
}

// the quest whose rewards a monster's quest gives: a quest with that target at the rank, the Hub's and the nearest
// star first, then the Special Permits', the villages' and DE's; else plain rewards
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
	if r := c.plainRewards(star); r != nil {
		return r, "no quest of this rank has this monster as its target: rewards without large monster materials"
	}
	return nil, "no quest has this monster as its target: the template's rewards"
}

// the monsters a quest's rewards can be about: the target, or a Hunt all's monsters (second bodies aside)
func rewardBosses(s *Spec) []int {
	if s.Objective != "all" {
		return []int{s.Bosses[0].Em}
	}
	var out []int
	for i, b := range s.Bosses {
		if !isPartner(s.Bosses, i) && !b.mate {
			out = append(out, b.Em)
		}
	}
	return out
}

// those of them with rewards at the quest's rank
func (m *Maker) rewarded(s *Spec) []int {
	return slices.DeleteFunc(rewardBosses(s), func(em int) bool { return !m.cat.hasRewards(em, s.Star) })
}

type built struct {
	id    int
	files map[string][]byte // path under OutDir -> data
	notes []string
	supp  []byte // the usual supply table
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

// the stat rows of the game's table (enemy\resident\em_nando_tbl: 141 rows)
const maxRow = 140

func clampRow(v int) int { return clampInt(v, 0, maxRow) }

func clampInt(v, lo, hi int) int { return min(max(v, lo), hi) }

// the most times a Hunt-A-Thon's monster appears (boss +4, a byte; the game's own quests go up to 99)
const maxRestore = 99

func (m *Maker) validate(s *Spec) error {
	if s.Objective == "slay" { // an earlier version's Slay: the same objective
		s.Objective = "hunt"
	}
	okStar := s.Star >= 1 && s.Star <= 7 || s.Star >= 11 && s.Star <= 14 || s.Star == exStar || s.Star == musouStar
	if old := m.ix.rec(s.ID); !okStar && s.ID != 0 && old != nil && old.QD.Star() == s.Star && s.Star > 100 {
		okStar = true // a Special Permit level kept (the Deviant EX quests)
	}
	if !okStar {
		return fmt.Errorf("star %d: Low Rank is 1-3, High Rank 4-7, G Rank 11-14 (G1-G4), %d (EX) and %d (Musou)", s.Star, exStar, musouStar)
	}
	switch s.Objective {
	case "hunt", "capture":
		if len(s.Bosses) < 1 || len(s.Bosses) > 5 {
			return errors.New("a hunt or capture quest has one target monster (and at most 4 others)")
		}
	case "all":
		if len(s.Bosses) < 2 || len(s.Bosses) > 5 {
			return errors.New("a multi-monster quest has 2 to 5 monsters")
		}
		if s.Spawn < 0 || s.Spawn > 8 {
			return errors.New("unknown spawn order")
		}
	case "huntathon":
		if len(s.Bosses) != 1 {
			return errors.New("a Hunt-A-Thon has one monster")
		}
		if s.Arena != 0 {
			return errors.New("an Arena quest can't be a Hunt-A-Thon")
		}
		b := &s.Bosses[0]
		if _, ok := fixedStage[b.Em]; ok { // (Dalamadur's two halves, the Fortress monsters: one fight each)
			return fmt.Errorf("%s can't be a Hunt-A-Thon monster", m.names.monster(b.Em, "eng"))
		}
		b.Restore = clampInt(b.Restore, 1, maxRestore) // (a number past the range: its end)
		s.Kills = clampInt(s.Kills, 1, b.Restore)
	default:
		return errors.New("unknown objective " + s.Objective)
	}
	if s.Objective != "huntathon" { // (restore is a Hunt-A-Thon's: elsewhere every monster appears once)
		for i := range s.Bosses {
			s.Bosses[i].Restore = 1
		}
	}
	for i := range s.Bosses { // a number past its range: the range's end (a row past the game's table: its last)
		b := &s.Bosses[i]
		b.HP, b.Atk, b.Oth = clampRow(b.HP), clampRow(b.Atk), clampRow(b.Oth)
		b.Size, b.Sub = clampInt(b.Size, 1, 65535), clampInt(b.Sub, 0, 255)
		if b.Em>>8 == 4 { // a Deviant's AI tier: 0 to 2 (EX)
			b.Sub = min(b.Sub, 2)
		}
		hyperOK := false
		if mi := m.cat.Monsters[b.Em]; mi != nil {
			hyperOK = mi.HyperOK
		}
		b.Hyper = b.Hyper && hyperOK // (Hyper only where the game has the monster Hyper)
		if !m.cat.frenzyOK(b.Em) || b.Frenzy < 0 || b.Frenzy > frzLater {
			b.Frenzy = 0
		}
		b.Aura = encodeAura(b.Em, b.Hyper, b.Enraged) // (its options in the quest's byte 3: special.go)
		b.Area = m.cat.checkArea(s.Stage, b.Area)     // (a start area of the map, else the usual: areas.go)
	}
	if err := m.cat.checkMod(s); err != nil {
		return err
	}
	if err := m.checkQueen(s); err != nil {
		return err
	}
	for i := range s.Zako {
		s.Zako[i] = clampRow(s.Zako[i])
	}
	if m.names.stage(s.Stage, "eng") == "" {
		return fmt.Errorf("unknown map %d", s.Stage)
	}
	if s.campID != 0 && s.Stage == stageFortress && !(s.Objective == "hunt" && len(s.Bosses) == 1 && s.Bosses[0].Em == emLaoShan) {
		return fmt.Errorf("in a campaign, the %s is only for a Lao-Shan Lung hunt", m.names.stage(stageFortress, "eng"))
	}
	if s.Objective != "all" && len(m.cat.withModBodies(s.Bosses)) > 5 {
		return fmt.Errorf("too many monsters: a quest has 5 places")
	}
	kas := 0
	for i, b := range s.Bosses {
		if m.cat.Monsters[b.Em] == nil {
			return fmt.Errorf("unknown monster %#x", b.Em)
		}
		name := m.names.monster(b.Em, "eng")
		// (the game has a Low Rank Nakarkos quest of its own, but a new quest with it in Low Rank stays at 1 HP)
		if b.Em == emNakarkos && rankOfStar(s.Star) < 3 {
			return fmt.Errorf("%s only works from High Rank (4★) up: in Low Rank it stays at 1 HP and never dies", name)
		}
		if b.Restore < 1 {
			return fmt.Errorf("%s: restore 0 means it never appears; 1 or more", name)
		}
		if _, ok := companion[b.Em]; ok { // (Ahtal-Ka: detables.go)
			kas++
			switch {
			case s.Objective == "huntathon":
				return fmt.Errorf("%s can't be in a Hunt-A-Thon", name)
			case s.Objective != "all" && i > 0:
				return fmt.Errorf("%s can only be the target of a quest", name)
			case kas > 1:
				return fmt.Errorf("a quest can have one %s", name)
			case len(s.Bosses) > 4:
				return fmt.Errorf("a quest with %s has at most 4 monsters: Ahtal-Neset, which comes with it, takes the fifth place", name)
			}
		}
		if st, ok := fixedStage[b.Em]; ok {
			if s.Objective == "all" || i > 0 {
				return fmt.Errorf("%s can only be the one target of a quest", name)
			}
			if s.Stage != st {
				return fmt.Errorf("%s only works on the %s", name, m.names.stage(st, "eng"))
			}
		}
	}
	if _, _, ok := kaLast(s.Bosses); ok && s.Objective == "all" && !kaSpawnOK(s.Spawn, len(s.Bosses)+1) {
		for v := 0; v < 8; v++ { // (Ahtal-Ka and Ahtal-Neset: the last group, of two)
			if kaSpawnOK(v, len(s.Bosses)+1) {
				s.Spawn = v
				break
			}
		}
	}
	s.Minutes, s.Carts = clampInt(s.Minutes, 1, 99), clampInt(s.Carts, 1, 255)
	if !reqOffered(s.Requirement) || !reqOffered(s.Requirement2) {
		return errors.New("unknown requirement")
	}
	if e := reqConflict(s.Requirement, s.Requirement2); e != "" {
		return errors.New("requirements: " + e)
	}
	s.Fee, s.Reward, s.HRP = clampInt(s.Fee, 0, 999999), clampInt(s.Reward, 0, 9999999), clampInt(s.HRP, 0, 99999)
	if strings.TrimSpace(s.Title) == "" {
		return errors.New("the quest needs a title")
	}
	if s.Arena != 0 {
		if m.arenaErr != nil {
			return m.arenaErr
		}
		if m.gear == nil {
			return fmt.Errorf("Arena quests need the game's gear tables: %v", m.gearErr)
		}
		if s.Loadout == nil {
			return errors.New("an Arena quest needs its 5 loadouts")
		}
		if err := m.gear.checkLoadout(s.Loadout, s.Minutes); err != nil {
			return err
		}
	}
	return nil
}

func (m *Maker) build(s *Spec) (*built, error) {
	if err := m.validate(s); err != nil {
		return nil, err
	}
	if queenAt(s.Bosses) >= 0 { // Seltas Queen: with its Seltas (seltas.go)
		orig := s.Bosses
		s.Bosses, s.Spawn = m.withSeltas(s)
		defer func() { s.Bosses = orig }()
	}
	if k, tail, ok := kaLast(s.Bosses); ok && s.Objective == "all" { // Ahtal-Ka in Hunt all: last, with Ahtal-Neset
		orig := s.Bosses // (detables.go)
		ka := orig[k]
		t := ka
		t.Em, t.Aura, t.Hyper, t.Enraged, t.Frenzy, t.Size, t.SizeTbl = tail, 0, false, false, 0, 100, 0
		var bs []Boss
		for i, b := range orig {
			if i != k {
				bs = append(bs, b)
			}
		}
		s.Bosses = append(bs, ka, t)
		defer func() { s.Bosses = orig }()
	} else if tail, ok := partnerOf(s.Bosses[0].Em); ok && modPartner[s.Bosses[0].Em] == 0 { // its second half or companion as the second boss, its stats
		orig := s.Bosses
		t := orig[0]
		t.Em, t.Aura, t.Hyper, t.Enraged, t.Frenzy = tail, 0, false, false, 0
		if _, ok := companion[orig[0].Em]; ok { // (Ahtal-Neset as in the game's quests: its own size)
			t.Size, t.SizeTbl = 100, 0
		}
		s.Bosses = append([]Boss{orig[0], t}, orig[1:]...)
		defer func() { s.Bosses = orig }()
	}
	if bs := m.cat.withModBodies(s.Bosses); len(bs) > len(s.Bosses) { // each mod monster's second body after it
		orig := s.Bosses
		s.Bosses = bs
		defer func() { s.Bosses = orig }()
	}
	if (noSmallStage[s.Stage] || s.Arena != 0) && s.Small {
		s.Small = false
		defer func() { s.Small = true }()
	}
	out := &built{files: map[string][]byte{}}
	note := func(f string, a ...any) { out.notes = append(out.notes, fmt.Sprintf(f, a...)) }
	if (len(s.Bosses) > 1 || s.Objective == "huntathon") && slices.ContainsFunc(s.Bosses, func(b Boss) bool { return b.Em == emNakarkos }) {
		note("Nakarkos: the game only has it alone in a Hunt; otherwise it may stay at 1 HP and never die")
	}
	rank := rankOfStar(s.Star)
	// the ID: kept, unless the quest moves between the G Rank range and the Low / High Rank one (a campaign's
	// quest: the ID campaign.go gives it)
	old := m.ix.rec(s.ID)
	id := s.ID
	if s.campID != 0 {
		id = s.campID
	} else {
		old = m.ix.Mine[s.ID]
		want := rangeOfSpec(s) // the ID range: Low / High Rank, G Rank or Arena
		if slot, current, ok := slotOf(id); ok && !current && rangeOfSlot(slot) == want && !campSlotKept(slot) {
			id = eventIDOf(slot) // an earlier version's ID: this slot's event ID
		}
		if slot, _, ok := slotOf(id); id == 0 || !ok || rangeOfSlot(slot) != want {
			var err error
			if id, err = m.freeID(s); err != nil {
				return nil, err
			}
		}
	}
	out.id = id
	// the base: the quest being edited (keeps what the editor does not manage), else a game template; an Arena quest
	// starts from the game's Arena quest nearest in rank (its flags, no supplies)
	var arena *QuestRec
	if s.Arena != 0 {
		arena = m.arenaTemplate(s.Star)
	}
	if old != nil && arenaID(old.QD.ID()) != (arena != nil) {
		old = nil // an Arena quest made a normal one, or the other way: built anew
	}
	var tpl *QuestRec
	if arena != nil {
		tpl = arena
	} else if s.Objective == "huntathon" { // (a Hunt quest of the star made one: the game has Hunt-a-thons at few stars)
		tpl = m.cat.template("hunt", s.Star, s.Bosses[0].Em)
	} else {
		tpl = m.cat.template(s.Objective, s.Star, s.Bosses[0].Em)
	}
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
		if arena == nil {
			base.set16(0x16f, 0x300) // a regular quest: not key, not urgent
			base.set8(0x58, 1)       // the supply deliveries most of the game's quests have
			base.set8(0x59, 1)
			base.set8(0x5e, 4)
			base.set8(0x5f, 4)
		} // (an Arena quest keeps the game's Arena flags, 0x42, and has no supplies)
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
	q.set8(0x12, gameStar(s.Star)) // (Musou: EX to the game)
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
		switch s.Objective {
		case "all":
			q.set8(0x1f, 3)
		case "capture":
			q.set8(0x1f, 2)
			q.set16(0x20, s.Bosses[0].Em)
			q.set16(0x22, 1)
		case "huntathon": // (its counts follow below)
		default:
			q.set8(0x1f, 1)
			q.set16(0x20, s.Bosses[0].Em)
			q.set16(0x22, 1)
		}
		q.set32(0x3d, 0) // no subquest: no sub reward
		q.set32(0x49, 0)
		q.set32(0x51, 0)
	}
	if s.Objective == "all" { // Ahtal-Ka: a second objective, hunt it, either one clears (detables.go kaLast)
		q.set8(0x1d, 0)
		for o := 0x24; o < 0x29; o++ {
			q.set8(o, 0)
		}
		if k, _, ok := kaLast(s.Bosses); ok {
			q.set8(0x1d, 2)
			q.set8(0x24, 1)
			q.set16(0x25, s.Bosses[k].Em)
			q.set16(0x27, 1)
		}
		// an Estrellian, last with its butterfly: the same, hunting it clears, the butterfly down or not
		for _, b := range s.Bosses {
			if _, ok := modPartner[b.Em]; ok {
				q.set8(0x1d, 2)
				q.set8(0x24, 1)
				q.set16(0x25, b.Em)
				q.set16(0x27, 1)
			}
		}
	}
	if s.Objective == "huntathon" {
		// the game's Hunt-a-thons (407, 411, 11349...): objective 1 deliver a Paw Pass Ticket (7), objective 2 hunt the
		// target as many times as it can appear, either one clears (+0x1d 2); the ticket comes in supply delivery 2
		// (label 2) on that many kills, delivery 1 (label 1) as most quests have it
		em := s.Bosses[0].Em
		for o := 0x1d; o < 0x2e; o++ {
			q.set8(o, 0)
		}
		q.set8(0x1d, 2)
		q.set8(0x1f, 7)
		q.set16(0x22, 1)
		q.set8(0x24, 1)
		q.set16(0x25, em)
		q.set16(0x27, s.Bosses[0].Restore)
		q.set32(0x3d, 0)
		q.set32(0x49, 0)
		q.set32(0x51, 0)
		if arena == nil {
			for o := 0x58; o < 0x64; o++ {
				q.set8(o, 0)
			}
			q.set8(0x58, 1)
			q.set8(0x59, 1)
			q.set8(0x5e, 2)
			q.set8(0x5f, 2)
			q.set16(0x60, em)
			q.set16(0x62, s.Kills)
		}
	} else if arena == nil && (q.u8(0x58) == 2 && q.u8(0x59) == 2 || q.u8(0x5e) == 2 && q.u8(0x5f) == 2) {
		for o := 0x58; o < 0x64; o++ { // a Hunt-A-Thon no more: the deliveries most of the game's quests have
			q.set8(o, 0)
		}
		q.set8(0x58, 1)
		q.set8(0x59, 1)
		q.set8(0x5e, 4)
		q.set8(0x5f, 4)
	}
	q.set8(0x1b, s.Requirement2)
	q.set8(0x1c, 0) // both requirements must be met (main 0x3a3514: 0 and, 1 or)
	if arena == nil {
		if old == nil || levelTier(old.QD) != rank { // (the carve and gathering levels: levels.go)
			setLevels(q, tpl.QD, rank)
		}
	} else if old == nil || rankTier(old.QD) != rank {
		for i := 0; i < 3; i++ {
			q.set8(0x2e+i, tpl.QD.u8(0x2e+i))
		}
	}
	q.set32(0x31, s.Fee)
	q.set32(0x39, s.Reward)
	if arena != nil {
		q.set32(0x41, 0) // (the game's Arena quests give no academy points)
	} else {
		q.set32(0x41, m.cat.academy(s.Star, s.Reward))
	}
	q.set32(0x4d, s.HRP)
	for k := 0; k < 5; k++ {
		if k < len(s.Bosses) {
			b := s.Bosses[k]
			if b.Size != 100 || m.cat.oneSize(b.Em) { // one size only, or a size of the user's: no size table, which would replace it with its random size
				b.SizeTbl = 0 // (main 0x684b4; the game's own quests with another size have table 0 too)
			}
			q.SetBoss(k, b)
		} else {
			q.SetBoss(k, Boss{})
		}
	}
	q.set32(qdOptions, optionBits(s.Bosses)) // Always Enraged (special.go)
	q.set8(0xa5, s.Zako[0])
	q.set8(0xa6, s.Zako[1])
	q.set8(0xa7, s.Zako[2])
	if s.Objective == "all" {
		q.set8(0xb2, s.Spawn)
	} else {
		q.set8(0xb2, 0)
	}
	icons := []int{} // one per large monster, two of a kind too (as in the game's quests)
	for i, b := range s.Bosses {
		if s.Objective != "all" && i > 0 {
			break
		}
		if i > 0 && (isPartner(s.Bosses, i) || b.mate) { // (none for the maker's own Ahtal-Neset, Dalamadur's tail, Seltas)
			continue
		}
		if ic := m.cat.icon(b.Em, b.hyperAura()); ic != 0 {
			icons = append(icons, ic)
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
	if err := m.spreadAreas(s, note); err != nil {
		return nil, err
	}
	var link Link
	ownSets := map[string][]byte{} // spawn files of the quest's own (areas.go)
	keep := old != nil && old.QD.Stage() == s.Stage
	used := map[string]bool{}
	for k := 0; k < 5; k++ {
		link[k] = "b_m00em000_00"
		if k >= len(s.Bosses) {
			continue
		}
		want := s.Bosses[k].Area // (its start area: chosen, else the usual one; areas.go)
		if want == 0 {
			want = m.cat.usualArea(s.Stage, s.Bosses[k].Em)
		}
		if k > 0 && s.Bosses[k].mate { // the Queen's Seltas: where the Queen is
			link[k] = link[k-1]
			continue
		}
		// a mod monster's second body on a map its quests don't use, or with a chosen area: it starts with the first
		if k > 0 {
			if p, ok := modPartner[s.Bosses[k-1].Em]; ok && s.Bosses[k].Em == p && (len(m.cat.sets[s.Stage][p]) == 0 || s.Bosses[k-1].Area != 0) {
				link[k] = link[k-1]
				continue
			}
		}
		if keep && k < len(old.QD.Bosses()) && old.QD.Boss(k).Em == s.Bosses[k].Em && oldLink[k] != "" &&
			m.cat.setArea(oldLink[k]) == want {
			link[k] = oldLink[k]
		} else if n, why := m.cat.pickSetIn(s.Stage, s.Bosses[k].Em, s.Bosses[k].Area, used); s.Bosses[k].Area != 0 && n != "" {
			if why != "" && !isPartner(s.Bosses, k) { // (none for the maker's own Ahtal-Neset)
				note("%s: %s", m.names.monster(s.Bosses[k].Em, "eng"), why)
			}
			link[k], used[n] = n, true
			if m.cat.setPt[n].state != 0 { // a point with a start state (the second monster's of some quests, asleep?):
				if d, err := m.ix.resource(linkPath(0, n)); err == nil && len(d) >= 0x20 { // the quest's own file, state 0
					d = append([]byte(nil), d...)
					binary.LittleEndian.PutUint32(d[8:], 0)
					link[k] = ownSetName(id, k)
					ownSets[linkPath(0, link[k])] = d
				}
			}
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
	// (not the game's Arena reward tables, rem_31xxxx, that the test builds' Arena quests had: picked anew)
	sameRewards := old != nil && s.RewardFrom == 0 && rankTier(old.QD) == rank && len(old.QD.Bosses()) > 0 &&
		!strings.HasPrefix(oldLink[8], "rem_31") &&
		len(m.rewarded(s)) == len(rewardBosses(s)) &&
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
			if rankTier(src.QD) != rank {
				note("rewards: the quest you chose is of another rank, so its materials are too")
			}
		} else {
			// (a Hunt all's: from its monsters that have rewards at this rank, the first two; the others give none)
			with := m.rewarded(s)
			first := s.Bosses[0].Em
			if len(with) > 0 {
				first = with[0]
			}
			var why string
			src, why = m.cat.rewardSource(first, s.Star)
			if why != "" {
				note("rewards: %s", why)
			}
			if s.Objective == "all" && len(with) > 1 {
				k := max(1, slices.IndexFunc(with, func(em int) bool { return em != first })) // (the next other one)
				src2, _ = m.cat.rewardSource(with[k], s.Star)
			}
		}
		plain := src == nil && s.RewardFrom == 0 // (no table of the game's: the maker's own, rewards.go)
		if src == nil {
			src = tpl
		}
		link[8], link[9], link[10], link[11] = src.Link[8], src.Link[9], src.Link[10], src.Link[11]
		if plain {
			link[8], link[9], link[10], link[11] = ownRemName(id), "rem_000000", "rem_000000", "rem_000000"
		}
		if src2 != nil && src2.Link[8] != "" {
			link[9] = src2.Link[8]
		}
		link[12] = "rem_000000"
		link[13] = src.Link[13]
		if link[13] == "" || link[13] == "supp_0000000" || rankTier(src.QD) != rank || len(src.QD.Bosses()) == 0 {
			link[13] = tpl.Link[13]
		}
	}
	if arena != nil {
		link[13] = "supp_0000000" // (no supplies: the hunters bring a loadout, as in the game's Arena quests)
	}
	sub, err := m.checkSub(s)
	if err != nil {
		return nil, err
	}
	var custom []SupplyGroup // your supply box (supply.go), nil: the usual one; an Arena quest has none
	if arena == nil && s.Supply != nil {
		var err error
		if custom, err = m.checkSupply(s.Supply); err != nil {
			return nil, err
		}
	}
	capture := s.Objective == "capture" || s.Objective == "huntathon" // (supplies of their own)
	ownSupply := arena == nil && (capture || custom != nil)
	// the quest's own table from before (when its supplies are kept): the game's table it came from, and itself
	// without your changes
	var kept []byte
	if old != nil && arena == nil && (link[13] == suppName(s.ID) || link[13] == suppName(id)) {
		side := m.supplyRead(s.ID)
		from := link[13]
		link[13] = tpl.Link[13]
		if side != nil && side.Table != "" {
			link[13] = side.Table
		}
		if objectiveOf(old.QD) == s.Objective { // (a quest of another kind now: the game's supplies, made ours anew)
			if side != nil {
				kept = side.Base
			} else {
				kept, _ = entryOf(old.File, linkPath(13, from))
			}
		}
	}
	// a capture quest's own supply table: the chosen one with the capture items in the box from the start; a
	// Hunt-A-Thon's: with the Paw Pass Ticket in delivery 2; and your changes
	if arena == nil { // (a source that supplies nothing: a normal box of the rank instead)
		d := kept
		if d == nil {
			d, _ = m.ix.resource(linkPath(13, link[13]))
		}
		if d == nil || emptyBox(d) {
			if name, fb := m.fallbackSupp(s.Objective, s.Star, s.Bosses[0].Em); fb != nil {
				link[13], kept = name, nil
			}
		}
	}
	var supp []byte
	if ownSupply {
		var add [][2]int
		if s.Objective == "capture" {
			add = captureItems
		}
		ticket := s.Objective == "huntathon"
		table := link[13]
		d := kept
		var err error
		if d == nil {
			d, err = m.ix.resource(linkPath(13, table))
		}
		if err != nil {
			if capture {
				return nil, fmt.Errorf("supply table %s not found in the game's or DE's quests", table)
			}
			d, err = emptySupp(), nil
		}
		usual := d
		if capture {
			if usual, err = ownSupp(d, add, ticket); err != nil { // a full one: the game's capture quests' of the rank instead
				for _, name := range m.cat.capSupp[rank] {
					if b, e := m.ix.resource(linkPath(13, name)); e == nil {
						if usual, err = ownSupp(b, add, ticket); err == nil {
							table, d = name, b
							break
						}
					}
				}
			}
			if err != nil {
				return nil, fmt.Errorf("supply table %s: %v", table, err)
			}
		}
		supp, out.supp = usual, usual
		if custom != nil {
			if sub == nil && slices.ContainsFunc(custom, func(g SupplyGroup) bool { return g.Label == subquestDelivery && len(g.Items) > 0 }) {
				note("supply box: the delivery after the subquest is left out, as the quest has no subquest")
			}
			if sub == nil {
				custom = shownGroups(custom)
			}
			if !ticket {
				custom = noHuntDelivery(custom)
			}
			if !ticket { // (a Hunt-A-Thon's ticket: no other quest's)
				for i := range custom {
					custom[i].Items = slices.DeleteFunc(custom[i].Items, func(e SupplyItem) bool { return e.Item == pawPass })
				}
			}
			if supp, err = customSupp(usual, custom); err != nil {
				return nil, err
			}
			if ticket { // (the quest can't be cleared without it)
				if supp, err = ownSupp(supp, nil, true); err != nil {
					return nil, err
				}
			}
			b, err := json.Marshal(supplySide{Table: table, Base: d, Groups: custom})
			if err != nil {
				return nil, err
			}
			out.files[filepath.Join("loc", "arc", "quest", fmt.Sprintf("q%07d.supply", id))] = b
		}
		link[13] = suppName(id)
	} else if arena == nil {
		out.supp, _ = m.ix.resource(linkPath(13, link[13]))
	}
	if arena == nil && s.Objective != "huntathon" { // the deliveries most of the game's quests have
		for i, v := range []int{1, 1, 4, 4} {
			q.set8([]int{0x58, 0x59, 0x5e, 0x5f}[i], v)
		}
		for _, o := range []int{0x5a, 0x5c, 0x60, 0x62} {
			q.set16(o, 0)
		}
	}
	if custom != nil {
		if err := setDeliveries(q, s, groupsOf(supp)); err != nil {
			return nil, err
		}
	}
	// the subquest
	link[12] = "rem_000000"
	var so SubQuest
	s.subText = nil
	if sub != nil {
		so, link[12], s.subText = sub.SubQuest, sub.rem, sub.text
		if link[12] == ownRem {
			link[12] = ownRemName(id)
		}
	}
	if arena == nil {
		q.set8(0x29, so.Type)
		q.set16(0x2a, so.Em)
		q.set16(0x2c, so.Count)
		q.set32(0x3d, so.Money)
		q.set32(0x49, so.Points)
		q.set32(0x51, so.HRP)
	}
	if keep && oldLink[14] != "" {
		link[14] = oldLink[14]
	} else if v := m.cat.plus[s.Stage]; len(v) > 0 {
		link[14] = mostCommon(v, nil)
	} else {
		link[14] = "0000"
	}
	for k := 8; k < 13; k++ {
		if link[k] == ownRemName(id) {
			d, err := m.plainTable(tpl)
			if err != nil {
				return nil, err
			}
			ownSets[linkPath(k, link[k])] = d
		}
	}
	if s.campID != 0 { // (a campaign's quest: no Hyper material before its rank, hyperloot.go)
		made, held, err := m.holdHyper(id, gameStar(s.Star), &link, func(p string) ([]byte, error) {
			if d := ownSets[p]; d != nil {
				return d, nil
			}
			if old != nil {
				if d, err := entryOf(old.File, p); err == nil {
					return d, nil
				}
			}
			return m.ix.resource(p)
		}, tpl)
		if err != nil {
			return nil, err
		}
		maps.Copy(ownSets, made)
		if held {
			note("rewards: Hyper materials that the game only gives at a later rank are left out")
		}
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
		if k == 13 && supp != nil {
			d = supp
		}
		if d == nil && ownSets[p] != nil {
			d = ownSets[p]
		}
		if d == nil && old != nil {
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
	if s.Surprise { // the archive the other hunters get online: ? icons, the objective without the monsters' names
		sq := q.Clone()
		for k := 0; k < 5; k++ {
			if sq.u8(0xd6+k) != 0 {
				sq.set8(0xd6+k, surpriseIcon)
			}
		}
		hidden, err := m.hiddenTexts(gmds, s, id)
		if err != nil {
			return nil, err
		}
		sents := append([]ArcEntry(nil), ents...)
		for i := range sents {
			switch sents[i].Type {
			case typeQD:
				sents[i].Data = sq.Bytes()
			case typeGMD:
				sents[i].Data = hidden[sents[i].Path[strings.LastIndex(sents[i].Path, "_")+1:]]
			}
		}
		sarc, err := buildArc(sents)
		if err != nil {
			return nil, err
		}
		out.files[filepath.Join("loc", "arc", "quest", "q"+sid+".sur")] = sarc
		for _, l := range langs { // (the texts the plugin puts in the quest's data message: its other copy online)
			out.files[hiddenGMD(l, sid)] = hidden[l]
		}
		if n := packedSize(sarc); 8+n > 0x1c00 {
			note("its hidden version is %d bytes packed, %d too many to share online: shorten its texts", n, 8+n-0x1c00)
		}
	}
	serial := newSerial() // a new or edited quest: its clear mark starts over
	if serial != 0 {      // 'CQID' + serial (all the plugin reads), then the maker's tier: 'CQT1' + u32 (117 Musou, else 0)
		b := make([]byte, 16)
		copy(b, "CQID")
		binary.LittleEndian.PutUint32(b[4:], serial)
		copy(b[8:], "CQT1")
		if s.Star == musouStar {
			binary.LittleEndian.PutUint32(b[12:], musouStar)
		}
		out.files[filepath.Join("loc", "arc", "quest", "q"+sid+".cqid")] = b
	}
	if arena != nil {
		out.files[filepath.Join("loc", "arc", "quest", "q"+sid+".ace")] = aceFile(id, s.Loadout)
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
	var obj, hatObj, hatFail map[string]string
	if s.Objective == "huntathon" {
		hatObj, hatFail = m.huntathonText(s)
	} else {
		obj = m.objectiveText(s)
	}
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
		switch {
		case hatObj != nil: // (a Hunt-A-Thon's: its kills in it, made anew each time)
			t[4] = hatObj[l]
		case sameObjective && oldTxt != nil:
			t[4] = pick(oldTxt, 4)
		default:
			t[4] = obj[l]
		}
		switch {
		case hatFail != nil:
			t[5] = hatFail[l]
		case oldTxt != nil && objectiveOf(old.QD) != "huntathon":
			t[5] = pick(oldTxt, 5)
		default: // (a Hunt-A-Thon no more: the template's)
			t[5] = pick(tplTxt, 5)
		}
		t[6] = pick(none, 6)
		if s.subText != nil {
			t[6] = crlf(uncrlf(s.subText[l]))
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
	case "capture": // the game's own line for a capture quest (another monster's, the name changed, when none)
		want = func(q *QD) bool { return q.Type() == 2 && singleTarget(q) && q.Obj1() == 2 && q.u8(0x1e) == 0 }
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
	verb := map[string]string{"hunt": "Hunt", "all": "Hunt all large monsters", "capture": "Capture"}[s.Objective]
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

// a Hunt-A-Thon's objective and failure lines in every language: the game's own Hunt-a-thon's (the lowest ID
// first: Gendrome's 407), its monster's name and its kill count changed to this quest's. A language whose failure line
// doesn't name the game's monster as the names table does (another form of the name) takes the next quest's, else
// the English one.
func (m *Maker) huntathonText(s *Spec) (map[string]string, map[string]string) {
	em := s.Bosses[0].Em
	n := strconv.Itoa(s.Kills)
	var cands []*QuestRec
	for _, r := range m.ix.Quests {
		if r.Src == "game" && objectiveOf(r.QD) == "huntathon" {
			cands = append(cands, r)
		}
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].QD.ID() < cands[j].QD.ID() })
	obj, fail := map[string]string{}, map[string]string{}
	for _, r := range cands {
		q := r.QD
		from, tn := q.Target2(), strconv.Itoa(huntathonKills(q))
		t, _, err := questTexts(r.File, q.ID())
		if err != nil {
			continue
		}
		for _, l := range langs {
			v := t[l]
			if obj[l] != "" || len(v) < 6 || !validText(v[4]) || !validText(v[5]) || !hasNumber(v[4], tn) {
				continue
			}
			fn, nn := m.names.monster(from, l), m.names.monster(em, l)
			if fn == "" || nn == "" || l != "chT" && l != "chS" && !strings.Contains(v[5], fn) {
				continue
			}
			a, b := strings.ReplaceAll(v[4], fn, nn), strings.ReplaceAll(v[5], fn, nn)
			obj[l], fail[l] = replaceNumber(a, tn, n), replaceNumber(b, tn, n)
		}
	}
	for _, l := range langs {
		if obj[l] == "" {
			if obj["eng"] != "" {
				obj[l], fail[l] = obj["eng"], fail["eng"]
			} else {
				obj[l] = "Hunt " + n + " before time expires\r\nor deliver a Paw Pass Ticket"
				fail[l] = "Reward hits 0, or time expires\r\nbefore hunting " + n + " " + m.names.monster(em, "eng")
			}
		}
	}
	return obj, fail
}

func numberRe(n string) *regexp.Regexp {
	return regexp.MustCompile(`(^|[^0-9])` + regexp.QuoteMeta(n) + `([^0-9]|$)`)
}
func hasNumber(s, n string) bool { return numberRe(n).MatchString(s) }
func replaceNumber(s, from, to string) string {
	return numberRe(from).ReplaceAllString(s, "${1}"+to+"${2}")
}

// the icon the game's own quests show for Fatalis, Crimson / White Fatalis and Alatreon: a question mark
const surpriseIcon = 42

// the words before a monster's name in the game's objective lines ("Hunt a Rathalos", "Chasser 1 Rathalos", "Erjage
// einen Rathalos.", "狩獵1頭火龍"): they go with the name, longest first
var nameArticles = map[string][]string{
	"eng": {"an", "a", "the", "1"},
	"fre": {"une", "un", "les", "le", "la", "1"},
	"ger": {"einen", "eine", "ein", "den", "die", "das", "1"},
	"ita": {"una", "uno", "un", "il", "lo", "la", "1"},
	"spa": {"a una", "a un", "una", "un", "al", "el", "la", "1"},
	"chT": {"1頭", "1隻", "一頭", "一隻"},
	"chS": {"1头", "1只", "一头", "一只"},
}

// a line without the monster's name (and the article or count of one before it): "Hunt a Rathalos" -> "Hunt",
// "Hunt 2 before ... hunting 2 Gendrome" keeps its count
func stripName(line, name, lang string) string {
	if name == "" {
		return line
	}
	cjk := lang == "chT" || lang == "chS"
	for k := 0; k < 5; k++ {
		i := strings.Index(line, name)
		if i < 0 {
			break
		}
		pre, post := strings.TrimRight(line[:i], " "), strings.TrimLeft(line[i+len(name):], " ")
		for _, a := range nameArticles[lang] {
			if pre == a {
				pre = ""
				break
			}
			if cjk && strings.HasSuffix(pre, a) || !cjk && strings.HasSuffix(pre, " "+a) {
				pre = strings.TrimRight(strings.TrimSuffix(pre, a), " ")
				break
			}
		}
		sep := ""
		if !cjk && pre != "" && post != "" && !strings.ContainsAny(post[:1], "\r\n.,;:!?)") {
			sep = " "
		}
		line = pre + sep + post
	}
	return line
}

// the quest's texts for the other hunters online (a Surprise quest): its objective without the monster, the rest as
// it is. A one-target objective keeps the game's own verb ("Hunt", "Chasser", "Erjage.", "狩獵"); a Hunt-A-Thon's
// lines lose the name the maker put in them (their kill count stays); "Hunt all large monsters" names none.
func (m *Maker) hiddenTexts(gmds map[string][]byte, s *Spec, id int) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, l := range langs {
		strs, err := gmdStrings(gmds[l])
		if err != nil || len(strs) < 7 {
			return nil, fmt.Errorf("the %s text could not be read back", l)
		}
		switch s.Objective {
		case "all":
		case "huntathon":
			for _, i := range []int{4, 5} {
				for _, b := range s.Bosses {
					strs[i] = stripName(strs[i], m.names.monster(b.Em, l), l)
					strs[i] = stripName(strs[i], m.names.monster(b.Em, "eng"), l)
				}
			}
		default:
			strs[4] = verbOnly(strs[4], l)
		}
		if s.Sub != nil && (s.Sub.Type == subHunt || s.Sub.Type == subWound) {
			strs[6] = verbOnly(strs[6], l)
		}
		out[l] = gmdBuild(fmt.Sprintf("questData_%07d", id), strs, gmdUnk(gmds[l]))
	}
	return out, nil
}

// the verb of a one-target objective or subquest line: its first word ("Hunt a Rathalos" -> "Hunt"; German keeps the
// line's full stop: "Erjage einen Rathalos." -> "Erjage."), in Chinese its first two characters ("狩獵1頭火龍" ->
// "狩獵"). The game's German subquest lines have no full stop and end in the verb ("Rathian-Schwanz abtrennen").
func verbOnly(line, lang string) string {
	if lang == "chT" || lang == "chS" {
		if r := []rune(strings.TrimSpace(line)); len(r) > 2 {
			return string(r[:2])
		}
		return line
	}
	w := strings.Fields(line)
	if len(w) < 2 {
		return line
	}
	if lang == "ger" && !strings.HasSuffix(strings.TrimSpace(line), ".") {
		r := []rune(strings.TrimRight(w[len(w)-1], ",;:"))
		r[0] = unicode.ToUpper(r[0])
		return string(r)
	}
	v := strings.TrimRight(w[0], ",;:")
	if strings.HasSuffix(strings.TrimSpace(line), ".") && !strings.HasSuffix(v, ".") {
		v += "."
	}
	return v
}

func (m *Maker) save(s *Spec) (*built, error) {
	m.tidyTexts(s)
	b, err := m.build(s)
	if err != nil {
		return nil, err
	}
	if err := m.writeBuilt(s, b); err != nil {
		return nil, err
	}
	if s.ID != 0 && s.ID != b.id && m.ix.rec(s.ID) != nil { // moved to the other ID range
		m.delete(s.ID)
	}
	m.ix.rescanMine(m.in)
	return b, nil
}

// a quest's texts as they are saved: trimmed, a new or changed description wrapped to the board's width
func (m *Maker) tidyTexts(s *Spec) {
	s.Title, s.Client = strings.TrimSpace(s.Title), strings.TrimSpace(s.Client)
	s.Description = strings.TrimRight(strings.ReplaceAll(s.Description, "\r\n", "\n"), " \n")
	keep := false // the quest's own description, unchanged: as it is
	if old := m.ix.rec(s.ID); s.ID != 0 && old != nil {
		if t, _, err := questTexts(old.File, s.ID); err == nil && t["eng"] != nil && uncrlf(t["eng"][2]) == s.Description {
			keep = true
		}
	}
	if !keep {
		s.Description = wrapText(s.Description, descWidth)
	}
}

// a built quest's files into the mod folder (and those it no longer has, gone)
func (m *Maker) writeBuilt(s *Spec, b *built) error {
	for _, f := range append([]string{m.realPath(b.id), m.surKeepPath(b.id)}, m.secretFiles(b.id)...) { // (saved anew:
		// no hidden copy of the old one; a Surprise campaign's quest gets a new one from showRank)
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	for rel, data := range b.files {
		p := filepath.Join(m.root(b.id), rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := writeFileAtomic(p, data); err != nil {
			return err
		}
	}
	if !s.Surprise { // (a Surprise quest no more: its hidden version goes)
		for _, f := range append([]string{m.surprisePath(b.id)}, m.hiddenGMDPaths(b.id)...) {
			if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	if _, ok := b.files[filepath.Join("loc", "arc", "quest", fmt.Sprintf("q%07d.supply", b.id))]; !ok { // (the usual box now)
		if err := os.Remove(m.supplyPath(b.id)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// a capture quest's supply table: quest\supp\supp_<its ID>
func suppName(id int) string { return fmt.Sprintf("supp_%07d", id) }

// the capture items the game's capture quests supply (their box at the start in Low Rank, a delivery above it)
var captureItems = [][2]int{{0x6b9, 1}, {0x49, 3}, {0x83, 4}} // EZ Shock Trap, Tranq Bomb, Tranq S

// the Paw Pass Ticket (item 0x6c6): a Hunt-a-thon's delivery 2 brings one (the game's 407, 411...; 11349 four)
const pawPass = 0x6c6

// a supply table (float 1.0, u32 1, 40 x {u16 item, u8 count, u8 mark}: the box at the start, then from each entry
// marked with a delivery's label (questData +0x58) that delivery's items; the game's tables put a delivery's mark
// anywhere but the last one's at entry 32) made a quest's own: `add` in the box at the start (a capture quest's
// capture items), and with `ticket` a Paw Pass Ticket in delivery 2 (into its block, else a block of its own before
// the others). The deliveries move down over their empty entries, the one from entry 32 kept there when the rest
// fits before it.
func ownSupp(b []byte, add [][2]int, ticket bool) ([]byte, error) {
	const n = 40
	if len(b) != 8+4*n {
		return nil, fmt.Errorf("%d bytes, not %d", len(b), 8+4*n)
	}
	type ent struct{ item, count, mark, at int }
	es := make([]ent, n)
	first := n
	for i := range es {
		o := 8 + 4*i
		es[i] = ent{int(binary.LittleEndian.Uint16(b[o:])), int(b[o+2]), int(b[o+3]), i}
		if es[i].mark != 0 && first == n {
			first = i
		}
	}
	var box []ent
	for _, e := range es[:first] {
		if e.item != 0 && !(ticket && e.item == pawPass) { // (a Hunt-A-Thon's ticket only in delivery 2: the
			box = append(box, e) // game's tour tables have one in the box, which would clear the quest at once)
		}
	}
	for _, c := range add {
		found := false
		for i := range box {
			if box[i].item == c[0] {
				box[i].count, found = max(box[i].count, c[1]), true
			}
		}
		if !found {
			box = append(box, ent{c[0], c[1], 0, -1})
		}
	}
	var rest []ent // the deliveries without their empty entries (a mark stays)
	for _, e := range es[first:] {
		if e.item != 0 || e.mark != 0 {
			rest = append(rest, e)
		}
	}
	if ticket { // no ticket in another delivery (an entry that starts one keeps its mark)
		in2 := false
		for i := range rest {
			if rest[i].mark != 0 {
				in2 = rest[i].mark == 2
			}
			if rest[i].item == pawPass && !in2 {
				rest[i].item, rest[i].count = 0, 0
			}
		}
		var kept []ent
		for _, e := range rest {
			if e.item != 0 || e.mark != 0 {
				kept = append(kept, e)
			}
		}
		rest = kept
	}
	if ticket {
		blk := -1 // delivery 2's block: from its mark to the next one
		for i, e := range rest {
			if e.mark == 2 {
				blk = i
				break
			}
		}
		have := false
		for i := blk; blk >= 0 && i < len(rest) && (i == blk || rest[i].mark == 0); i++ {
			have = have || rest[i].item == pawPass
		}
		switch {
		case have:
		case blk >= 0:
			rest = append(rest[:blk+1], append([]ent{{pawPass, 1, 0, -1}}, rest[blk+1:]...)...)
		default:
			rest = append([]ent{{pawPass, 1, 2, -1}}, rest...)
		}
	}
	out := append([]ent(nil), box...)
	pin := -1 // the entry of rest that was at 32, the last delivery's place in the game's tables
	for i, e := range rest {
		if e.at == 32 && e.mark != 0 {
			pin = i
		}
	}
	if pin >= 0 && len(box)+pin <= 32 && 32+len(rest)-pin <= n {
		out = append(out, rest[:pin]...)
		out = append(out, make([]ent, 32-len(out))...)
		out = append(out, rest[pin:]...)
	} else if len(out)+len(rest) <= n {
		out = append(out, rest...)
	} else if ticket {
		return nil, errors.New("no room for the Paw Pass Ticket")
	} else {
		return nil, errors.New("no room for the capture items")
	}
	out = append(out, make([]ent, n-len(out))...)
	nb := append([]byte(nil), b[:8]...)
	for _, e := range out {
		nb = binary.LittleEndian.AppendUint16(nb, uint16(e.item))
		nb = append(nb, byte(e.count), byte(e.mark))
	}
	return nb, nil
}
