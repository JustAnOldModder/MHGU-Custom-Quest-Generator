package main

// The Arena loadout editor's data: the game's gear tables (resident.arc table\..., each a float version, a u32 count,
// then fixed-size records) and their English names (resident_eng.arc eng\table\..._eng, string tables). Vanilla gear.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

type GWeapon struct {
	ID     int      `json:"id"`     // the base (a loadout's weapon ID)
	Names  []string `json:"names"`  // its names: from level 1, from F2, from F2+N2
	F2     int      `json:"f2"`     // the first level with the second name (0: one name)
	N2     int      `json:"n2"`     // how many levels have the second name
	Levels [][2]int `json:"levels"` // {level, slots}
}

type GArmor struct {
	ID    int       `json:"id"`
	Names [5]string `json:"names"` // head, chest, arms, waist, legs ("" when the series has no such piece)
	Who   int       `json:"who"`   // bit 1 Blademaster, bit 2 Gunner
	Sex   int       `json:"sex"`   // bit 1 male, bit 2 female
	Rare  int       `json:"rare"`
	MaxLv int       `json:"maxLv"`
	Slots [5]int    `json:"slots"`
}

type GDeco struct {
	ID     int      `json:"id"` // its item
	Name   string   `json:"name"`
	Size   int      `json:"size"`
	Skills [][2]int `json:"skills"` // {skill tree, points}
}

type GItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type int    `json:"type"` // 0 items, 1 ammo, 4 coatings
	Max  int    `json:"max"`
}

type GArt struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Group  int    `json:"group"`  // I, II and III of an art share one
	Weapon int    `json:"weapon"` // the weapon type that has it (0: every weapon)
}

type GStyle struct {
	Name string `json:"name"`
	Arts int    `json:"arts"` // Hunter Arts it allows (main 0x1628430)
}

// a charm (Mystery, Shining, Timeworn, Enduring) as sMakeAmulet (main 0x14bba8) appraises it
type GCharm struct {
	Name   string   `json:"name"`
	Chance int      `json:"chance"` // a second skill unless (random % 100) < this
	S1     [][3]int `json:"s1"`     // {skill tree, min, max}
	S2     [][3]int `json:"s2"`
	Slots  [][4]int `json:"slots"` // per value 0..20: the chances of 0, 1, 2 and 3 slots
}

type GKinsect struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Class int    `json:"class"` // 1 cutting, 2 blunt
	MinLv int    `json:"minLv"`
	Base  [3]int `json:"base"` // power, speed, stamina
}

type Gear struct {
	Skills   []string          `json:"skills"`
	Weapons  map[int][]GWeapon `json:"weapons"` // by weapon type (7 Great Sword .. 21 Charge Blade)
	Armor    []GArmor          `json:"armor"`
	Decos    []GDeco           `json:"decos"`
	Items    []GItem           `json:"items"`
	Arts     []GArt            `json:"arts"`
	Styles   []GStyle          `json:"styles"`
	Charms   []GCharm          `json:"charms"`
	Kinds    []string          `json:"kinds"` // talisman names (amuletData): 0 none, 1 Pawn .. 10 Creator
	Kinsects []GKinsect        `json:"kinsects"`

	weapon    map[int]map[int]*GWeapon
	armor     map[int]*GArmor
	deco      map[int]*GDeco
	item      map[int]*GItem
	itemNames []string    // every item's name, by ID (those no loadout carries too)
	itemMax   []int       // the most of each a hunter carries, by ID
	SupplyMax map[int]int `json:"supplyMax"` // that for the supply items no pouch list has
	art       map[int]*GArt
	kinsect   map[int]*GKinsect
}

