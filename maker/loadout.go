package main

// An Arena quest's loadouts as the maker edits them, and their entry in the game's format (cAcPlayerEquip, read by
// main 0x346544): u32 quest ID, a byte, the grades' time limits (seconds) and points (3 u32 each), 5 loadouts of 182
// bytes, 3 bytes. A loadout: weapon type, level, u16 weapon, 3 u16 decorations, the bowgun's attachments, the style,
// 3 u16 Hunter Arts, 14 bytes (the talisman's skills and points; the kinsect's type, level, power, speed and stamina
// each + 1; 5 more), 5 armor pieces {u16 series, level, 3 u16 decorations}, the talisman {u16 name, level, 3 u16
// decorations}, 24 pouch slots {u16 item, count}, 8 ammo or coating slots. The game gives an Arena talisman 3 slots
// (main 0x3c1ce0), so the slots it really has are the maker's: kept after the entry in the .ace ('CQAX', a byte each).

import (
	"encoding/binary"
	"fmt"
	"strings"
)

type ArenaPiece struct {
	Series int    `json:"series"`
	Level  int    `json:"level"`
	Decos  [3]int `json:"decos"`
}

type ArenaSlot struct {
	Item  int `json:"item"`
	Count int `json:"count"`
}

type ArenaCharm struct {
	Kind  int    `json:"kind"` // its name (amuletData: 1 Pawn .. 10 Creator), which says the charm; 0: no talisman
	S1    int    `json:"s1"`
	P1    int    `json:"p1"`
	S2    int    `json:"s2"`
	P2    int    `json:"p2"`
	Slots int    `json:"slots"`
	Decos [3]int `json:"decos"`
}

type ArenaKinsect struct {
	Type  int    `json:"type"`
	Level int    `json:"level"`
	Stats [3]int `json:"stats"` // power, speed, stamina
}

type ArenaSet struct {
	Weapon   int           `json:"weapon"` // its type (7 Great Sword .. 21 Charge Blade)
	WeaponID int           `json:"weaponId"`
	Level    int           `json:"level"`
	WDecos   [3]int        `json:"wdecos"`
	Bowgun   int           `json:"bowgun"` // 0 none, 1 scope, 2 barrel, 3 silencer or shield, 4 scope and barrel, 5 scope and silencer or shield
	Style    int           `json:"style"`
	Arts     [3]int        `json:"arts"`
	SP       int           `json:"sp"` // the art that is SP: 1..3 its place in Arts, 0 none
	Charm    ArenaCharm    `json:"charm"`
	Kinsect  ArenaKinsect  `json:"kinsect"`
	Armor    [5]ArenaPiece `json:"armor"`
	Pouch    [24]ArenaSlot `json:"pouch"`
	Ammo     [8]ArenaSlot  `json:"ammo"`
	Notes    []string      `json:"notes,omitempty"` // what changed from the game's loadout to make it one the game allows
}

type Loadout struct {
	Times  [3]int      `json:"times"` // grades A, B and C: the time to beat, in seconds
	Points [3]int      `json:"points"`
	Sets   [5]ArenaSet `json:"sets"`
}

const (
	aceEntry = 942
	aceSet   = 182
	aceSP    = 939 // 3 bytes (main 0x3c1e70): for art place k, bit s: loadout s has it as SP
)

