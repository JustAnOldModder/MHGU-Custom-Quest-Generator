package main

// Monsters of other mods (test 17: Elzelion and the Estrellians; test 22: the four of 2-frontier-monsters). The maker reads the quests those mods bring (any
// q*.arc under a switched-on mod's nativeNX), takes each monster from them (its maps, spawn files, stat rows, rewards
// and the second body it comes with) and offers it as the target of a Hunt (or Arena) quest, on those quests' maps or any other.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// the monsters offered, by their em number (the low byte of the ID; the variant is the high byte)
var modFamily = map[int]string{0x71: "Estrellian", 0xa6: "Elzelion"}

var modMonsterNames = map[int]string{0x71: "Estrellian", 0x271: "Arbiter Estrellian", 0x471: "Doom Estrellian",
	0xa6: "Elzelion",
	// 2-frontier-monsters (each by its whole ID: their em numbers are also Zinogre's, Diablos'...)
	0xb39: "Howling Zinogre", 0x96e: "Supremacy Doragyurosu", 0x6f: "Voljang", 0xb07: "Varusaburosu",
	// MHXR Monsters (Immortal Zinogre as moved to 0x939: 0x339 is DE's Apex Zinogre)
	0x302: "Dreadfire Rathalos", 0x325: "Fiercewater Nargacuga", 0x337: "Blastpeak Duramboros", 0x32e: "Landconquest Lagiacrus",
	0x939: "Immortal Zinogre", 0x33f: "Iceblast Brachydios", 0x248: "Morudomunto",
	// em149 beetles
	0x95: "Lightenna", 0x195: "Scarlet Lightenna",
	// em151 Hermitaur
	0x297: "Gonngenn Hermitaur"}

// the mod monsters whose bodies never disappear, so nothing can spawn after one (the user's tests, 2026-12-25)
var modBodyStays = map[int]bool{0x71: true, 0x271: true, 0x471: true, 0xa6: true,
	0xb39: true, 0x96e: true, 0x6f: true, 0xb07: true,
	0x95: true, 0x195: true,
	0x297: true} // (Gonngenn Hermitaur: the user's test, 2026-12-26; it can be spawned after another monster)

// maps the mods add, which the game has no name for
// the Estrellian arena: not in the map list (the user's choice)
const modHiddenStage = 61

var modStageNames = map[int]string{70: "Frontier arena (map 70)", 71: "Elzelion's arena (map 71)"}

// the second body of a mod's monster, as its own quests have it (like Dalamadur's tail): filled by the catalog
var modPartner = map[int]int{}

// the game's and DE's monsters whose bodies stay too: Fatalis, Crimson Fatalis, White Fatalis and 4U's Crimson
// Fatalis (the user's choice, 2026-12-29; 4U's was tested first, 2026-12-28)
var gameBodyStays = map[int]bool{0xd: true, 0x10d: true, 0x20d: true, 0x60d: true}

// whether a monster's body never disappears, so nothing can spawn after it
func (c *Catalog) bodyStays(em int) bool {
	return c.mods[em] != nil && modBodyStays[em] || gameBodyStays[em]
}

// mod monsters that must be there from the start: spawned after another monster, they stay idle (the user's test of
// Elzelion, 2026-12-25)
var modStartOnly = map[int]bool{0xa6: true, 0xb39: true, 0x96e: true, 0x6f: true}

const modIcon = 42 // the game's ? (the mods' own icons belong to their own quest IDs)

// mod monsters shown with a game monster's icon instead: Gonngenn Hermitaur with Daimyo Hermitaur's (its own is not
// drawn, the user's test)
var modStandIcon = map[int]int{0x297: 18}

// the name of a mod monster, "" for any other
func modName(em int) string {
	if modMonsterNames[em] == "" && modFamily[em&0xff] == "" || em&0x1000 != 0 {
		return ""
	}
	if _, ok := emRegistry[em]; ok {
		return ""
	}
	if s := modMonsterNames[em]; s != "" {
		return s
	}
	return fmt.Sprintf("%s (variant %d)", modFamily[em&0xff], em>>8)
}