// the weapon types: equipment type -> its tables' number (weaponNN), level record size and where its slots are
var weaponTables = map[int][3]int{7: {0, 15, 14}, 8: {1, 15, 14}, 9: {2, 15, 14}, 10: {3, 15, 14}, 11: {4, 100, 10},
	13: {6, 100, 10}, 14: {7, 15, 14}, 15: {8, 17, 16}, 16: {9, 16, 15}, 17: {10, 31, 12}, 18: {11, 17, 16},
	19: {12, 16, 15}, 20: {13, 15, 14}, 21: {14, 17, 16}}

func isGunner(wt int) bool { return wt == 11 || wt == 13 || wt == 17 }

type arcFile struct {
	name string
	b    []byte
	toc  map[string]arcTOC
}

func openArc(p string) (*arcFile, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	toc, err := arcTable(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", p, err)
	}
	a := &arcFile{name: p, b: b, toc: map[string]arcTOC{}}
	for _, t := range toc {
		a.toc[t.Path] = t
	}
	return a, nil
}

func (a *arcFile) records(path string, size int) ([][]byte, error) {
	t, ok := a.toc[path]
	if !ok {
		return nil, fmt.Errorf("%s is not in %s", path, a.name)
	}
	b, err := t.read(a.b)
	if err != nil {
		return nil, err
	}
	if len(b) < 8 {
		return nil, fmt.Errorf("%s: too short", path)
	}
	n := int(binary.LittleEndian.Uint32(b[4:]))
	if n == 0 {
		return nil, nil
	}
	if (len(b)-8)%n != 0 || (size > 0 && (len(b)-8)/n != size) {
		return nil, fmt.Errorf("%s: %d records in %d bytes, not the %d-byte records this maker knows", path, n, len(b)-8, size)
	}
	sz := (len(b) - 8) / n
	out := make([][]byte, n)
	for i := range out {
		out[i] = b[8+i*sz : 8+(i+1)*sz]
	}
	return out, nil
}

func (a *arcFile) strings(path string) ([]string, error) {
	t, ok := a.toc[path]
	if !ok {
		return nil, fmt.Errorf("%s is not in %s", path, a.name)
	}
	b, err := t.read(a.b)
	if err != nil {
		return nil, err
	}
	return gmdStrings(b)
}

func at(s []string, i int) string {
	if i >= 0 && i < len(s) {
		return strings.TrimSpace(s[i])
	}
	return ""
}

func (g *Gear) itemName(id int) string {
	if id >= 0 && id < len(g.itemNames) && g.itemNames[id] != "" {
		return g.itemNames[id]
	}
	return fmt.Sprintf("item %d", id)
}

// the carried items that work from the pouch without being used: Books of Combos 1-5 (combination success),
// Powertalon / Armortalon (Attack / Defense up), Alchemy Earplugs (one roar)
var carriedItems = map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true, 41: true, 43: true, 249: true}

// an item (itemData type 0) an Arena loadout may carry: one the hunter uses (byte 12: potions, bombs, traps,
// whetstones, food, seeds...), a combination ingredient (byte 14) that is no monster material or ore (bytes 28 / 29 its
// material category) and no account item (herbs, mushrooms, berries, fish, Gunpowder, Trap Tool, Empty Phial,
// Powercharm...), or a carried charm or book. Every item of the game's own Arena loadouts is one of these; monster
// parts, ores, bones, tickets, coins and the like are not. Ammo and coatings are types 1 and 4.
func pouchItem(id int, r []byte, desc string) bool {
	switch {
	case carriedItems[id] || r[12] == 1:
		return true
	case r[14] == 1:
		return r[28] == 0 && r[29] == 0 && !strings.Contains(desc, "(Account Item)")
	}
	return false
}

func realName(s string) bool {
	return s != "" && s != "@" && !strings.HasPrefix(s, "---") && !strings.HasPrefix(s, "(") // ("(None)", "(No Item)")
}

