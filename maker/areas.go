package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"sort"
)

// A boss's start area. Its spawn is a setEmMain file of the quest (questLink slots 0..4): 32 bytes, f32 1.0, u32 1
// (one point), u32 state (0 for most; 1 or 2 on 33 of the game's files, nearly all the second monster of a
// two-monster quest: probably asleep), u32 area (the game's own area numbers), f32 angle (degrees), f32 x, y, z. The
// maker uses the game's own files (and DE's): in the area asked for, the monster's own spawn there if the game's
// quests have one, else another monster's spawn point there; points another monster of the quest starts at are left
// for last. A pick with a state other than 0 is written as a file of the quest's own (b_q<ID>_<k>, inside its archive)
// with state 0, so the monster starts as from its usual spawn. Area 0 in a spec: the usual one (the spawn the game's
// quests use most for that monster on that map, as before areas could be chosen).

type setPoint struct {
	area, state int
	pos         [3]float32 // (where: two files can hold the same point)
}

// read every spawn file the game's quests use (once, by archive)
func (c *Catalog) readSets() {
	c.setPt = map[string]setPoint{}
	byFile := map[string][]string{}
	for _, names := range c.setsAny {
		for _, n := range names {
			p := linkPath(0, n)
			if f, ok := c.ix.Res[p]; ok {
				byFile[f] = append(byFile[f], p)
			}
		}
	}
	for _, ems := range c.sets {
		for _, names := range ems {
			for _, n := range names {
				p := linkPath(0, n)
				if f, ok := c.ix.Res[p]; ok {
					byFile[f] = append(byFile[f], p)
				}
			}
		}
	}
	for f, paths := range byFile {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		toc, err := arcTable(b)
		if err != nil {
			continue
		}
		want := map[string]bool{}
		for _, p := range paths {
			want[p] = true
		}
		for _, t := range toc {
			if !want[t.Path] {
				continue
			}
			if d, err := t.read(b); err == nil && len(d) >= 0x20 {
				name := t.Path[len(linkPath(0, "")):]
				p := setPoint{area: int(binary.LittleEndian.Uint32(d[0xc:])), state: int(binary.LittleEndian.Uint32(d[8:]))}
				for i := range p.pos {
					p.pos[i] = math.Float32frombits(binary.LittleEndian.Uint32(d[0x14+4*i:]))
				}
				c.setPt[name] = p
			}
		}
	}
}

// the area a spawn file starts its monster in (0: unknown)
func (c *Catalog) setArea(name string) int {
	return c.setPt[name].area
}

// the areas of a map with a spawn point in the game's quests
func (c *Catalog) stageAreas(stage int) []int {
	seen := map[int]bool{}
	for _, n := range c.setsAny[stage] {
		if a := c.setArea(n); a > 0 {
			seen[a] = true
		}
	}
	return sortedKeys(seen)
}

// the areas the game's quests start a monster in on a map (its stand-in's for a DE monster), most used first
func (c *Catalog) ownAreas(stage, em int) []int {
	names := c.sets[stage][em]
	if len(names) == 0 {
		if s, ok := c.standin[em]; ok {
			names = c.sets[stage][s]
		}
	}
	cnt := map[int]int{}
	for _, n := range names {
		if a := c.setArea(n); a > 0 {
			cnt[a]++
		}
	}
	out := sortedKeys(cnt)
	sort.SliceStable(out, func(i, j int) bool { return cnt[out[i]] > cnt[out[j]] })
	return out
}

// the area the usual spawn (pickSet's) starts a monster in on a map
func (c *Catalog) usualArea(stage, em int) int {
	n, _ := c.pickSet(stage, em, nil)
	return c.setArea(n)
}

// a spawn in a chosen area: the monster's own there (its stand-in's), else another monster's point there, state 0
// first (a chosen area starts the monster as the usual spawn does: the maker writes a pick with another state as the
// quest's own file, state 0); "" when the map has none in that area
func (c *Catalog) pickSetIn(stage, em, area int, used map[string]bool) (string, string) {
	taken := map[[3]float32]bool{} // (the points the quest's other monsters start at)
	for n := range used {
		if p, ok := c.setPt[n]; ok {
			taken[p.pos] = true
		}
	}
	in := func(names []string, normal bool) []string {
		var out []string
		for _, n := range names {
			if p := c.setPt[n]; p.area == area && (!normal || p.state == 0) && !taken[p.pos] {
				out = append(out, n)
			}
		}
		return out
	}
	own := c.sets[stage][em]
	if s, ok := c.standin[em]; ok && len(own) == 0 {
		own = c.sets[stage][s]
	}
	if v := in(own, true); len(v) > 0 {
		return mostCommon(v, used), ""
	}
	if v := in(own, false); len(v) > 0 { // (its point there with a start state: the maker makes the state 0)
		return mostCommon(v, used), ""
	}
	if v := in(c.setsAny[stage], true); len(v) > 0 {
		return mostCommon(v, used), "start area: another monster's spawn point there"
	}
	if v := in(c.setsAny[stage], false); len(v) > 0 {
		return mostCommon(v, used), "start area: another monster's spawn point there"
	}
	if len(taken) > 0 { // every point there taken: one of them again (as in many of the game's quests)
		if n, _ := c.pickSetIn(stage, em, area, nil); n != "" {
			return n, "start area: the same spawn point as another monster of the quest (the area has no other)"
		}
	}
	return "", ""
}

// the name of a quest's own spawn file for boss k (another monster's point, its start state made 0)
func ownSetName(id, k int) string { return fmt.Sprintf("b_q%07d_%d", id, k) }

// a map's areas and, per monster, its usual area and its own areas there (for the editor)
func (c *Catalog) fillStageAreas() {
	for i := range c.Stages {
		st := &c.Stages[i]
		st.Areas = c.stageAreas(st.ID)
		st.Usual, st.Own = map[int]int{}, map[int][]int{}
		if len(st.Areas) < 2 {
			continue
		}
		for em := range c.Monsters {
			if a := c.usualArea(st.ID, em); a > 0 {
				st.Usual[em] = a
			}
			if own := c.ownAreas(st.ID, em); len(own) > 0 {
				st.Own[em] = own
			}
		}
	}
}

// a boss's chosen start area, if the map has a spawn point there (else 0, the usual)
func (c *Catalog) checkArea(stage, area int) int {
	for _, a := range c.stageAreas(stage) {
		if a == area {
			return area
		}
	}
	return 0
}
