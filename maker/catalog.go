package main

// What the maker knows from the game's and DE's quests: the large monsters and the maps they appear on, the stats,
// money and rewards real quests give each monster at each star, and the resources to build a quest from.

import (
	"fmt"
	"math"
	"sort"
)

type MonInfo struct {
	Em       int    `json:"em"`
	Name     string `json:"name"`
	DE       bool   `json:"de"`
	Stages   []int  `json:"stages"`  // maps it appears on in the game's / DE's quests
	Ranks    []int  `json:"ranks"`   // rank tiers (1, 3, 5) of those quests
	Targets  int    `json:"targets"` // quests where it is the target
	Icon     int    `json:"icon"`
	HyperOK  bool   `json:"hyperOK"`            // the game has it Hyper
	FrenzyOK bool   `json:"frenzyOK"`           // DE has its Frenzy
	Frenzy61 bool   `json:"frenzy61,omitempty"` // only from DE 6.1
	Deviant  bool   `json:"deviant"`
	BaseHP   int    `json:"baseHP,omitempty"`    // hpbase.go
	Fixed    int    `json:"fixed,omitempty"`     // the only map it works on (fixedStage)
	OwnMap   int    `json:"ownMap,omitempty"`    // the map random quests put it on (randomStage)
	Mod      string `json:"mod,omitempty"`       // another mod's monster: that mod's folder (mods.go)
	Extra    int    `json:"extra,omitempty"`     // places its second body takes
	AtStart  bool   `json:"atStart,omitempty"`   // must be there from the start
	Stays    bool   `json:"stays,omitempty"`     // its body never disappears
	NoCap    bool   `json:"noCapture,omitempty"` // the game never captures it (only Slay quests)
}

type StageInfo struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Quests int    `json:"quests"`
	// start areas (areas.go): the map's areas with a spawn point, per monster its usual one and its own ones
	Areas []int         `json:"areas"`
	Usual map[int]int   `json:"usual"`
	Own   map[int][]int `json:"own"`
}

type starData struct {
	bosses             []Boss
	fee, reward, hrp   []int
	acadRatio          []float64
	entry, start, mins []int
	zako               [][3]int
	tail               [][15]byte // +0x55..0x63
	gather             [][3]int   // +0x2E..0x30
}

type rewardSrc struct {
	rec  *QuestRec
	star int
}

type Catalog struct {
	mods     map[int]*modInfo
	ix       *Index
	names    *Names
	Monsters map[int]*MonInfo
	Stages   []StageInfo
	single   map[int]*starData        // Hub star -> single-target quests
	multi    map[int]*starData        // Hub star -> multi-monster quests
	perMon   map[[2]int][]Boss        // (em, star) -> target records of Hub single-target quests
	permit   map[[2]int][]int         // (Deviant, Special Permit level as a star) -> its attack rows
	rewards  map[[2]int][]rewardSrc   // (em, rank tier) -> quests with that target
	sets     map[int]map[int][]string // stage -> em -> setEmMain names (game quests)
	setsAny  map[int][]string         // stage -> every setEmMain name used there
	setPt    map[string]setPoint      // setEmMain name -> its area and state (areas.go)
	esl      map[[2]int][]*QuestRec   // (stage, rank tier) -> game quests with small monsters there
	plus     map[int][]string         // stage -> questPlus numbers
	standin  map[int]int              // DE em -> the GU monster its quests' boss record holds
	icons    map[[2]int]map[int]int   // (em, aura) -> icon -> count
	multiQ   []multiRec               // the Hub's multi-monster quests
	subOf    map[int]int              // em -> the boss subtype the game's quests give it most
	nando    [][8]float32
	sizes    map[int][6]float32 // em_size_scale_data by registry index
	capSupp  map[int][]string   // rank tier -> the supply tables of the game's capture quests
	huntN    map[int]int        // em -> the game's / DE's regular one-target quests of type Hunt (0)
	slayN    map[int]int        //        and of type Slay (1); a monster with Slay quests only cannot be captured
}

