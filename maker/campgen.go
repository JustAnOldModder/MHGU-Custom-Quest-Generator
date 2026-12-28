package main

// The random campaign: each rank's quests made as the randomizer makes them (quest type, monsters, map, player start,
// start areas, subquest), with the maker's balance for the stats. Balanced keeps each rank to the monsters and maps the
// game's own quests have at that rank or below; Chaotic takes any. Both keep the monsters' own limits (validate).
// Arena quests are only made by hand, the Fortress is only for a Lao-Shan Lung hunt, and a few monsters are only on
// their own maps (randomStage).

import (
	"errors"
	"fmt"
	mrand "math/rand/v2"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	stageFortress = 26
	emLaoShan     = 0x0c
)

var questTypes = []string{"hunt", "capture", "huntathon", "all"}

type CampRandom struct {
	Quests      [2]int   `json:"quests"` // the fewest and most quests of a rank (1..20)
	Keys        [2]int   `json:"keys"`   // ... and Key Quests
	EX          bool     `json:"ex"`     // an EX Rank too, with the same numbers
	Balanced    bool     `json:"balanced"`
	HardUrgent  bool     `json:"hardUrgent"` // the Urgent Quest: a Hunt all of 5 monsters
	Enraged     bool     `json:"enraged"`
	Hyper       bool     `json:"hyper"`
	Frenzy      bool     `json:"frenzy"`
	EnragedPct  int      `json:"enragedPct"` // each of the three, when on: the chance for each monster, % (0: 25)
	HyperPct    int      `json:"hyperPct"`
	FrenzyPct   int      `json:"frenzyPct"`
	DE          bool     `json:"de"`   // DE's monsters too
	Mods        bool     `json:"mods"` // mods' monsters too
	BanMonsters []int    `json:"banMonsters"`
	BanMaps     []int    `json:"banMaps"`
	BanTypes    []string `json:"banTypes"`
	Repeat      bool     `json:"repeat"` // the same monster may come again, in a rank and in one Hunt all
}

func (o *CampRandom) clean() {
	o.Quests[0] = clampInt(o.Quests[0], 1, campPer)
	o.Quests[1] = clampInt(o.Quests[1], o.Quests[0], campPer)
	o.Keys[0] = clampInt(o.Keys[0], 0, campPer-1)
	o.Keys[1] = clampInt(o.Keys[1], o.Keys[0], campPer-1)
	for _, p := range []*int{&o.EnragedPct, &o.HyperPct, &o.FrenzyPct} {
		if *p <= 0 {
			*p = 25
		}
		*p = min(*p, 100)
	}
}

type generator struct {
	m     *Maker
	o     *CampRandom
	rnd   randInt
	tiers map[int]int // a map's rank: the lowest of the game's quests on it (1, 3, 5)
}

func randomInt(n int) int { return mrand.IntN(n) }

func (m *Maker) newGenerator(o *CampRandom, rnd randInt) (*generator, error) {
	o.clean()
	if rnd == nil {
		rnd = randomInt
	}
	g := &generator{m: m, o: o, rnd: rnd, tiers: map[int]int{}}
	for _, r := range m.ix.Quests {
		q := r.QD
		if r.Src != "game" || q.Stage() == 0 {
			continue
		}
		if t, ok := g.tiers[q.Stage()]; !ok || rankTier(q) < t {
			g.tiers[q.Stage()] = rankTier(q)
		}
	}
	if len(g.types()) == 0 {
		return nil, errors.New("every quest type is banned: leave at least one")
	}
	return g, nil
}

// the quest types not banned
func (g *generator) types() []string {
	var out []string
	for _, t := range questTypes {
		if !slices.Contains(g.o.BanTypes, t) {
			out = append(out, t)
		}
	}
	return out
}

// the rank tier of a campaign rank: Low Rank (HR1..HR3), High Rank (HR4..HR7), G Rank
func campTier(rank int) int { return rankOfStar(campStar(rank)) }

