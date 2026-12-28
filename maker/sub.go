package main

// Subquests: hunt one of the quest's other monsters, wound a monster's part, or mount and topple a monster. The
// choices are the game's own (questData +0x29 {u8 type, u16 target, u16 count}; for a wound the count picks the
// part), each with a game quest's wording and its subquest reward table (questLink 12).

import (
	"fmt"
	"slices"
	"sort"
)

const (
	subHunt  = 1
	subWound = 8
	subMount = 9
)

type SubQuest struct {
	Type   int `json:"type"`
	Em     int `json:"em"`
	Count  int `json:"count"`
	Money  int `json:"money"`
	Points int `json:"points"` // Wycademy points
	HRP    int `json:"hrp"`
}

type SubOption struct {
	SubQuest
	Label string `json:"label"`
	text  map[string]string
	rem   string
}

type subKey struct{ typ, em, count int }

// the game's quests with each subquest, the quest's rank first
func (m *Maker) subSources(rank int) (map[subKey][]*QuestRec, []*QuestRec) {
	by := map[subKey][]*QuestRec{}
	var all []*QuestRec
	for _, r := range m.ix.Quests {
		q := r.QD
		if t := q.u8(0x29); r.Src == "game" && (t == subHunt || t == subWound || t == subMount) {
			all = append(all, r)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		a, b := rankTier(all[i].QD) == rank, rankTier(all[j].QD) == rank
		if a != b {
			return a
		}
		return all[i].QD.ID() < all[j].QD.ID()
	})
	for _, r := range all {
		k := subKey{r.QD.u8(0x29), r.QD.u16(0x2a), r.QD.u16(0x2c)}
		by[k] = append(by[k], r)
	}
	return by, all
}

func questLine(r *QuestRec, i int) map[string]string {
	t, _, err := questTexts(r.File, r.QD.ID())
	if err != nil || t["eng"] == nil || len(t["eng"]) <= i || !validText(t["eng"][i]) || t["eng"][i] == "None" {
		return nil
	}
	out := map[string]string{}
	for _, l := range langs {
		out[l] = t["eng"][i]
		if v := t[l]; len(v) > i && validText(v[i]) {
			out[l] = v[i]
		}
	}
	return out
}

// the monsters of the quest a hunter can be asked to hunt besides its target
func otherMonsters(s *Spec) []int {
	var out []int
	for i, b := range s.Bosses {
		switch {
		case s.Objective == "huntathon":
		case s.Objective != "all" && (i == 0 || b.Em == s.Bosses[0].Em):
		case !slices.Contains(out, b.Em):
			out = append(out, b.Em)
		}
	}
	return out
}

func (m *Maker) subOptions(s *Spec) []SubOption {
	out := []SubOption{}
	if s.Arena != 0 || len(s.Bosses) == 0 {
		return out
	}
	rank := rankOfStar(s.Star)
	by, all := m.subSources(rank)
	// the money and points: the same subquest's at this rank, else one of its kind at this rank. The item rewards:
	// only a subquest's about a monster of this quest; else plain ones, so that no other monster's materials come out
	add := func(k subKey, text map[string]string, same []*QuestRec) {
		var src *QuestRec
		rem := ""
		for _, r := range same {
			if rankTier(r.QD) != rank {
				continue
			}
			if k.typ != subMount { // (the subquest names its monster)
				src, rem = r, r.Link[12]
				break
			}
			if t := r.QD.Target1(); slices.ContainsFunc(s.Bosses, func(b Boss) bool { return b.Em == t }) {
				src, rem = r, r.Link[12]
				break
			}
			if src == nil {
				src = r
			}
		}
		if rem == "" || rem == "rem_000000" {
			if p := m.cat.plainRewards(s.Star); p != nil {
				rem = p.Link[8]
			} else {
				rem = ownRem
			}
		}
		if src == nil {
			var kind []*QuestRec
			for _, r := range all {
				if r.QD.u8(0x29) == k.typ && rankTier(r.QD) == rank {
					kind = append(kind, r)
				}
			}
			if len(kind) == 0 {
				return
			}
			sort.SliceStable(kind, func(i, j int) bool { return kind[i].QD.u32(0x3d) < kind[j].QD.u32(0x3d) })
			src = kind[len(kind)/2]
		}
		out = append(out, SubOption{SubQuest: SubQuest{k.typ, k.em, k.count, src.QD.u32(0x3d), src.QD.u32(0x49), src.QD.u32(0x51)},
			Label: text["eng"], text: text, rem: rem})
	}
	keys := make([]subKey, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].em != keys[j].em {
			return keys[i].em < keys[j].em
		}
		return keys[i].count < keys[j].count
	})
	text := func(k subKey) map[string]string {
		for _, r := range by[k] {
			if t := questLine(r, 6); t != nil {
				return t
			}
		}
		return nil
	}
	for _, em := range otherMonsters(s) {
		k := subKey{subHunt, em, 1}
		t := text(k)
		if t == nil { // (no game quest has it: the line of a quest to hunt it)
			t = m.objectiveText(&Spec{Star: s.Star, Objective: "hunt", Bosses: []Boss{{Em: em}}})
			if t["eng"] == "" {
				continue
			}
		}
		add(k, t, by[k])
	}
	seen := []int{}
	for _, b := range s.Bosses {
		if slices.Contains(seen, b.Em) {
			continue
		}
		seen = append(seen, b.Em)
		for _, k := range keys {
			if k.typ == subWound && k.em == b.Em {
				if t := text(k); t != nil {
					add(k, t, by[k])
				}
			}
		}
	}
	for _, k := range keys {
		if k.typ == subMount && k.em == 0 && !noMountStage[s.Stage] {
			if t := text(k); t != nil {
				add(k, t, by[k])
			}
		}
	}
	return out
}