type multiRec struct {
	star, n          int
	fee, reward, hrp int
	hp               []int
}

// the EX tier: the Special Permits' EX level (star 116), above G4; balanced like the game's EX Deviant quests
const exStar = 116

// a Special Permit EX quest of the game (board 11): the reference for the EX tier
func exPermit(q *QD) bool { return q.Star() == exStar && q.u8(0x11) == 11 }

// the Musou tier, the maker's own above EX: an EX quest (the game's star 116: its board, its EX title colour) whose
// monsters' HP and attack rows are balanced at the table's last (140), and with the largest size of a gold crown by
// default. The maker's code for it is 117: saved as 116, the tier kept in the quest's .cqid file (maker.savedTier).
const musouStar = 117

// the star the game gets
func gameStar(star int) int {
	if star == musouStar {
		return exStar
	}
	return star
}

// (maker 1.5 test 8, before the tier was saved: a quest of the game's star 116 whose every monster has the HP and attack
// rows at the last was a Musou one)
func musouQuest(q *QD) bool {
	bs := q.Bosses()
	if q.Star() != exStar || len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if b.HP != maxRow || b.Atk != maxRow {
			return false
		}
	}
	return true
}

// the star the maker shows: Musou for such an EX quest
func shownStar(q *QD) int {
	if musouQuest(q) {
		return musouStar
	}
	return q.Star()
}

// a size that is always a gold crown: the monster's largest in the game's quests (em_size_scale_data's quest
// maximum, at or above its gold crown: 125 % for most, 110 % for Deviants), a DE monster's from the monster it
// stands in for (else 125 %); 100 for a monster that has no crowns (Akantor, Ukanlos, Alatreon, Amatsu...)
func (c *Catalog) goldSize(em int) int {
	if c.mods[em] != nil {
		return 100 // (no crowns known)
	}
	idx, ok := emRegistry[em]
	if !ok {
		if s, ok2 := c.standin[em]; ok2 {
			idx, ok = emRegistry[s]
		}
	}
	if !ok {
		return 125
	}
	r, ok := c.sizes[idx]
	if !ok || r[3] <= 0 || r[5] < r[3] {
		return 100
	}
	return int(math.Round(float64(r[5]) * 100))
}

// a monster of one size only: no crowns in em_size_scale_data (Fatalis, Akantor, Amatsu...). The game's quests give it
// no size table; a table would roll it a random size.
func (c *Catalog) oneSize(em int) bool {
	if c.mods[em] != nil {
		return false // (its own quests' size and table)
	}
	idx, ok := emRegistry[em]
	if !ok {
		var s int
		if s, ok = c.standin[em]; ok {
			idx, ok = emRegistry[s]
		}
	}
	if !ok {
		return false
	}
	r, ok := c.sizes[idx]
	return ok && (r[3] <= 0 || r[5] < r[3])
}

func rankOfStar(star int) int {
	switch {
	case star >= 11:
		return 5
	case star >= 4:
		return 3
	}
	return 1
}

func hasBoss(q *QD, em int) bool {
	for k := 0; k < 5; k++ {
		if q.Boss(k).Em == em {
			return true
		}
	}
	return false
}

func singleTarget(q *QD) bool {
	return (q.Type() == 0 || q.Type() == 1 || q.Type() == 2) && (q.Obj1() == 1 || q.Obj1() == 2) && q.Count1() == 1 &&
		q.ClearType() == 0 && q.Target1() != 0
}

func multiAll(q *QD) bool { return q.Type() == 5 && q.Obj1() == 3 }

// a monster the game's quests only ever slay (elder dragons, Kirin...: they cannot be captured). Hunt and Slay quests
// share the objective (hunt 1 target): the type is the board's word for it, so a hunt of such a monster is a Slay
// quest, as the game makes it
func (c *Catalog) slayOnly(em int) bool { return c.slayN[em] > 0 && c.huntN[em] == 0 }