// slots: the talismans' slots from our .ace (nil: unknown, -1)
func decodeEntry(e []byte, slots []byte) *Loadout {
	l := &Loadout{}
	u32 := func(o int) int { return int(binary.LittleEndian.Uint32(e[o:])) }
	u16 := func(o int) int { return int(binary.LittleEndian.Uint16(e[o:])) }
	for k := 0; k < 3; k++ {
		l.Times[k], l.Points[k] = u32(5+4*k), u32(17+4*k)
	}
	for s := 0; s < 5; s++ {
		o := 29 + aceSet*s
		x := &l.Sets[s]
		x.Weapon, x.Level, x.WeaponID = int(e[o]), int(e[o+1]), u16(o+2)
		for k := 0; k < 3; k++ {
			x.WDecos[k], x.Arts[k] = u16(o+4+2*k), u16(o+12+2*k)
		}
		x.Bowgun, x.Style = int(e[o+10]), int(e[o+11])
		for k := 2; k >= 0; k-- {
			if e[aceSP+k]>>s&1 != 0 {
				x.SP = k + 1
			}
		}
		b := e[o+18:]
		x.Charm.S1, x.Charm.P1, x.Charm.S2, x.Charm.P2 = int(b[0]), int(int8(b[1])), int(b[2]), int(int8(b[3]))
		x.Kinsect.Type, x.Kinsect.Level = int(b[4]), int(b[5])
		for k := 0; k < 3; k++ {
			x.Kinsect.Stats[k] = max(int(b[6+k])-1, 0)
		}
		for p := 0; p < 5; p++ {
			q := o + 32 + 9*p
			x.Armor[p].Series, x.Armor[p].Level = u16(q), int(e[q+2])
			for k := 0; k < 3; k++ {
				x.Armor[p].Decos[k] = u16(q + 3 + 2*k)
			}
		}
		x.Charm.Kind = u16(o + 77)
		for k := 0; k < 3; k++ {
			x.Charm.Decos[k] = u16(o + 80 + 2*k)
		}
		x.Charm.Slots = -1
		if s < len(slots) {
			x.Charm.Slots = int(slots[s])
		}
		for k := 0; k < 24; k++ {
			x.Pouch[k] = ArenaSlot{u16(o + 86 + 3*k), int(e[o+88+3*k])}
		}
		for k := 0; k < 8; k++ {
			x.Ammo[k] = ArenaSlot{u16(o + 158 + 3*k), int(e[o+160+3*k])}
		}
	}
	return l
}

// the entry for this loadout: base's bytes (those the maker doesn't edit) with ours over them
func encodeEntry(base []byte, id int, l *Loadout) []byte {
	e := append([]byte(nil), base...)
	put32 := func(o, v int) { binary.LittleEndian.PutUint32(e[o:], uint32(v)) }
	put16 := func(o, v int) { binary.LittleEndian.PutUint16(e[o:], uint16(v)) }
	put32(0, id)
	for k := 0; k < 3; k++ {
		put32(5+4*k, l.Times[k])
		put32(17+4*k, l.Points[k])
	}
	e[aceSP], e[aceSP+1], e[aceSP+2] = 0, 0, 0
	for s := 0; s < 5; s++ {
		o := 29 + aceSet*s
		x := &l.Sets[s]
		if x.SP > 0 && x.SP <= 3 && x.Arts[x.SP-1] != 0 {
			e[aceSP+x.SP-1] |= 1 << s
		}
		e[o], e[o+1] = byte(x.Weapon), byte(x.Level)
		put16(o+2, x.WeaponID)
		for k := 0; k < 3; k++ {
			put16(o+4+2*k, x.WDecos[k])
			put16(o+12+2*k, x.Arts[k])
		}
		e[o+10], e[o+11] = byte(x.Bowgun), byte(x.Style)
		b := o + 18
		e[b], e[b+1], e[b+2], e[b+3] = byte(x.Charm.S1), byte(int8(x.Charm.P1)), byte(x.Charm.S2), byte(int8(x.Charm.P2))
		e[b+4], e[b+5] = byte(x.Kinsect.Type), byte(x.Kinsect.Level)
		for k := 0; k < 3; k++ {
			e[b+6+k] = 0
			if x.Kinsect.Type != 0 {
				e[b+6+k] = byte(x.Kinsect.Stats[k] + 1)
			}
		}
		for p := 0; p < 5; p++ {
			q := o + 32 + 9*p
			put16(q, x.Armor[p].Series)
			e[q+2] = byte(x.Armor[p].Level)
			for k := 0; k < 3; k++ {
				put16(q+3+2*k, x.Armor[p].Decos[k])
			}
		}
		put16(o+77, x.Charm.Kind)
		for k := 0; k < 3; k++ {
			put16(o+80+2*k, x.Charm.Decos[k])
		}
		for k := 0; k < 24; k++ {
			put16(o+86+3*k, x.Pouch[k].Item)
			e[o+88+3*k] = byte(x.Pouch[k].Count)
		}
		for k := 0; k < 8; k++ {
			put16(o+158+3*k, x.Ammo[k].Item)
			e[o+160+3*k] = byte(x.Ammo[k].Count)
		}
	}
	return e
}