func (m *Maker) checkSub(s *Spec) (*SubOption, error) {
	if s.Arena != 0 || s.Sub == nil || s.Sub.Type == 0 {
		return nil, nil
	}
	for _, o := range m.subOptions(s) {
		if o.Type == s.Sub.Type && o.Em == s.Sub.Em && o.Count == s.Sub.Count {
			o.Money = clampInt(s.Sub.Money, 0, 9999999)
			o.Points = clampInt(s.Sub.Points, 0, 99999)
			o.HRP = clampInt(s.Sub.HRP, 0, 99999)
			return &o, nil
		}
	}
	return nil, fmt.Errorf("the subquest doesn't fit this quest's monsters: choose it again")
}

// the quest's delivery conditions (+0x58 and +0x5e: {u8 label, u8 type, u16 target, u16 count}) for your box: one for
// each delivery with something in it (a label is its condition), two at most
func setDeliveries(q *QD, s *Spec, groups []SupplyGroup) error {
	hat := s.Objective == "huntathon"
	var labels []int
	for _, g := range groups {
		if g.Label != 0 && len(g.Items) > 0 && !(hat && g.Label == 2) && !slices.Contains(labels, g.Label) {
			labels = append(labels, g.Label)
		}
	}
	sort.Ints(labels)
	slots := []int{0x58, 0x5e}
	if hat { // (the second is the Paw Pass Ticket's, set already)
		slots = slots[:1]
		if len(labels) > 1 {
			return fmt.Errorf("a Hunt-A-Thon has one delivery besides the Paw Pass Ticket's")
		}
	} else if len(labels) > 2 {
		return fmt.Errorf("a quest has two deliveries at most")
	}
	for _, o := range slots {
		for i := o; i < o+6; i++ {
			q.set8(i, 0)
		}
	}
	for i, l := range labels {
		o := slots[i]
		q.set8(o, l)
		q.set8(o+1, l)
	}
	return nil
}

// delivery 2 is the Paw Pass Ticket's: in any other quest, what you put in it comes later in the quest instead
func noHuntDelivery(groups []SupplyGroup) []SupplyGroup {
	var moved []SupplyItem
	out := slices.DeleteFunc(slices.Clone(groups), func(g SupplyGroup) bool {
		if g.Label == 2 {
			moved = append(moved, g.Items...)
		}
		return g.Label == 2
	})
	if len(moved) == 0 {
		return out
	}
	if i := slices.IndexFunc(out, func(g SupplyGroup) bool { return g.Label == 1 }); i >= 0 {
		out[i].Items = append(slices.Clone(out[i].Items), moved...)
		return out
	}
	return append(out, SupplyGroup{1, moved})
}