// The faint limit the game sets at quest start (main 0x3abc00): the penalty is reward / faints, and the limit is the
// number of penalties the reward holds, faints + 1 when reward / penalty leaves a remainder (its own quests' rewards
// never do). faintReward: the reward rounded to a multiple of 100 z per faint, so the limit is the faints chosen.
func faintsOf(reward, carts int) int {
	if carts < 1 {
		return 0
	}
	pen := reward / carts
	if pen < 1 {
		return 0
	}
	if reward%pen != 0 {
		return carts + 1
	}
	return carts
}

func faintReward(reward, carts int) int {
	if carts < 1 {
		return reward
	}
	unit := 100 * carts
	if reward < unit {
		return unit
	}
	return (reward + unit/2) / unit * unit
}

// the boss record of the target: the slot with the target's ID, else (a DE monster's quest: a GU stand-in) slot 0
func targetBoss(q *QD) (Boss, bool) {
	for k := 0; k < 5; k++ {
		if b := q.Boss(k); b.Em != 0 && b.Em == q.Target1() {
			return b, true
		}
	}
	b := q.Boss(0)
	return b, b.Em != 0
}

func buildCatalog(ix *Index, names *Names) *Catalog {
	c := &Catalog{ix: ix, names: names, Monsters: map[int]*MonInfo{}, single: map[int]*starData{},
		multi: map[int]*starData{}, perMon: map[[2]int][]Boss{}, permit: map[[2]int][]int{}, rewards: map[[2]int][]rewardSrc{},
		sets: map[int]map[int][]string{}, setsAny: map[int][]string{}, esl: map[[2]int][]*QuestRec{},
		plus: map[int][]string{}, standin: map[int]int{}, icons: map[[2]int]map[int]int{}, nando: names.Nando,
		sizes: names.Sizes,
		huntN: map[int]int{}, slayN: map[int]int{}, capSupp: map[int][]string{}}
	stageCount := map[int]int{}
	monStages := map[int]map[int]bool{}
	monRanks := map[int]map[int]bool{}
	hyper := map[int]bool{}
	subCount := map[int]map[int]int{}
	addStage := func(em, st, rank int) {
		if monStages[em] == nil {
			monStages[em], monRanks[em] = map[int]bool{}, map[int]bool{}
		}
		monStages[em][st] = true
		if rank == 1 || rank == 3 || rank == 5 {
			monRanks[em][rank] = true
		}
	}
	// the Special Permits' attack rows: each Deviant's quests of each level (autoBoss)
	for _, r := range c.ix.Quests {
		if q := r.QD; r.Src == "game" && q.Star() > 100 && q.Star() < exStar {
			for _, x := range q.Bosses() {
				if x.Em>>8 == 4 {
					key := [2]int{x.Em, q.Star()}
					c.permit[key] = append(c.permit[key], x.Atk)
				}
			}
		}
	}
	for _, r := range ix.Quests {
		q := r.QD
		st := q.Stage()
		if st == 0 {
			continue
		}
		stageCount[st]++
		game := r.Src == "game"
		if game {
			for k := 0; k < 5; k++ {
				b := q.Boss(k)
				if b.Em == 0 {
					continue
				}
				addStage(b.Em, st, rankTier(q))
				if subCount[b.Em] == nil {
					subCount[b.Em] = map[int]int{}
				}
				subCount[b.Em][b.Sub]++
				if b.Aura != 0 {
					hyper[b.Em] = true
				}
				if c.sets[st] == nil {
					c.sets[st] = map[int][]string{}
				}
				if n := r.Link[k]; n != "" && n != "b_m00em000_00" {
					c.sets[st][b.Em] = append(c.sets[st][b.Em], n)
					c.setsAny[st] = append(c.setsAny[st], n)
				}
			}
			if n := r.Link[5]; n != "" && n != "z_m00d_000" && (q.Type() <= 2) {
				key := [2]int{st, rankTier(q)}
				c.esl[key] = append(c.esl[key], r)
			}
			if singleTarget(q) {
				c.plus[st] = append(c.plus[st], r.Link[14])
			}
			if q.Type() == 2 && singleTarget(q) && q.Obj1() == 2 && r.Link[13] != "" {
				c.capSupp[rankTier(q)] = append(c.capSupp[rankTier(q)], r.Link[13])
			}
		}
		// targets: rewards (any quest), DE monsters' maps and stand-ins
		if singleTarget(q) {
			t := q.Target1()
			if q.Obj1() == 1 && q.u8(0x18) == 0 && q.ID() < 1000000 { // regular quests: no arena gear, no events
				switch q.Type() {
				case 0:
					c.huntN[t]++
				case 1:
					c.slayN[t]++
				}
			}
			if _, isDE := names.DE[t]; isDE || game {
				key := [2]int{t, rankTier(q)}
				c.rewards[key] = append(c.rewards[key], rewardSrc{r, q.Star()})
			}
			if _, isDE := names.DE[t]; isDE && deAliasQuests[q.ID()] { // a DE map: its rank and stand-in only
				if monStages[t] == nil {
					monStages[t], monRanks[t] = map[int]bool{}, map[int]bool{}
				}
				monRanks[t][rankTier(q)] = true
				if tail, ok := deTail[t]; ok && fixedStage[t] == st { // Dalamadur: its stage and spawns, head and tail
					addStage(t, st, rankTier(q))
					if c.sets[st] == nil {
						c.sets[st] = map[int][]string{}
					}
					c.sets[st][t] = append(c.sets[st][t], r.Link[0])
					c.sets[st][tail] = append(c.sets[st][tail], r.Link[1])
				}
				if b, ok := targetBoss(q); ok {
					if _, seen := c.standin[t]; !seen {
						c.standin[t] = b.Em
					}
				}
			}
			if _, isDE := names.DE[t]; isDE && !deAliasQuests[q.ID()] {
				addStage(t, st, rankTier(q))
				for k := 0; k < 5; k++ { // its spawn: the slot of the target (or of the GU monster standing in)
					if b := q.Boss(k); b.Em == t || k == 0 && q.Boss(0).Em != 0 && !hasBoss(q, t) {
						if n := r.Link[k]; n != "" && n != "b_m00em000_00" {
							if c.sets[st] == nil {
								c.sets[st] = map[int][]string{}
							}
							c.sets[st][t] = append(c.sets[st][t], n)
						}
						break
					}
				}
				if b, ok := targetBoss(q); ok {
					c.standin[t] = b.Em
				}
			}
			// its board icon: the quest's first, when the target is the first boss (a DE monster: its stand-in is)
			if b, ok := targetBoss(q); ok {
				if ic := q.Icons()[0]; ic != 0 && (q.Boss(0).Em == t || names.DE[t] != nil) {
					key := [2]int{t, b.Aura}
					if c.icons[key] == nil {
						c.icons[key] = map[int]int{}
					}
					c.icons[key][ic]++
				}
			}
		}
		if !hub10(q) && !(game && exPermit(q)) {
			continue
		}
		var sd *starData
		if singleTarget(q) && (q.Type() == 0 || q.Type() == 1) {
			b, ok := targetBoss(q)
			if !ok {
				continue
			}
			sd = c.single[q.Star()]
			if sd == nil {
				sd = &starData{}
				c.single[q.Star()] = sd
			}
			sd.bosses = append(sd.bosses, b)
			key := [2]int{q.Target1(), q.Star()}
			if game || names.DE[q.Target1()] != nil {
				c.perMon[key] = append(c.perMon[key], b)
			}
		} else if multiAll(q) {
			if !game {
				continue
			}
			sd = c.multi[q.Star()]
			if sd == nil {
				sd = &starData{}
				c.multi[q.Star()] = sd
			}
			sd.bosses = append(sd.bosses, q.Bosses()...)
			mr := multiRec{star: q.Star(), n: len(q.Bosses()), fee: q.Fee(), reward: q.Reward(), hrp: q.HRP()}
			for _, b := range q.Bosses() {
				mr.hp = append(mr.hp, b.HP)
			}
			c.multiQ = append(c.multiQ, mr)
		} else {
			continue
		}
		sd.fee = append(sd.fee, q.Fee())
		sd.reward = append(sd.reward, q.Reward())
		sd.hrp = append(sd.hrp, q.HRP())
		if q.Reward() > 0 {
			sd.acadRatio = append(sd.acadRatio, float64(q.Academy())/float64(q.Reward()))
		}
		sd.entry = append(sd.entry, q.u8(0x1a))
		sd.start = append(sd.start, q.u8(0x15))
		sd.mins = append(sd.mins, q.u8(0x16))
		sd.zako = append(sd.zako, [3]int{q.u8(0xa5), q.u8(0xa6), q.u8(0xa7)})
		sd.gather = append(sd.gather, [3]int{q.u8(0x2e), q.u8(0x2f), q.u8(0x30)})
	}
	c.subOf = map[int]int{}
	for em, cnt := range subCount {
		best, n := 0, -1
		for v, k := range cnt {
			if k > n || k == n && v < best {
				best, n = v, k
			}
		}
		c.subOf[em] = best
	}
	// the monsters: every large monster of the game's quests, and DE's monsters that are targets of DE's quests
	for em, sts := range monStages {
		if em&0x1000 != 0 { // a small monster
			continue
		}
		m := &MonInfo{Em: em, Stages: sortedKeys(sts), Ranks: sortedKeys(monRanks[em]), HyperOK: hyper[em], FrenzyOK: c.frenzyOK(em),
			Deviant: em>>8 == 4, Fixed: fixedStage[em], OwnMap: randomStage[em], NoCap: c.slayOnly(em), Stays: gameBodyStays[em]}
		m.Frenzy61 = m.FrenzyOK && frenzySince61[em]
		if _, ok := names.DE[em]; ok {
			if deExcluded[em] {
				continue
			}
			m.DE = true
		} else if _, ok := emRegistry[em]; !ok {
			continue
		}
		m.Name = names.monster(em, "eng")
		if m.Name == "" {
			continue
		}
		for _, rs := range c.rewards {
			for _, s := range rs {
				if s.rec.QD.Target1() == em {
					m.Targets++
				}
			}
		}
		m.Icon = c.icon(em, 0)
		c.Monsters[em] = m
	}
	c.addMods(stageCount)
	for st, n := range stageCount {
		name := names.stage(st, "eng")
		if name == "" {
			continue
		}
		c.Stages = append(c.Stages, StageInfo{ID: st, Name: name, Quests: n})
	}
	sort.Slice(c.Stages, func(i, j int) bool { return stageOrder(c.Stages[i].ID) < stageOrder(c.Stages[j].ID) })
	c.readSets()
	c.fillStageAreas()
	return c
}