func (g *generator) mapTier(st int) int {
	if t, ok := g.tiers[st]; ok {
		return t
	}
	return 5
}

func monsterTier(mi *MonInfo) int {
	if len(mi.Ranks) == 0 {
		return 1
	}
	return slices.Min(mi.Ranks)
}

// whether the generator may pick this monster at this rank at all
func (g *generator) allowed(mi *MonInfo, rank int) bool {
	if slices.Contains(g.o.BanMonsters, mi.Em) || mi.DE && !g.o.DE || mi.Mod != "" && !g.o.Mods {
		return false
	}
	if g.o.Balanced && monsterTier(mi) > campTier(rank) {
		return false
	}
	if mi.Em == emNakarkos && campTier(rank) < 3 { // (never in Low Rank: validate)
		return false
	}
	if st := ownStage(mi.Em); st != 0 {
		if slices.Contains(g.o.BanMaps, st) || g.o.Balanced && g.mapTier(st) > campTier(rank) {
			return false
		}
		return slices.ContainsFunc(g.m.cat.Stages, func(x StageInfo) bool { return x.ID == st })
	}
	return true
}

// the only map a random quest has this monster on (0: any)
func ownStage(em int) int {
	if st, ok := fixedStage[em]; ok {
		return st
	}
	return randomStage[em]
}