func loadGear(in *Install) (*Gear, error) {
	if in.resident == "" || in.residentLang["eng"] == "" {
		return nil, errors.New("the game's resident.arc and resident_eng.arc were not found")
	}
	ra, err := openArc(in.resident)
	if err != nil {
		return nil, err
	}
	ea, err := openArc(in.residentLang["eng"])
	if err != nil {
		return nil, err
	}
	g := &Gear{Weapons: map[int][]GWeapon{}, weapon: map[int]map[int]*GWeapon{}, armor: map[int]*GArmor{},
		deco: map[int]*GDeco{}, item: map[int]*GItem{}, art: map[int]*GArt{}, kinsect: map[int]*GKinsect{}}
	fail := func(err error) (*Gear, error) { return nil, err }

	// skills: skillTypeData_eng, a name and a description per skill tree
	sk, err := ea.strings(`eng\table\skillTypeData_eng`)
	if err != nil {
		return fail(err)
	}
	for i := 0; i < len(sk)/2; i++ {
		g.Skills = append(g.Skills, at(sk, 2*i))
	}

	// weapons: weaponNNBaseData (byte 9 the first level of the second name, byte 10 its levels), weaponNNLevelData
	// (byte 4 the base, 5 the level, the slots where weaponTables says), 3 names and descriptions per base
	for wt, tb := range weaponTables {
		nn := tb[0]
		base, err := ra.records(fmt.Sprintf(`table\weapon%02dBaseData`, nn), 0)
		if err != nil {
			return fail(err)
		}
		lv, err := ra.records(fmt.Sprintf(`table\weapon%02dLevelData`, nn), tb[1])
		if err != nil {
			return fail(err)
		}
		msg, err := ea.strings(fmt.Sprintf(`eng\table\weapon%02dMsgData_eng`, nn))
		if err != nil {
			return fail(err)
		}
		levels := map[int][][2]int{}
		for _, r := range lv {
			levels[int(r[4])] = append(levels[int(r[4])], [2]int{int(r[5]), int(r[tb[2]])})
		}
		g.weapon[wt] = map[int]*GWeapon{}
		list := []GWeapon{}
		for i, r := range base {
			if i == 0 || len(r) < 11 || len(levels[i]) == 0 || !realName(at(msg, 6*i)) {
				continue
			}
			w := GWeapon{ID: i, F2: int(r[9]), N2: int(r[10]), Levels: levels[i]}
			for k := 0; k < 3; k++ {
				w.Names = append(w.Names, at(msg, 6*i+2*k))
			}
			sort.Slice(w.Levels, func(a, b int) bool { return w.Levels[a][0] < w.Levels[b][0] })
			list = append(list, w)
		}
		sort.SliceStable(list, func(a, b int) bool { return list[a].Names[0] < list[b].Names[0] })
		g.Weapons[wt] = list
		for i := range list {
			g.weapon[wt][list[i].ID] = &list[i]
		}
	}

	// armor: armorSeriesData (127 bytes: 6..10 the pieces it has, 13/14 male/female, 15/16 Blademaster/Gunner, 103
	// rarity - 1, 104 + 105 its levels, 108..112 slots), 5 names then 5 descriptions per series
	ar, err := ra.records(`table\armorSeriesData`, 127)
	if err != nil {
		return fail(err)
	}
	an, err := ea.strings(`eng\table\armorSeriesData_eng`)
	if err != nil {
		return fail(err)
	}
	for i, r := range ar {
		a := GArmor{ID: i, Rare: int(r[103]) + 1, MaxLv: int(r[104]) + int(r[105])}
		any := false
		for p := 0; p < 5; p++ {
			if r[6+p] != 0 && realName(at(an, 10*i+p)) {
				a.Names[p] = at(an, 10*i+p)
				any = true
			}
			a.Slots[p] = int(r[108+p])
		}
		if i == 0 || !any {
			continue
		}
		if r[13] != 0 {
			a.Sex |= 1
		}
		if r[14] != 0 {
			a.Sex |= 2
		}
		if r[15] != 0 {
			a.Who |= 1
		}
		if r[16] != 0 {
			a.Who |= 2
		}
		if a.MaxLv < 1 {
			a.MaxLv = 1
		}
		g.Armor = append(g.Armor, a)
	}
	for i := range g.Armor {
		g.armor[g.Armor[i].ID] = &g.Armor[i]
	}

	// items: itemData (44 bytes: byte 4 the type, 6 the most a pouch holds), a name and a description each;
	// decorations: decoData (5 bytes: slots, skill, points, skill, points), one per decoration item in order
	it, err := ra.records(`table\itemData`, 44)
	if err != nil {
		return fail(err)
	}
	in2, err := ea.strings(`eng\table\itemData_eng`)
	if err != nil {
		return fail(err)
	}
	dd, err := ra.records(`table\decoData`, 5)
	if err != nil {
		return fail(err)
	}
	k := 0
	g.itemNames = make([]string, len(it))
	g.itemMax = make([]int, len(it))
	g.SupplyMax = map[int]int{}
	for i, r := range it {
		name := at(in2, 2*i)
		g.itemNames[i] = name
		g.itemMax[i] = int(r[6])
		if supplyOnly[i] {
			g.SupplyMax[i] = max(int(r[6]), 1)
		}
		switch r[4] {
		case 3:
			if k < len(dd) && realName(name) {
				d := dd[k]
				x := GDeco{ID: i, Name: name, Size: int(d[0])}
				for j := 0; j < 2; j++ {
					if t, p := int(d[1+2*j]), int(int8(d[2+2*j])); t != 0 && p != 0 {
						x.Skills = append(x.Skills, [2]int{t, p})
					}
				}
				g.Decos = append(g.Decos, x)
			}
			k++
		case 0, 1, 4:
			if i == 0 || !realName(name) || r[6] == 0 || r[4] == 0 && !pouchItem(i, r, at(in2, 2*i+1)) {
				continue
			}
			g.Items = append(g.Items, GItem{ID: i, Name: name, Type: int(r[4]), Max: int(r[6])})
		}
	}
	for i := range g.Decos {
		g.deco[g.Decos[i].ID] = &g.Decos[i]
	}
	for i := range g.Items {
		g.item[g.Items[i].ID] = &g.Items[i]
	}

	// Hunter Arts: hunterArtsData (25 bytes: u32 at 8 its art, I to III), 4 strings each; arts 1..10 are every
	// weapon's, then 4 arts per weapon table in order (weapon00 .. weapon14, 05 unused)
	ha, err := ra.records(`table\hunterArtsData`, 25)
	if err != nil {
		return fail(err)
	}
	hn, err := ea.strings(`eng\table\hunterArtsData_eng`)
	if err != nil {
		return fail(err)
	}
	for i, r := range ha {
		grp := int(binary.LittleEndian.Uint32(r[8:]))
		name := at(hn, 4*i)
		if i == 0 || grp == 0 || !realName(name) {
			continue
		}
		a := GArt{ID: i, Name: name, Group: grp}
		if grp > 10 {
			a.Weapon = (grp-11)/4 + 7
			if _, ok := weaponTables[a.Weapon]; !ok {
				continue
			}
		}
		g.Arts = append(g.Arts, a)
	}
	for i := range g.Arts {
		g.art[g.Arts[i].ID] = &g.Arts[i]
	}
	g.Styles = []GStyle{{"Guild", 2}, {"Striker", 3}, {"Aerial", 1}, {"Adept", 1}, {"Alchemy", 3}, {"Valor", 1}}

	// talismans: per charm its skill tables (amuletSkillData 2t, 2t+1: u16 skill, s8 min, s8 max) and slot table
	// (amuletSlotData t: the chances of 0..3 slots per value), the talisman names (amuletData_eng)
	for t := 0; t < 4; t++ {
		c := GCharm{Name: at(in2, 2*(0x161+t)), Chance: 100} // (Mystery: one skill)
		if t > 0 {
			c.Chance = 35 - 10*(t-1) // Shining 35, Timeworn 25, Enduring 15
		}
		for j, dst := range []*[][3]int{&c.S1, &c.S2} {
			rs, err := ra.records(fmt.Sprintf(`table\amuletSkillData%02d`, 2*t+j), 4)
			if err != nil {
				return fail(err)
			}
			for _, r := range rs {
				*dst = append(*dst, [3]int{int(binary.LittleEndian.Uint16(r)), int(int8(r[2])), int(int8(r[3]))})
			}
		}
		rs, err := ra.records(fmt.Sprintf(`table\amuletSlotData%02d`, t), 4)
		if err != nil {
			return fail(err)
		}
		if len(rs) != 21 {
			return fail(fmt.Errorf(`table\amuletSlotData%02d: %d rows, not 21`, t, len(rs)))
		}
		for _, r := range rs {
			c.Slots = append(c.Slots, [4]int{int(r[0]), int(r[1]), int(r[2]), int(r[3])})
		}
		g.Charms = append(g.Charms, c)
	}
	kn, err := ea.strings(`eng\table\amuletData_eng`)
	if err != nil {
		return fail(err)
	}
	for i := 0; i <= 10; i++ {
		g.Kinds = append(g.Kinds, at(kn, 2*i))
	}

	// kinsects: insectData (47 bytes: byte 4 cutting 1 or blunt 2, 8 its name, 13 its lowest level, 14..16 power,
	// speed and stamina)
	ks, err := ra.records(`table\insectData`, 47)
	if err != nil {
		return fail(err)
	}
	kname, err := ea.strings(`eng\table\insectData_eng`)
	if err != nil {
		return fail(err)
	}
	for i, r := range ks {
		if i == 0 {
			continue
		}
		name := at(kname, int(r[8]))
		if !realName(name) {
			name = fmt.Sprintf("Kinsect %d", i)
		}
		x := GKinsect{ID: i, Name: name, Class: int(r[4]), MinLv: int(r[13]), Base: [3]int{int(r[14]), int(r[15]), int(r[16])}}
		if x.MinLv < 1 {
			x.MinLv = 1
		}
		g.Kinsects = append(g.Kinsects, x)
	}
	for i := range g.Kinsects {
		g.kinsect[g.Kinsects[i].ID] = &g.Kinsects[i]
	}
	return g, nil
}