// maps in the game's own order (day, then its night version)
func stageOrder(st int) int {
	if st > 100 {
		return (st-100)*2 + 1
	}
	if st <= 4 {
		return st * 2
	}
	return st + 100
}

// a monster's quest icon: the one its single-monster quests show (by aura: 1 = Hyper), else the game's table
func (c *Catalog) icon(em, aura int) int {
	if c.mods[em] != nil {
		if ic, ok := modStandIcon[em]; ok {
			return ic
		}
		return modIcon
	}
	best, n := 0, 0
	for ic, k := range c.icons[[2]int{em, aura}] {
		if k > n || k == n && ic < best {
			best, n = ic, k
		}
	}
	if best != 0 {
		return best
	}
	if aura != 0 {
		return c.icon(em, 0)
	}
	if idx, ok := emRegistry[em]; ok && idx < len(emIcon) {
		return emIcon[idx] + 1
	}
	if s, ok := c.standin[em]; ok {
		return c.icon(s, 0)
	}
	return 0
}

func median(v []int) int {
	if len(v) == 0 {
		return 0
	}
	s := append([]int(nil), v...)
	sort.Ints(s)
	return s[len(s)/2]
}

func mode(v []int) int {
	cnt := map[int]int{}
	best, n := 0, -1
	for _, x := range v {
		cnt[x]++
	}
	for x, k := range cnt {
		if k > n || k == n && x < best {
			best, n = x, k
		}
	}
	return best
}