// the maps a quest can be on at this rank (a monster with a map of its own aside)
func (g *generator) maps(rank int) []StageInfo {
	var out []StageInfo
	for _, s := range g.m.cat.Stages {
		if s.ID == stageFortress || slices.Contains(g.o.BanMaps, s.ID) || g.o.Balanced && g.mapTier(s.ID) > campTier(rank) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// whether monster mi can join a Hunt all of n monsters that has these already (validate's and checkMod's limits)
func (g *generator) fits(mi *MonInfo, have []*MonInfo, n int) bool {
	const ka = 0x58
	if mi.Fixed != 0 || mi.Em == emNakarkos { // (Nakarkos alone only, as in the game's quests)
		return false
	}
	// one map for them all
	if st := ownStage(mi.Em); st != 0 && slices.ContainsFunc(have, func(x *MonInfo) bool { o := ownStage(x.Em); return o != 0 && o != st }) {
		return false
	}
	has := func(f func(*MonInfo) bool) bool { return slices.ContainsFunc(have, f) }
	// Seltas Queen (seltas.go): a place for its Seltas, which is not drawn besides; no monster it can't be with
	queen := func(x *MonInfo) bool { _, ok := queenMate[x.Em]; return ok }
	mateOf := func(q, x *MonInfo) bool { return queenMate[q.Em] != 0 && queenMate[q.Em] == x.Em }
	if has(func(x *MonInfo) bool { return mateOf(mi, x) || mateOf(x, mi) }) {
		return false
	}
	if queen(mi) && (n > 4 || has(queen) || has(func(x *MonInfo) bool { return x.Em == ka || x.AtStart || x.Extra > 0 })) {
		return false
	}
	if has(queen) && (mi.Em == ka || mi.AtStart || mi.Extra > 0 || n > 4) {
		return false
	}
	isKA := func(x *MonInfo) bool { return x.Em == ka }
	stays := func(x *MonInfo) bool { return x.Stays }
	extra := func(x *MonInfo) bool { return x.Extra > 0 }
	start := func(x *MonInfo) bool { return x.AtStart }
	if mi.Em == ka {
		return !has(isKA) && !has(stays) && n <= 4
	}
	if has(isKA) && (mi.Stays || n > 4) {
		return false
	}
	if mi.AtStart {
		return n == 2 && !has(extra)
	}
	if mi.Extra > 0 {
		return n <= 4 && !has(stays)
	}
	if has(extra) && (mi.Stays || n > 4) {
		return false
	}
	if has(start) && n != 2 {
		return false
	}
	if mi.Stays {
		count := 0
		for _, x := range have {
			if x.Stays {
				count++
			}
		}
		return count < 2
	}
	return true
}

// whether one quest can have this monster only once: mods' monsters, bodies that stay, the ones that bring a second
// body or must start the quest, Ahtal-Ka and the Seltas Queens
func once(mi *MonInfo) bool {
	_, pair := partnerOf(mi.Em)
	_, queen := queenMate[mi.Em]
	return mi.Mod != "" || mi.Stays || mi.Extra > 0 || mi.AtStart || mi.Fixed != 0 || pair || queen
}

// a bag of monsters: each one is drawn before any comes again (repeat: any one, each time)
type bag struct {
	all, left []*MonInfo
	rnd       randInt
	repeat    bool
}

func (b *bag) refill() {
	b.left = slices.Clone(b.all)
	for i := len(b.left) - 1; i > 0; i-- {
		j := b.rnd(i + 1)
		b.left[i], b.left[j] = b.left[j], b.left[i]
	}
}

// the next monster that fits, not one of these (with repeats: one of these again too, unless a quest has it once)
func (b *bag) draw(ok func(*MonInfo) bool, not []*MonInfo) *MonInfo {
	if b.repeat {
		var can []*MonInfo
		for _, mi := range b.all {
			if ok(mi) && !(once(mi) && slices.Contains(not, mi)) {
				can = append(can, mi)
			}
		}
		if len(can) == 0 {
			return nil
		}
		return can[b.rnd(len(can))]
	}
	for pass := 0; pass < 2; pass++ {
		for i, mi := range b.left {
			if !slices.Contains(not, mi) && ok(mi) {
				b.left = slices.Delete(b.left, i, i+1)
				return mi
			}
		}
		b.refill()
	}
	return nil
}

func (g *generator) bag(rank int) *bag {
	b := &bag{rnd: g.rnd, repeat: g.o.Repeat}
	for _, em := range sortedKeys(g.m.cat.Monsters) {
		if mi := g.m.cat.Monsters[em]; g.allowed(mi, rank) {
			b.all = append(b.all, mi)
		}
	}
	b.refill()
	return b
}

// the monsters for a quest of this type (count: a Hunt all's)
func (g *generator) monsters(obj string, count int, b *bag) []*MonInfo {
	if obj != "all" {
		mi := b.draw(func(mi *MonInfo) bool {
			switch obj {
			case "capture":
				return !mi.NoCap && mi.Fixed == 0
			case "huntathon":
				return mi.Fixed == 0 && !mi.Stays && mi.Em != 0x58 && mi.Em != emNakarkos
			}
			return mi.Fixed == 0 || mi.Em == emLaoShan
		}, nil)
		if mi == nil {
			return nil
		}
		return []*MonInfo{mi}
	}
	var have []*MonInfo
	for len(have) < count {
		mi := b.draw(func(mi *MonInfo) bool { return g.fits(mi, have, count) }, have)
		if mi == nil {
			return nil
		}
		have = append(have, mi)
	}
	// Ahtal-Ka last (validate and the game: it comes in with Ahtal-Neset)
	slices.SortStableFunc(have, func(x, y *MonInfo) int {
		switch {
		case x.Em == 0x58 && y.Em != 0x58:
			return 1
		case y.Em == 0x58 && x.Em != 0x58:
			return -1
		}
		return 0
	})
	return have
}

// one random quest of this type (hard: the Hunt all of 5)
func (g *generator) quest(rank int, obj string, count int, b *bag) (*Spec, error) {
	mons := g.monsters(obj, count, b)
	if mons == nil {
		return nil, fmt.Errorf("no monsters fit a %s at %s", typeName(obj), campRankNames[rank])
	}
	s := &Spec{Star: campStar(rank), Objective: obj, Start: g.rnd(2), Small: true, Carts: 3, Kills: 2}
	// the map: a monster's own, else any
	var stage StageInfo
	if k := slices.IndexFunc(mons, func(mi *MonInfo) bool { return ownStage(mi.Em) != 0 }); k >= 0 {
		st := ownStage(mons[k].Em)
		i := slices.IndexFunc(g.m.cat.Stages, func(x StageInfo) bool { return x.ID == st })
		if i < 0 {
			return nil, fmt.Errorf("%s has no map here", mons[k].Name)
		}
		stage = g.m.cat.Stages[i]
	} else {
		maps := g.maps(rank)
		if len(maps) == 0 {
			return nil, fmt.Errorf("no map is left for %s: allow more maps", campRankNames[rank])
		}
		stage = maps[g.rnd(len(maps))]
	}
	s.Stage = stage.ID

	ems := make([]int, len(mons))
	for i, mi := range mons {
		ems[i] = mi.Em
	}
	a := g.m.cat.auto(s.Star, obj, ems, s.Carts)
	s.Minutes, s.Fee, s.Reward, s.HRP, s.Zako = a.Minutes, a.Fee, a.Reward, a.HRP, a.Zako
	s.Bosses = a.Bosses
	if obj == "huntathon" {
		s.Bosses[0].Restore = maxRestore
	}
	for i := range s.Bosses {
		bs := &s.Bosses[i]
		mi := mons[i]
		bs.Hyper, bs.Enraged, bs.Frenzy, bs.Aura, bs.Area = false, false, 0, 0, 0 // (only what the options give)
		if len(stage.Areas) >= 2 {
			if x := stage.Areas[g.rnd(len(stage.Areas))]; x != stage.Usual[bs.Em] {
				bs.Area = x
			}
		}
		if mi.Mod != "" { // (mods' monsters: no options)
			continue
		}
		// each option on its share of the monsters
		if g.o.Enraged && g.rnd(100) < g.o.EnragedPct {
			bs.Enraged = true
		}
		if g.o.Hyper && mi.HyperOK && (!g.o.Balanced || campTier(rank) >= 3) && g.rnd(100) < g.o.HyperPct {
			bs.Hyper = true
		}
		if g.o.Frenzy && mi.FrenzyOK && g.rnd(100) < g.o.FrenzyPct {
			bs.Frenzy = frzStart + g.rnd(2)
		}
	}
	if subs := g.m.subOptions(s); len(subs) > 0 {
		sub := subs[g.rnd(len(subs))].SubQuest
		s.Sub = &sub
	}
	s.Title, s.Client, s.Description = g.texts(obj, mons, s.Kills)
	if obj == "huntathon" {
		if err := g.m.addFarcasters(s); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func typeName(obj string) string {
	switch obj {
	case "capture":
		return "Capture"
	case "huntathon":
		return "Hunt-A-Thon"
	case "all":
		return "Hunt all"
	}
	return "Hunt"
}

var campClients = []string{"Hunters' Guild", "Wycademy", "Village Chief", "Guild Manager", "Field Researcher"}

func (g *generator) texts(obj string, mons []*MonInfo, kills int) (title, client, desc string) {
	names := make([]string, len(mons))
	for i, mi := range mons {
		names[i] = mi.Name
	}
	// a monster that comes more than once in the quest: "Rathalos x2"
	count := map[int]int{}
	for _, mi := range mons {
		count[mi.Em]++
	}
	var each []string
	for i, mi := range mons {
		if slices.ContainsFunc(mons[:i], func(x *MonInfo) bool { return x.Em == mi.Em }) {
			continue
		}
		if c := count[mi.Em]; c > 1 {
			each = append(each, fmt.Sprintf("%s x%d", names[i], c))
		} else {
			each = append(each, names[i])
		}
	}
	switch obj { // (titles as short as the game's: about 30 characters)
	case "capture":
		title, desc = "Capture "+names[0], "Capture the "+names[0]+"."
	case "huntathon":
		title, desc = names[0]+" Marathon", fmt.Sprintf("The %s keeps coming back. Hunt it %d times.", names[0], kills)
	case "all":
		rest := len(names) - count[mons[0].Em]
		switch {
		case len(each) == 1:
			title = each[0]
		case len(each) == 2:
			title = each[0] + " and " + each[1]
		default:
			title = fmt.Sprintf("%s and %d more", each[0], rest)
		}
		if utf8.RuneCountInString(title) > 30 {
			title = fmt.Sprintf("%s +%d", names[0], len(names)-1)
		}
		list := each[0]
		if len(each) > 1 {
			list = strings.Join(each[:len(each)-1], ", ") + " and " + each[len(each)-1]
		}
		desc = "Hunt every large monster: " + list + "."
	default:
		title, desc = "Hunt "+names[0], "Hunt the "+names[0]+"."
	}
	return title, campClients[g.rnd(len(campClients))], desc
}

// fill a campaign's rank with random quests (its quests replaced): the Key Quests first (mixed with the others when the
// campaign hides them), the Urgent Quest last
func (m *Maker) randomRank(slot, rank int, g *generator) error {
	list, c, err := m.campaign(slot)
	if err != nil {
		return err
	}
	if rank < 0 || rank >= campRanks {
		return errors.New("unknown rank")
	}
	for _, e := range c.Ranks[rank] {
		if s, _, ok := campPlace(e.ID); ok && s == slot {
			m.removeFiles(e.ID)
		}
	}
	c.Ranks[rank] = nil

	o := g.o
	if rank == rankEX && !o.EX { // (no EX Rank asked for: it stays empty)
		if err := m.writeCampaigns(list); err != nil {
			return err
		}
		m.ix.rescanMine(m.in)
		return nil
	}
	n := o.Quests[0] + g.rnd(o.Quests[1]-o.Quests[0]+1)
	keys := min(o.Keys[0]+g.rnd(o.Keys[1]-o.Keys[0]+1), n-1)
	kinds := make([]int, n)
	for i := range keys {
		kinds[i] = questKey
	}
	if c.HideKeys {
		for i := n - 2; i > 0; i-- {
			j := g.rnd(i + 1)
			kinds[i], kinds[j] = kinds[j], kinds[i]
		}
	}
	kinds[n-1] = questUrgent
	b := g.bag(rank)
	types := g.types()
	defer m.ix.rescanMine(m.in)
	for i := 0; i < n; i++ {
		urgent := i == n-1
		id := campID(slot, rank*campPer+i, false)
		m.removeFiles(id)
		m.removeFiles(campID(slot, rank*campPer+i, true))
		var last error
		made := false
		for try := 0; try < 60 && !made; try++ {
			obj, count := types[g.rnd(len(types))], 0
			if obj == "all" {
				count = 2 + g.rnd(4)
			}
			if urgent && o.HardUrgent {
				obj, count = "all", 5
			}
			s, err := g.quest(rank, obj, count, b)
			if err != nil {
				last = err
				continue
			}
			s.campID = id
			m.tidyTexts(s)
			built, err := m.build(s)
			if err != nil {
				last = err
				continue
			}
			if err := m.writeBuilt(s, built); err != nil {
				return err
			}
			made = true
		}
		if !made {
			if urgent && o.HardUrgent {
				return fmt.Errorf("%s: no Hunt all of 5 monsters could be made (%v)", campRankNames[rank], last)
			}
			return fmt.Errorf("%s: no quest could be made with these bans (%v)", campRankNames[rank], last)
		}
		c.Ranks[rank] = append(c.Ranks[rank], CampEntry{ID: id, Kind: kinds[i]})
	}
	if err := m.writeCampaigns(list); err != nil {
		return err
	}
	m.ix.rescanMine(m.in)
	return m.showRank(c, rank)
}