// ---- talismans: what sMakeAmulet can make ----------------------------------------------------------------------
// The game appraises a charm with its xorshift random numbers (main 0x7cc110), one per choice, so every combination
// its choices allow can come out: skill 1 any of the charm's first table with points min..max; a second skill
// (unless random % 100 < its chance) any of the second table with points min..max, none when 0 or the first
// skill's; the value v = p1 / (max1 / 10) + (p2 >= 0 ? p2 / (max2 / 10) : 0) in floats, 0..20, picks the slot
// table's row (its whole part) and the name with the slots: v + 2 x slots below 8, below 13, else (Mystery: Pawn,
// Bishop; Shining: Knight, Rook; Timeworn: Queen, King, Dragon; Enduring: Hero, Legend, Creator).

// the charm a talisman name comes from (-1: none)
func charmOfKind(kind int) int {
	switch {
	case kind == 1 || kind == 2:
		return 0
	case kind == 3 || kind == 4:
		return 1
	case kind >= 5 && kind <= 7:
		return 2
	case kind >= 8 && kind <= 10:
		return 3
	}
	return -1
}

func find3(l [][3]int, tree int) ([3]int, bool) {
	for _, e := range l {
		if e[0] == tree {
			return e, true
		}
	}
	return [3]int{}, false
}