func modeBoss(bs []Boss) Boss {
	col := func(f func(Boss) int) []int {
		out := make([]int, len(bs))
		for i, b := range bs {
			out[i] = f(b)
		}
		return out
	}
	return Boss{
		Sub:     mode(col(func(b Boss) int { return b.Sub })),
		Restore: mode(col(func(b Boss) int { return b.Restore })),
		HP:      median(col(func(b Boss) int { return b.HP })),
		Atk:     median(col(func(b Boss) int { return b.Atk })),
		Oth:     median(col(func(b Boss) int { return b.Oth })),
		Diff:    mode(col(func(b Boss) int { return b.Diff })),
		Size:    100,
		SizeTbl: mode(col(func(b Boss) int { return b.SizeTbl })),
		Stam:    mode(col(func(b Boss) int { return b.Stam })),
	}
}

// every Deviant's attack rows at a Special Permit level
func (c *Catalog) permitLevel(level int) []int {
	var out []int
	for k, v := range c.permit { // (in any order: the median is taken)
		if k[1] == level {
			out = append(out, v...)
		}
	}
	return out
}

// the nearest star with data, in the same rank
func nearestStar[T any](m map[int]T, star int) (T, int, bool) {
	var zero T
	best, bd := 0, 99
	for s := range m {
		if rankOfStar(s) != rankOfStar(star) {
			continue
		}
		d := s - star
		if d < 0 {
			d = -d
		}
		if d < bd || d == bd && s > best {
			best, bd = s, d
		}
	}
	if bd == 99 {
		return zero, 0, false
	}
	return m[best], best, true
}