// a game entry (or one of ours from an earlier version) as a loadout the game allows: its talismans made legal
func (g *Gear) fromGame(e []byte, slots []byte) *Loadout {
	l := decodeEntry(e, slots)
	for s := range l.Sets {
		x := &l.Sets[s]
		for p := range x.Armor {
			if x.Armor[p].Series == 0 {
				x.Armor[p] = ArenaPiece{} // (the game ignores the rest)
			}
		}
		n := 0
		for k := 0; k < 3; k++ {
			n += int(e[aceSP+k]>>s) & 1
		}
		if n > 1 {
			x.Notes = append(x.Notes, "Hunter Arts: only the first of its SP arts is kept (the maker allows one)")
		}
		c, note := g.fixCharm(x.Charm)
		x.Charm = c
		if note != "" {
			x.Notes = append(x.Notes, note)
		}
		var gone []string // (items a loadout no longer carries: monster parts and the like)
		for k, it := range x.Pouch {
			if it.Item != 0 && g.item[it.Item] == nil {
				gone = append(gone, g.itemName(it.Item))
				x.Pouch[k] = ArenaSlot{}
			}
		}
		if len(gone) > 0 {
			x.Notes = append(x.Notes, "Item pouch: "+strings.Join(gone, ", ")+" taken out (only items a hunter can use or combine)")
		}
	}
	return l
}

var partNames = [5]string{"head", "chest", "arms", "waist", "legs"}