// the talisman's value (unclamped as the game sums it in floats, then clamped to 0..20)
func charmValue(p1, max1, p2, max2 int, two bool) float32 {
	v := float32(0)
	if p1 >= 0 {
		v = float32(v + float32(float32(p1)/float32(float32(max1)/10)))
	}
	if two && p2 >= 0 {
		v = float32(v + float32(float32(p2)/float32(float32(max2)/10)))
	}
	if v < 0 {
		v = 0
	}
	if v > 20 {
		v = 20
	}
	return v
}

func charmKind(t int, v float32, slots int) int {
	s := float32(v + float32(2*slots))
	switch t {
	case 0:
		if s < 8 {
			return 1
		}
		return 2
	case 1:
		if s < 8 {
			return 3
		}
		return 4
	case 2:
		if s >= 13 {
			return 7
		}
		if s < 8 {
			return 5
		}
		return 6
	case 3:
		if s >= 13 {
			return 10
		}
		if s < 8 {
			return 8
		}
		return 9
	}
	return 0
}

// the slot counts a charm can give a talisman of value v
func (g *Gear) charmSlots(t int, v float32) []int {
	row := g.Charms[t].Slots[int(v)]
	out := []int{}
	for k := 0; k < 4; k++ {
		if row[k] > 0 {
			out = append(out, k)
		}
	}
	return out
}