// Monsters far tougher than the rest: the most HP the recommended stats give them in Low and High Rank, alone (G Rank:
// as the game's quests have it). base is their HP when the monster's file can't be read.
var hpLimits = map[int]struct{ base, low, high int }{
	0x59: {17500, 6000, 12000}, // Gogmazios
}

// the highest HP row up to row whose rolls (row +- diff) all give at most limit HP
func (c *Catalog) capRow(row, diff, base, limit int) int {
	at := func(r int) int { return int(float32(c.hpMul(clampInt(r, 0, len(c.nando)-1))) * float32(base)) }
	for row > 0 && at(row+diff) > limit { // (the multipliers only grow with the row)
		row--
	}
	return row
}

// recommended stats for monster em at a star, alone (multi = false) or with others
func (c *Catalog) autoBoss(em, star, multi int) (Boss, string) {
	var b Boss
	note := ""
	if recs := c.perMon[[2]int{em, star}]; len(recs) > 0 {
		b = modeBoss(recs)
		sizes := []int{}
		for _, r := range recs {
			sizes = append(sizes, r.Size)
		}
		b.Size = median(sizes)
		note = "from the game's quests for this monster at this star"
		if star == exStar {
			note = "from the game's EX quest for this monster"
		}
	} else if sd, s, ok := nearestStar(c.single, star); ok {
		b = modeBoss(sd.bosses)
		b.Sub = c.subOf[em]
		note = "typical for the star"
		if s != star {
			note = "typical for a nearby star"
		}
		if star == exStar { // the EX Deviants' stats; the size varies as in G4 (EX Deviants have set sizes)
			note = "the game's EX Deviant quests' stats"
			if own := c.perMon[[2]int{em, 14}]; len(own) > 0 { // (some monsters have size tables of their own)
				b.SizeTbl = modeBoss(own).SizeTbl
			} else if g4, _, ok := nearestStar(c.single, 14); ok {
				b.SizeTbl = modeBoss(g4.bosses).SizeTbl
			}
		}
	} else {
		b = Boss{Restore: 1, HP: 20, Atk: 20, Oth: 15, Size: 100, SizeTbl: 2, Stam: 1}
	}
	if em>>8 == 4 && c.mods[em] == nil && len(c.perMon[[2]int{em, star}]) == 0 { // a Deviant: its AI tier as in the Special Permits
		switch {
		case star == exStar:
			b.Sub = 2
		case star == 6 || star == 7 || star == 13 || star == 14:
			b.Sub = 1
		default:
			b.Sub = 0
		}
	}
	if mi := c.mods[em]; mi != nil { // a mod monster: its own size and size table, no subtype
		if recs := c.perMon[[2]int{em, star}]; len(recs) > 0 { // two quests at a star (the Arbiter's and its "[EX]"): the easier
			b = recs[0]
			for _, r := range recs[1:] {
				if r.HP < b.HP {
					b = r
				}
			}
			b.Restore = 1
		} else {
			r := mi.nearest(star).main
			b.Size, b.SizeTbl, b.Stam, b.Diff = r.Size, r.SizeTbl, r.Stam, r.Diff
			note = "typical for the star"
		}
		b.Sub, b.Aura, b.Hyper, b.Enraged, b.Frenzy = 0, 0, false, false, 0
	}
	if c.oneSize(em) {
		b.Size, b.SizeTbl = 100, 0
	}
	// no random HP roll (many of the game's own quests have none either): the game rolls it at spawn, and a mod that
	// puts the quest's own HP back afterwards (Consistent Monster Stats) makes the monster's HP drop before your eyes
	b.Diff = 0
	if l, ok := hpLimits[em]; ok && star < 11 {
		base, limit := l.base, l.high
		if mi := c.Monsters[em]; mi != nil && mi.BaseHP > 0 {
			base = mi.BaseHP
		}
		if rankOfStar(star) == 1 {
			limit = l.low
		}
		if c.capRow(b.HP, b.Diff, base, limit) < b.HP {
			b.HP = c.capRow(b.HP, b.Diff, base, limit)
			note += fmt.Sprintf(", HP held to %d at most", limit)
		}
	}
	// a game Deviant in a Low Rank, High Rank or G Rank quest: the attack of its Special Permit I, VI or G3 quest
	// (the HP stays; a mod's monster of the Deviants' numbers keeps its own)
	if em>>8 == 4 && c.mods[em] == nil && star <= 14 {
		level, name := 101, "I"
		switch rankOfStar(star) {
		case 3:
			level, name = 106, "VI"
		case 5:
			level, name = 113, "G3"
		}
		if recs := c.permit[[2]int{em, level}]; len(recs) > 0 {
			b.Atk = median(recs)
			note += ", attack as in its Special Permit " + name
		} else if all := c.permitLevel(level); len(all) > 0 { // (some have G Rank permits only)
			b.Atk = median(all)
			note += ", attack as in the Deviants' Special Permit " + name
		}
	}
	if multi > 1 {
		b.HP = c.hpRow(c.hpMul(b.HP) * c.multiRatio(multi, 0))
		note += ", less HP for a multi-monster quest"
	}
	b.Em = em
	return b, note
}

