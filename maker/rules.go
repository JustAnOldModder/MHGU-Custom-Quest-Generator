package main

// Rules from the user's tests of how quests play.

import (
	"errors"
	"fmt"
	"slices"
)

// maps where the Mounting subquest can't happen: Forlorn Citadel and the mods' Frontier and Elzelion arenas
var noMountStage = map[int]bool{27: true, 70: true, 71: true}

// the arenas (Arena, V. Slayground, F. Slayground, the mods' Frontier and Elzelion arenas): no small monsters there
var noSmallStage = map[int]bool{9: true, 10: true, 15: true, 70: true, 71: true}

const (
	farcaster     = 77
	hatFarcasters = 3 // a random Hunt-A-Thon's box: some maps have no way back to camp
)

// the box's groups with at least hatFarcasters Farcasters from the start (a slot each: a hunter carries one)
func withFarcasters(groups []SupplyGroup) []SupplyGroup {
	out := slices.Clone(groups)
	i := slices.IndexFunc(out, func(g SupplyGroup) bool { return g.Label == 0 })
	if i < 0 {
		out, i = append([]SupplyGroup{{Label: 0}}, out...), 0
	}
	have := 0
	for _, e := range out[i].Items {
		if e.Item == farcaster {
			have += e.Count
		}
	}
	out[i].Items = slices.Clone(out[i].Items)
	for ; have < hatFarcasters; have++ {
		out[i].Items = append(out[i].Items, SupplyItem{farcaster, 1})
	}
	return out
}

// give a random Hunt-A-Thon its Farcasters: its usual box, plus them
func (m *Maker) addFarcasters(s *Spec) error {
	probe := *s
	probe.Supply, probe.Bosses = nil, slices.Clone(s.Bosses)
	b, err := m.build(&probe)
	if err != nil {
		return err
	}
	g := groupsOf(b.supp)
	if s.Sub == nil {
		g = shownGroups(g)
	}
	s.Supply = withFarcasters(g)
	return nil
}

// which monsters (by place in the list) come in at the same moment with this spawn type: type 8 starts with two and
// then brings one for one that falls; the others come in groups
func arrivals(spawn, n int) [][]int {
	var sizes []int
	if spawn == 8 {
		sizes = []int{2, 1, 1, 1}
	} else if t := spawnSplits(); spawn >= 0 && spawn < len(t) {
		sizes = t[spawn]
	}
	var out [][]int
	k := 0
	for _, w := range sizes {
		var wave []int
		for ; w > 0 && k < n; w, k = w-1, k+1 {
			wave = append(wave, k)
		}
		if len(wave) > 0 {
			out = append(out, wave)
		}
	}
	return out
}

// Monsters of a Hunt all that come in together start in different areas: a clashing one is moved (s.Bosses[k].Area).
// Where the map has only one area they come in one at a time instead. (A monster's second body, as Ahtal-Neset, is
// part of it.)
func (m *Maker) spreadAreas(s *Spec, note func(string, ...any)) error {
	if s.Objective != "all" || s.Arena != 0 {
		return nil
	}
	together := func(spawn int) bool {
		for _, w := range arrivals(spawn, len(s.Bosses)) {
			own := 0
			for _, k := range w {
				if !isPartner(s.Bosses, k) && !s.Bosses[k].mate {
					own++
				}
			}
			if own > 1 {
				return true
			}
		}
		return false
	}
	if !together(s.Spawn) {
		return nil
	}
	areas := m.cat.stageAreas(s.Stage)
	if len(areas) < 2 {
		startOnly := slices.ContainsFunc(s.Bosses, func(b Boss) bool { return modStartOnly[b.Em] })
		_, _, ka := kaLast(s.Bosses)
		if together(0) || ka || startOnly {
			return errors.New("these monsters have to come in together, and two can't start in the same area: choose a map with more than one area")
		}
		s.Spawn = 0
		note("this map has one area and two monsters can't start in it at once: they come in one at a time")
		return nil
	}
	for _, w := range arrivals(s.Spawn, len(s.Bosses)) {
		taken := map[int]bool{}
		for _, k := range w {
			if isPartner(s.Bosses, k) || s.Bosses[k].mate {
				continue
			}
			em := s.Bosses[k].Em
			a := s.Bosses[k].Area
			if a == 0 {
				a = m.cat.usualArea(s.Stage, em)
			}
			if a == 0 || taken[a] {
				free := 0
				for _, x := range append(m.cat.ownAreas(s.Stage, em), areas...) {
					if !taken[x] {
						free = x
						break
					}
				}
				if free == 0 {
					return fmt.Errorf("no area is left for %s on this map", m.names.monster(em, "eng"))
				}
				if a != 0 {
					note("%s starts in area %d: two monsters can't start in the same area at once", m.names.monster(em, "eng"), free)
				}
				a = free
			}
			s.Bosses[k].Area, taken[a] = a, true
		}
	}
	return nil
}