func (g *Gear) decoSize(ids [3]int) (int, error) {
	n := 0
	for _, id := range ids {
		if id == 0 {
			continue
		}
		d := g.deco[id]
		if d == nil {
			return 0, fmt.Errorf("item %d is not a decoration", id)
		}
		n += d.Size
	}
	return n, nil
}

func (g *Gear) skill(t int) string {
	if t > 0 && t < len(g.Skills) && g.Skills[t] != "" {
		return g.Skills[t]
	}
	return fmt.Sprintf("skill %d", t)
}

func (g *Gear) charmText(c ArenaCharm) string {
	if c.S1 == 0 {
		return "none"
	}
	s := fmt.Sprintf("%s %+d", g.skill(c.S1), c.P1)
	if c.S2 != 0 {
		s += fmt.Sprintf(", %s %+d", g.skill(c.S2), c.P2)
	}
	return s
}

// nil when the game can make this talisman (with these decorations in its slots)
func (g *Gear) charmLegal(c ArenaCharm) error {
	if c.Kind == 0 {
		if c.S1 != 0 || c.S2 != 0 || c.Decos != [3]int{} {
			return errors.New("a talisman without a name")
		}
		return nil
	}
	t := charmOfKind(c.Kind)
	if t < 0 {
		return fmt.Errorf("talisman name %d is not one of the game's", c.Kind)
	}
	ch := g.Charms[t]
	e1, ok := find3(ch.S1, c.S1)
	if !ok {
		return fmt.Errorf("a %s never has %s as its first skill", ch.Name, g.skill(c.S1))
	}
	if c.P1 < e1[1] || c.P1 > e1[2] || c.P1 == 0 {
		return fmt.Errorf("a %s gives %s %+d to %+d", ch.Name, g.skill(c.S1), e1[1], e1[2])
	}
	two := c.S2 != 0
	var e2 [3]int
	if two {
		if ch.Chance >= 100 {
			return fmt.Errorf("a %s has one skill", ch.Name)
		}
		if e2, ok = find3(ch.S2, c.S2); !ok {
			return fmt.Errorf("a %s never has %s as its second skill", ch.Name, g.skill(c.S2))
		}
		if c.S2 == c.S1 {
			return errors.New("the same skill twice")
		}
		if c.P2 < e2[1] || c.P2 > e2[2] || c.P2 == 0 {
			return fmt.Errorf("a %s gives %s %+d to %+d as its second skill", ch.Name, g.skill(c.S2), e2[1], e2[2])
		}
	} else if c.P2 != 0 {
		return errors.New("points for a second skill it doesn't have")
	}
	v := charmValue(c.P1, e1[2], c.P2, e2[2], two)
	ok = false
	for _, k := range g.charmSlots(t, v) {
		ok = ok || k == c.Slots
	}
	if !ok {
		return fmt.Errorf("a %s with %s never has %d slots", ch.Name, g.charmText(c), c.Slots)
	}
	if k := charmKind(t, v, c.Slots); k != c.Kind {
		return fmt.Errorf("that talisman is a %s, not a %s", at(g.Kinds, k), at(g.Kinds, c.Kind))
	}
	n, err := g.decoSize(c.Decos)
	if err != nil {
		return err
	}
	if n > c.Slots {
		return fmt.Errorf("decorations for %d slots in a talisman with %d", n, c.Slots)
	}
	return nil
}