func (c *Catalog) hpMul(row int) float64 {
	if row >= 0 && row < len(c.nando) {
		return float64(c.nando[row][0])
	}
	return 1
}

// the stat row whose HP multiplier is the nearest to m
func (c *Catalog) hpRow(m float64) int {
	best, bd := 0, math.Inf(1)
	for r := range c.nando {
		if d := math.Abs(float64(c.nando[r][0]) - m); d < bd {
			best, bd = r, d
		}
	}
	return best
}

func medianF(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[len(s)/2]
}

// a multi-monster quest of n monsters against a one-monster quest of its star, in the game's Hub quests: each
// monster's HP multiplier (what = 0), the fee (1), reward (2), HR points (3)
func (c *Catalog) multiRatio(n, what int) float64 {
	ratios := func(want int) []float64 {
		var out []float64
		for _, q := range c.multiQ {
			if want != 0 && q.n != want {
				continue
			}
			sd := c.single[q.star]
			if sd == nil || len(sd.bosses) == 0 {
				continue
			}
			switch what {
			case 0:
				hs := []int{}
				for _, b := range sd.bosses {
					hs = append(hs, b.HP)
				}
				base := c.hpMul(median(hs))
				for _, h := range q.hp {
					out = append(out, c.hpMul(h)/base)
				}
			case 1:
				out = append(out, float64(q.fee)/float64(median(sd.fee)))
			case 2:
				out = append(out, float64(q.reward)/float64(median(sd.reward)))
			case 3:
				out = append(out, float64(q.hrp)/float64(median(sd.hrp)))
			}
		}
		return out
	}
	if v := ratios(n); len(v) >= 3 {
		return medianF(v)
	}
	if what == 0 {
		if v := ratios(0); len(v) > 0 {
			return medianF(v)
		}
		return 0.75
	}
	return 0.45 + 0.4*float64(n)
}