var modQuestFile = regexp.MustCompile(`^q(\d{7,8})\.arc$`)

// the mods switched off in mods/load_order.txt ("# ... off: name" lines)
func modsOff(root string) map[string]bool {
	off := map[string]bool{}
	b, err := os.ReadFile(filepath.Join(root, "mods", "load_order.txt"))
	if err != nil {
		return off
	}
	for _, l := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "#") {
			if _, name, ok := strings.Cut(l, "off:"); ok {
				off[strings.ToLower(strings.TrimSpace(name))] = true
			}
		}
	}
	return off
}

// the quests of the other switched-on mods, and their resources (the game's and DE's come first)
func scanModQuests(in *Install, ix *Index) {
	mods := filepath.Join(in.Root, "mods")
	ents, err := os.ReadDir(mods)
	if err != nil {
		return
	}
	off := modsOff(in.Root)
	self, _ := os.Stat(in.ModDir)
	for _, e := range ents {
		name := e.Name()
		dir := filepath.Join(mods, name)
		st, err := os.Stat(dir)
		if err != nil || !st.IsDir() || strings.HasPrefix(name, ".") || self != nil && os.SameFile(st, self) ||
			strings.EqualFold(name, in.DEName) || off[strings.ToLower(name)] {
			continue
		}
		filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !modQuestFile.MatchString(strings.ToLower(d.Name())) ||
				!strings.Contains(strings.ToLower(filepath.ToSlash(p)), "/nativenx/") {
				return nil
			}
			rec, res := readQuestRec(p, "mod")
			if rec == nil {
				ix.ModBad = append(ix.ModBad, p)
				return nil
			}
			rec.Mod = name
			ix.Mod = append(ix.Mod, rec)
			if _, ok := ix.ByID[rec.QD.ID()]; !ok {
				ix.ByID[rec.QD.ID()] = rec
			}
			for _, r := range res {
				if _, ok := ix.Res[r]; !ok {
					ix.Res[r] = p
				}
			}
			return nil
		})
	}
	sort.SliceStable(ix.Mod, func(i, j int) bool { return ix.Mod[i].QD.ID() < ix.Mod[j].QD.ID() })
}

// one quest of a mod's monster: its boss record and, if it has one, the second body's
type modRec struct {
	star          int
	main, partner Boss
}

type modInfo struct {
	mod           string
	stages, ranks map[int]bool
	recs          []modRec
}

// its quest nearest in star
func (mi *modInfo) nearest(star int) modRec {
	best := mi.recs[0]
	for _, r := range mi.recs[1:] {
		if abs(r.star-star) < abs(best.star-star) {
			best = r
		}
	}
	return best
}