// the nearest talisman the game can make (the game's Arena loadouts have some it can't), and what changed: of the
// charms that have its skills (else its second skill first, else its first alone), the one that changes it least
func (g *Gear) fixCharm(c ArenaCharm) (ArenaCharm, string) {
	was := c
	if c.S1 == 0 && c.S2 != 0 {
		c.S1, c.P1, c.S2, c.P2 = c.S2, c.P2, 0, 0
	}
	if c.S1 == 0 {
		if was.Kind != 0 || was.Decos != [3]int{} {
			return ArenaCharm{}, "Talisman: none (it had no skill)"
		}
		return ArenaCharm{}, ""
	}
	own := charmOfKind(c.Kind)
	need, _ := g.decoSize(c.Decos)
	best, bestCost := ArenaCharm{}, -1
	try := func(t, s1, p1, s2, p2, cost int) {
		ch := g.Charms[t]
		e1, ok := find3(ch.S1, s1)
		if !ok {
			return
		}
		x := ArenaCharm{S1: s1, P1: min(max(p1, e1[1]), e1[2]), Decos: c.Decos}
		cost += 10 * abs(x.P1-p1)
		var e2 [3]int
		if s2 != 0 {
			if e2, ok = find3(ch.S2, s2); ok && ch.Chance < 100 && s2 != s1 {
				x.S2, x.P2 = s2, min(max(p2, e2[1]), e2[2])
				cost += 10 * abs(x.P2-p2)
			}
			if x.P2 == 0 {
				x.S2 = 0
				cost += 50
			}
		}
		v := charmValue(x.P1, e1[2], x.P2, e2[2], x.S2 != 0)
		legal := g.charmSlots(t, v)
		x.Slots = -1
		for _, k := range legal {
			if k >= max(c.Slots, need) && x.Slots < 0 {
				x.Slots = k
			}
		}
		if x.Slots < 0 {
			x.Slots = legal[len(legal)-1]
			for j := 2; j >= 0; j-- {
				if n, _ := g.decoSize(x.Decos); n <= x.Slots {
					break
				}
				x.Decos[j] = 0
				cost += 20
			}
		}
		if t != own {
			cost++
		}
		x.Kind = charmKind(t, v, x.Slots)
		if bestCost < 0 || cost < bestCost {
			best, bestCost = x, cost
		}
	}
	for t := 0; t < 4; t++ {
		try(t, c.S1, c.P1, c.S2, c.P2, 0)
	}
	if bestCost < 0 && c.S2 != 0 {
		for t := 0; t < 4; t++ {
			try(t, c.S2, c.P2, c.S1, c.P1, 5)
		}
	}
	if bestCost < 0 {
		return ArenaCharm{}, fmt.Sprintf("Talisman: none (%s can't be a talisman's first skill)", g.skill(c.S1))
	}
	c = best
	if c.S1 == was.S1 && c.P1 == was.P1 && c.S2 == was.S2 && c.P2 == was.P2 && c.Decos == was.Decos && c.Kind == was.Kind {
		return c, ""
	}
	note := fmt.Sprintf("Talisman: %s, %d slot%s (%s)", g.charmText(c), c.Slots, plural(c.Slots), at(g.Kinds, c.Kind))
	if g.charmText(c) != g.charmText(was) {
		note += fmt.Sprintf("; the game's loadout has %s, which no charm gives", g.charmText(was))
	}
	if c.Decos != was.Decos {
		note += "; decorations that need more slots than it can have taken off"
	}
	return c, note
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