// nil when the game allows every loadout as it is (minutes: the quest's time)
func (g *Gear) checkLoadout(l *Loadout, minutes int) error {
	for k := range l.Times { // (a number past its range: the range's end; the order is the user's to set)
		l.Times[k] = clampInt(l.Times[k], 1, minutes*60)
	}
	for k := range l.Points {
		l.Points[k] = clampInt(l.Points[k], 0, 9999)
	}
	if l.Times[0] <= 0 || l.Times[0] > l.Times[1] || l.Times[1] > l.Times[2] {
		return fmt.Errorf("Arena grades: the times must be A ≤ B ≤ C, and A more than 0")
	}
	if l.Times[2] > minutes*60 {
		return fmt.Errorf("Arena grades: grade C's time (%d:%02d) is longer than the quest (%d minutes)", l.Times[2]/60, l.Times[2]%60, minutes)
	}
	for _, p := range l.Points {
		if p < 0 || p > 9999 {
			return fmt.Errorf("Arena grades: points go from 0 to 9999")
		}
	}
	for s := range l.Sets {
		x := &l.Sets[s]
		bad := func(f string, a ...any) error { return fmt.Errorf("Loadout %d: %s", s+1, fmt.Sprintf(f, a...)) }
		if _, ok := weaponTables[x.Weapon]; !ok {
			return bad("no weapon")
		}
		w := g.weapon[x.Weapon][x.WeaponID]
		if w == nil {
			return bad("weapon %d is not one of the game's", x.WeaponID)
		}
		slots := -1
		for _, lv := range w.Levels {
			if lv[0] == x.Level {
				slots = lv[1]
			}
		}
		if slots < 0 {
			return bad("%s has no level %d", w.Names[0], x.Level)
		}
		if n, err := g.decoSize(x.WDecos); err != nil || n > slots {
			return bad("the weapon's decorations need more than its %d slot%s", slots, plural(slots))
		}
		if x.Bowgun < 0 || x.Bowgun > 5 || x.Bowgun != 0 && x.Weapon != 11 && x.Weapon != 13 {
			return bad("attachments are for bowguns")
		}
		if x.Style < 0 || x.Style >= len(g.Styles) {
			return bad("no such style")
		}
		groups := map[int]bool{}
		n := 0
		for _, id := range x.Arts {
			if id == 0 {
				continue
			}
			a := g.art[id]
			if a == nil || a.Weapon != 0 && a.Weapon != x.Weapon {
				return bad("Hunter Art %d is not one of this weapon's", id)
			}
			if groups[a.Group] {
				return bad("%s twice", a.Name)
			}
			groups[a.Group] = true
			n++
		}
		if n > g.Styles[x.Style].Arts {
			return bad("%s Style allows %d Hunter Art%s", g.Styles[x.Style].Name, g.Styles[x.Style].Arts, plural(g.Styles[x.Style].Arts))
		}
		if x.SP < 0 || x.SP > 3 || x.SP > 0 && x.Arts[x.SP-1] == 0 {
			return bad("the SP art is not one of its Hunter Arts")
		}
		if err := g.charmLegal(x.Charm); err != nil {
			return bad("talisman: %v", err)
		}
		if x.Weapon == 20 {
			k := g.kinsect[x.Kinsect.Type]
			if k == nil {
				return bad("the Insect Glaive needs a kinsect")
			}
			x.Kinsect.Level = clampInt(x.Kinsect.Level, k.MinLv, 12)
			for i := range x.Kinsect.Stats {
				x.Kinsect.Stats[i] = clampInt(x.Kinsect.Stats[i], 0, 15)
			}
		} else if x.Kinsect != (ArenaKinsect{}) {
			return bad("a kinsect is for the Insect Glaive")
		}
		for p, a := range x.Armor {
			if a.Series == 0 {
				if a.Level != 0 || a.Decos != [3]int{} {
					return bad("decorations without a %s piece", partNames[p])
				}
				continue
			}
			r := g.armor[a.Series]
			if r == nil || r.Names[p] == "" {
				return bad("armor series %d has no %s piece", a.Series, partNames[p])
			}
			if r.Sex != 3 {
				return bad("%s is for one gender only: the hunter taking the loadout may be the other", r.Names[p])
			}
			if isGunner(x.Weapon) && r.Who&2 == 0 || !isGunner(x.Weapon) && r.Who&1 == 0 {
				return bad("%s is not for this weapon (Blademaster or Gunner armor)", r.Names[p])
			}
			x.Armor[p].Level = clampInt(a.Level, 1, r.MaxLv)
			if n, err := g.decoSize(a.Decos); err != nil || n > r.Slots[p] {
				return bad("%s's decorations need more than its %d slot%s", r.Names[p], r.Slots[p], plural(r.Slots[p]))
			}
		}
		for k := range x.Pouch { // (an item's count past its range: 1 or the most the pouch holds)
			x.Pouch[k] = g.clampSlot(x.Pouch[k])
		}
		for k := range x.Ammo {
			x.Ammo[k] = g.clampSlot(x.Ammo[k])
		}
		for _, it := range x.Pouch {
			if err := g.checkSlot(it, 0); err != nil {
				return bad("item pouch: %v", err)
			}
		}
		ammo := -1
		switch x.Weapon {
		case 11, 13:
			ammo = 1
		case 17:
			ammo = 4
		}
		for _, it := range x.Ammo {
			if ammo < 0 && it.Item != 0 {
				return bad("ammo and coatings are for bowguns and bows")
			}
			if err := g.checkSlot(it, ammo); err != nil {
				return bad("ammo pouch: %v", err)
			}
		}
	}
	return nil
}

func (g *Gear) clampSlot(s ArenaSlot) ArenaSlot {
	if it := g.item[s.Item]; it != nil {
		s.Count = clampInt(s.Count, 1, it.Max)
	}
	return s
}

func (g *Gear) checkSlot(s ArenaSlot, typ int) error {
	if s.Item == 0 {
		if s.Count != 0 {
			return fmt.Errorf("a count without an item")
		}
		return nil
	}
	it := g.item[s.Item]
	if it == nil || it.Type != typ {
		return fmt.Errorf("item %d doesn't go there", s.Item)
	}
	if s.Count < 1 || s.Count > it.Max {
		return fmt.Errorf("%s: 1 to %d", it.Name, it.Max)
	}
	return nil
}