type AutoQuest struct {
	Fee         int      `json:"fee"`
	Reward      int      `json:"reward"`
	HRP         int      `json:"hrp"`
	Minutes     int      `json:"minutes"`
	Carts       int      `json:"carts"`
	Requirement int      `json:"requirement"`
	Start       int      `json:"start"`
	Zako        [3]int   `json:"zako"`
	Bosses      []Boss   `json:"bosses"`
	Notes       []string `json:"notes"`
}

func roundTo(v float64, step int) int { return int(v/float64(step)+0.5) * step }

// moneyRate: a quest's money, as a multiple of a single hunt's of its star
func moneyRate(objective string, n int) float64 {
	switch objective {
	case "all":
		return 1 + 0.5*float64(max(n, 1)-1)
	case "huntathon":
		return 1.5
	}
	return 1
}

func (c *Catalog) auto(star int, objective string, ems []int, carts int) AutoQuest {
	musou := star == musouStar // (EX's balance, the monsters' HP and attack at the table's last, a gold crown)
	if musou {
		star = exStar
	}
	n := 1
	if objective == "all" {
		n = len(ems)
	}
	if carts < 1 || carts > 255 {
		carts = 3
	}
	a := AutoQuest{Minutes: 50, Carts: carts}
	if sd, _, ok := nearestStar(c.single, star); ok {
		reward, hrp := float64(median(sd.reward)), float64(median(sd.hrp))
		if n > 1 {
			hrp *= c.multiRatio(n, 3)
		}
		// no contract fee; a Hunt all pays a single hunt's money x 1.5, 2, 2.5, 3 for 2 to 5 monsters, a
		// Hunt-a-thon x 1.5
		reward *= moneyRate(objective, n)
		a.Fee, a.Reward, a.HRP = 0, faintReward(roundTo(reward, 100), carts), roundTo(hrp, 10)
		a.Requirement, a.Start = mode(sd.entry), mode(sd.start)
		z := [3][]int{}
		for _, v := range sd.zako {
			for i := 0; i < 3; i++ {
				z[i] = append(z[i], v[i])
			}
		}
		for i := 0; i < 3; i++ {
			a.Zako[i] = mode(z[i])
		}
	}
	for _, em := range ems {
		b, note := c.autoBoss(em, star, n)
		if musou {
			b.HP, b.Atk, b.Size = maxRow, maxRow, c.goldSize(em)
			note = "Musou: HP and attack rows at their maximum, the rest as EX"
		}
		a.Bosses = append(a.Bosses, b)
		a.Notes = append(a.Notes, note)
	}
	return a
}

func (c *Catalog) academy(star, reward int) int {
	sd, _, ok := nearestStar(c.single, star)
	r := 0.1
	if ok && len(sd.acadRatio) > 0 {
		v := append([]float64(nil), sd.acadRatio...)
		sort.Float64s(v)
		r = v[len(v)/2]
	}
	return int(float64(reward)*r+0.5) / 10 * 10
}