// the mod monsters of the mods' quests: their maps, spawns, rows and rewards
func (c *Catalog) addMods(stageCount map[int]int) {
	clear(modPartner)
	c.mods = map[int]*modInfo{}
	for _, r := range c.ix.Mod {
		q := r.QD
		t, st := q.Target1(), q.Stage()
		if modName(t) == "" || st == 0 {
			continue
		}
		main := -1
		for k := 0; k < 5; k++ {
			if q.Boss(k).Em == t {
				main = k
				break
			}
		}
		if main < 0 || r.Link[main] == "" || r.Link[main] == "b_m00em000_00" {
			continue
		}
		mi := c.mods[t]
		if mi == nil {
			mi = &modInfo{mod: r.Mod, stages: map[int]bool{}, ranks: map[int]bool{}}
			c.mods[t] = mi
		}
		if st != modHiddenStage {
			mi.stages[st] = true
		}
		mi.ranks[rankTier(q)] = true
		if c.sets[st] == nil {
			c.sets[st] = map[int][]string{}
		}
		c.sets[st][t] = append(c.sets[st][t], r.Link[main]) // (not in setsAny: no other monster borrows these)
		rec := modRec{star: q.Star(), main: q.Boss(main)}
		for k := 0; k < 5; k++ {
			p := q.Boss(k)
			if k != main && t&0xff == 0x71 && p.Em != 0 && p.Em != t && // (only the Estrellians bring a butterfly)
				p.Em&0xff == t&0xff && r.Link[k] != "" {
				modPartner[t] = p.Em
				c.sets[st][p.Em] = append(c.sets[st][p.Em], r.Link[k])
				rec.partner = p
				break
			}
		}
		mi.recs = append(mi.recs, rec)
		c.perMon[[2]int{t, q.Star()}] = append(c.perMon[[2]int{t, q.Star()}], rec.main)
		c.rewards[[2]int{t, rankTier(q)}] = append(c.rewards[[2]int{t, rankTier(q)}], rewardSrc{r, q.Star()})
		if st != modHiddenStage {
			stageCount[st]++
		}
	}
	for em, mi := range c.mods {
		c.slayN[em]++ // (their quests are Slay quests)
		stages := sortedKeys(mi.stages)
		c.Monsters[em] = &MonInfo{Em: em, Name: modName(em), Mod: mi.mod, Stages: stages,
			Ranks: sortedKeys(mi.ranks), Targets: len(mi.recs), Icon: modIcon, NoCap: true}
		if ic, ok := modStandIcon[em]; ok {
			c.Monsters[em].Icon = ic
		}
		if _, ok := modPartner[em]; ok {
			c.Monsters[em].Extra = 1
		}
		c.Monsters[em].AtStart, c.Monsters[em].Stays = modStartOnly[em], modBodyStays[em]
	}
}

// the second body for a mod monster with these rows: from its quest with the same HP and attack rows, else the
// monster's rows at the normal size
func (c *Catalog) modBody(main Boss, body *Boss) {
	mi := c.mods[main.Em]
	if mi == nil {
		return
	}
	body.Diff, body.Size, body.SizeTbl = 0, 100, 0
	for _, r := range mi.recs {
		if r.partner.Em == body.Em && r.main.HP == main.HP && r.main.Atk == main.Atk {
			body.HP, body.Atk, body.Oth = r.partner.HP, r.partner.Atk, r.partner.Oth
			return
		}
	}
}

// What the mods' monsters can't do (the user's choice, 2026-12-25): be Hyper (they have no Hyper) or Always Enraged, or
// be captured (NoCap, as the Elder Dragons: the maker warns; a new monster that can be gets it here). Those whose bodies
// stay (modBodyStays, and the game's own in gameBodyStays) have no Hunt-A-Thon, and in Hunt all large monsters:
//   - an Estrellian comes in last, with its butterfly (which must be in the quest: without it the Arbiter's summoned
//     butterflies respawn every frame until the game crashes), so one per quest and at most 3 others;
//   - a start-only one (Elzelion, Howling Zinogre, Supremacy Doragyurosu, Voljang) can't be spawned after another, so
//     the quest is 2 monsters, both at once;
//   - the others (Varusaburosu) come in last: one, or two together as the last group.
func (c *Catalog) checkMod(s *Spec) error {
	var others, modded []Boss
	ka, start, pair := false, "", ""
	for i := range s.Bosses {
		b := &s.Bosses[i]
		if _, ok := companion[b.Em]; ok {
			ka = true
		}
		if c.mods[b.Em] != nil {
			b.Sub, b.Enraged, b.Frenzy = 0, false, 0
			b.Aura = encodeAura(b.Em, false, false)
		}
		if !c.bodyStays(b.Em) {
			others = append(others, *b)
			continue
		}
		modded = append(modded, *b)
		if modStartOnly[b.Em] {
			start = c.Monsters[b.Em].Name
		}
		if _, ok := modPartner[b.Em]; ok {
			pair = c.Monsters[b.Em].Name
		}
	}
	if len(modded) == 0 {
		return nil
	}
	name := c.Monsters[modded[0].Em].Name
	switch {
	case s.Objective == "huntathon":
		return fmt.Errorf("%s can't be a Hunt-A-Thon monster: its body stays, so the next one never comes", name)
	case s.Objective != "all":
		return nil
	case ka:
		return fmt.Errorf("%s and Ahtal-Ka can't be in the same quest", name)
	case start != "" && pair != "":
		return fmt.Errorf("%s must start the quest and %s must come last with its butterfly: they can't share a quest", start, pair)
	case start != "" && len(s.Bosses) != 2:
		return fmt.Errorf("%s must be there from the start: a Hunt all with it has 2 monsters, both at once", start)
	case pair != "" && len(modded) > 1:
		return fmt.Errorf("%s comes in last with its butterfly: it can't share a quest with another monster whose body stays", pair)
	case start == "" && len(modded) > 2:
		return fmt.Errorf("a quest can have at most 2 monsters whose bodies stay: they come in last, together")
	case pair != "" && len(s.Bosses) > 4:
		return fmt.Errorf("a quest with %s has at most 4 monsters: its butterfly takes the fifth place", pair)
	}
	if start != "" {
		if s.Spawn != 8 && !kaSpawnOK(s.Spawn, 2) {
			s.Spawn = 8 // (two on the map: both from the start)
		}
		return nil
	}
	s.Bosses = append(others, modded...)
	n := len(s.Bosses)
	switch {
	case pair != "":
		n++ // (the last group: it and its butterfly)
	case len(modded) == 1:
		return nil // (last in the list, with any way of coming in)
	case n == 2:
		if s.Spawn != 8 && !kaSpawnOK(s.Spawn, 2) {
			s.Spawn = 8
		}
		return nil
	}
	if !kaSpawnOK(s.Spawn, n) {
		for v := 0; v < 8; v++ {
			if kaSpawnOK(v, n) {
				s.Spawn = v
				break
			}
		}
	}
	return nil
}

// the quest's monsters with each mod monster's second body after it (it takes a place of the five, like Ahtal-Neset)
func (c *Catalog) withModBodies(bs []Boss) []Boss {
	var out []Boss
	for _, b := range bs {
		out = append(out, b)
		if p, ok := modPartner[b.Em]; ok {
			t := b
			t.Em, t.Aura, t.Hyper, t.Enraged, t.Frenzy = p, 0, false, false, 0
			c.modBody(b, &t)
			out = append(out, t)
		}
	}
	return out
}

// a text file for the maker's folder: what was found in the other mods
func (c *Catalog) modReport(names *Names) string {
	var w strings.Builder
	w.WriteString("Quests the maker found in other mods, and the monsters in them.\r\n\r\n")
	if len(c.ix.Mod) == 0 {
		w.WriteString("None found.\r\n")
	}
	for _, r := range c.ix.Mod {
		q := r.QD
		offered := "not offered"
		if c.mods[q.Target1()] != nil {
			offered = "offered: " + modName(q.Target1())
		}
		fmt.Fprintf(&w, "%s\r\n  quest %d \"%s\", star %d, map %d, target %#x (%s)\r\n", r.File, q.ID(), r.Title, q.Star(),
			q.Stage(), q.Target1(), offered)
		for k := 0; k < 5; k++ {
			if b := q.Boss(k); b.Em != 0 {
				fmt.Fprintf(&w, "    monster %#x: HP row %d, attack row %d, size %d, spawn %s\r\n", b.Em, b.HP, b.Atk, b.Size, r.Link[k])
			}
		}
	}
	for _, p := range c.ix.ModBad {
		fmt.Fprintf(&w, "%s\r\n  could not be read\r\n", p)
	}
	return w.String()
}
