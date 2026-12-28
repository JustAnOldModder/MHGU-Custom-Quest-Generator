package main

// Campaigns: quest chains of their own, under the Hub's Campaign button (the plugin's campaign.rs). The game shows
// one of them, the one being played (Active, or none); the maker keeps them all (deploy.go puts the one being played
// into the game; campshare.go: export, import). Each rank (HR1..HR7, G1..G4, EX) has up to 20 quests: its Urgent Quest
// appears once its Key Quests are cleared, and clearing it opens the next rank. The maker keeps a campaign in the mod
// folder's campaigns/loc/arc/quest/campaigns.txt, its quests under IDs of their own:
//   1050000 + slot x 1000 + 300 + n    (n = rank x 20 + place)
//   1020300 + slot x 300 + n           an Arena quest
// A campaign's settings: hidekeys (the Key Quests are mixed with the others) and surprise (camphide.go).

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

const (
	campSlots  = 10
	campPer    = 20 // quests a rank
	campRanks  = 12
	rankEX     = 11 // EX Rank, above G4
	campNameMx = 24
)

// a quest's part in its rank
const (
	questNormal = iota
	questKey
	questUrgent
)

var campRankNames = [campRanks]string{"HR1", "HR2", "HR3", "HR4", "HR5", "HR6", "HR7", "G1", "G2", "G3", "G4", "EX"}

// a rank's quest star: HR1..HR7 are the Hub's 1..7 stars, G1..G4 its 11..14; EX is the EX tier
func campStar(rank int) int {
	if rank == rankEX {
		return exStar
	}
	if rank < 7 {
		return rank + 1
	}
	return 11 + rank - 7
}

// the ID of a campaign's quest n (rank x 20 + place)
func campID(slot, n int, arena bool) int {
	if arena {
		return 1020300 + slot*300 + n
	}
	return 1050000 + slot*1000 + 300 + n
}

// a campaign quest ID's campaign slot and quest n
func campPlace(id int) (slot, n int, ok bool) {
	switch {
	case id >= 1050000 && id <= 1059999:
		slot, n = (id-1050000)/1000, (id-1050000)%1000-300
	case id >= 1020300 && id <= 1023299:
		slot, n = (id-1020300)/300, (id-1020300)%300
	default:
		return 0, 0, false
	}
	if slot >= campSlots || n < 0 || n >= campRanks*campPer {
		return 0, 0, false
	}
	return slot, n, true
}

func campIDOK(id int) bool  { _, _, ok := campPlace(id); return ok }
func campArena(id int) bool { return id < 1050000 && campIDOK(id) }

type CampEntry struct {
	ID   int `json:"id"`
	Kind int `json:"kind"`
}

type Campaign struct {
	Name     string
	Slot     int
	HideKeys bool // the game lists the Key Quests among the others
	Surprise bool // the game shows each quest as its type and number only (camphide.go)
	Active   bool // the one the game shows
	Ranks    [campRanks][]CampEntry
}

func (c *Campaign) quests() []CampEntry {
	var all []CampEntry
	for _, r := range c.Ranks {
		all = append(all, r...)
	}
	return all
}

// the rank and place in the rank's list of a quest
func (c *Campaign) find(id int) (rank, at int, ok bool) {
	for r, list := range c.Ranks {
		for i, e := range list {
			if e.ID == id {
				return r, i, true
			}
		}
	}
	return 0, 0, false
}

// a rank's quests in the order the game lists them: the Key Quests, the others, the Urgent Quest; with the keys
// hidden, the Key Quests and the others as they are, then the Urgent
func (c *Campaign) sortRank(r int) {
	order := map[int]int{questKey: 0, questNormal: 1, questUrgent: 2}
	if c.HideKeys {
		order[questKey] = 1
	}
	slices.SortStableFunc(c.Ranks[r], func(a, b CampEntry) int { return order[a.Kind] - order[b.Kind] })
}

// shuffle every quest of a rank but its Urgent, which goes last
func mixRank(r []CampEntry, rnd randInt) {
	slices.SortStableFunc(r, func(a, b CampEntry) int {
		return btoi(a.Kind == questUrgent) - btoi(b.Kind == questUrgent)
	})
	others := len(r)
	if others > 0 && r[others-1].Kind == questUrgent {
		others--
	}
	for i := others - 1; i > 0; i-- {
		j := rnd(i + 1)
		r[i], r[j] = r[j], r[i]
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// a campaign's name as the game can show it on its button (a text starting with '<' is a formatting code to the game)
func campName(s string) (string, error) {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '<' || unicode.IsControl(r) {
			return -1
		}
		return r
	}, s))
	if r := []rune(s); len(r) > campNameMx {
		s = strings.TrimSpace(string(r[:campNameMx]))
	}
	if s == "" {
		return "", errors.New("the campaign needs a name")
	}
	return s, nil
}

func parseCampaigns(text string) []*Campaign {
	var list []*Campaign
	var cur *Campaign
	for _, line := range strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if name, ok := strings.CutPrefix(line, "campaign "); ok {
			cur = &Campaign{Name: strings.TrimSpace(name), Slot: -1}
			list = append(list, cur)
			continue
		}
		if cur == nil {
			continue
		}
		w := strings.Fields(strings.SplitN(line, "#", 2)[0])
		if len(w) == 0 {
			continue
		}
		if w[0] == "hidekeys" {
			cur.HideKeys = true
			continue
		}
		if w[0] == "active" {
			cur.Active = true
			continue
		}
		if w[0] == "surprise" {
			cur.Surprise = true
			continue
		}
		if w[0] == "slot" && len(w) > 1 {
			if n, err := strconv.Atoi(w[1]); err == nil && n >= 0 && n < campSlots {
				cur.Slot = n
			}
			continue
		}
		rank := slices.Index(campRankNames[:], w[0])
		if rank < 0 {
			continue
		}
		for _, t := range w[1:] {
			e := CampEntry{}
			switch t[0] {
			case 'K':
				e.Kind, t = questKey, t[1:]
			case 'U':
				e.Kind, t = questUrgent, t[1:]
			}
			if id, err := strconv.Atoi(t); err == nil {
				e.ID = id
				cur.Ranks[rank] = append(cur.Ranks[rank], e)
			}
		}
	}
	// a slot for each campaign: the one its quests are in, else a free one
	used := map[int]bool{}
	for _, c := range list {
		if c.Slot >= 0 && used[c.Slot] {
			c.Slot = -1
		}
		used[c.Slot] = true
	}
	for _, c := range list {
		if c.Slot >= 0 {
			continue
		}
		for _, e := range c.quests() {
			if s, _, ok := campPlace(e.ID); ok && !used[s] {
				c.Slot = s
				break
			}
		}
		for s := 0; c.Slot < 0 && s < campSlots; s++ {
			if !used[s] {
				c.Slot = s
			}
		}
		used[c.Slot] = true
	}
	list = slices.DeleteFunc(list, func(c *Campaign) bool { return c.Slot < 0 })
	oneActive(list)
	return list
}

// one campaign at most is the one played: the first marked
func oneActive(list []*Campaign) {
	at := slices.IndexFunc(list, func(c *Campaign) bool { return c.Active })
	for i, c := range list {
		c.Active = i == at
	}
}

func formatCampaigns(list []*Campaign) []byte {
	var b strings.Builder
	b.WriteString("# Custom Quest Maker campaigns (K = key quest, U = urgent quest). Edit them in the maker.\n")
	for _, c := range list {
		fmt.Fprintf(&b, "campaign %s\nslot %d\n", c.Name, c.Slot)
		if c.Active {
			b.WriteString("active\n")
		}
		if c.HideKeys {
			b.WriteString("hidekeys\n")
		}
		if c.Surprise {
			b.WriteString("surprise\n")
		}
		for r, q := range c.Ranks {
			if len(q) == 0 {
				continue
			}
			c.sortRank(r)
			b.WriteString(campRankNames[r])
			for _, e := range q {
				b.WriteByte(' ')
				switch e.Kind {
				case questKey:
					b.WriteByte('K')
				case questUrgent:
					b.WriteByte('U')
				}
				b.WriteString(strconv.Itoa(e.ID))
			}
			b.WriteByte('\n')
		}
	}
	return []byte(b.String())
}

func (m *Maker) campaignsPath() string {
	return filepath.Join(m.in.StoreDir, "loc", "arc", "quest", "campaigns.txt")
}

func (m *Maker) campaigns() ([]*Campaign, error) {
	b, err := os.ReadFile(m.campaignsPath())
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return parseCampaigns(string(b)), nil
}

func (m *Maker) writeCampaigns(list []*Campaign) error {
	p := m.campaignsPath()
	oneActive(list)
	if len(list) == 0 {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return writeFileAtomic(p, formatCampaigns(list))
}

func writeFileAtomic(p string, data []byte) error {
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, p); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// the campaigns, and the one in this slot
func (m *Maker) campaign(slot int) ([]*Campaign, *Campaign, error) {
	list, err := m.campaigns()
	if err != nil {
		return nil, nil, err
	}
	for _, c := range list {
		if c.Slot == slot {
			return list, c, nil
		}
	}
	return list, nil, errors.New("that campaign is not there any more")
}

func (m *Maker) newCampaign(name string, hideKeys, surprise bool) (int, error) {
	name, err := campName(name)
	if err != nil {
		return 0, err
	}
	list, err := m.campaigns()
	if err != nil {
		return 0, err
	}
	used := map[int]bool{}
	for _, c := range list {
		used[c.Slot] = true
		if strings.EqualFold(c.Name, name) {
			return 0, fmt.Errorf("a campaign named %q is there already", c.Name)
		}
	}
	var free []int
	for s := 0; s < campSlots; s++ {
		if !used[s] {
			free = append(free, s)
		}
	}
	if len(free) > 0 { // a new one is the one played; its number at random, so friends' campaigns seldom share one
		s := free[randomInt(len(free))]
		for _, c := range list {
			c.Active = false
		}
		return s, m.writeCampaigns(append(list, &Campaign{Name: name, Slot: s, HideKeys: hideKeys, Surprise: surprise, Active: true}))
	}
	return 0, fmt.Errorf("there can be %d campaigns at most: delete one first", campSlots)
}

func (m *Maker) renameCampaign(slot int, name string) error {
	name, err := campName(name)
	if err != nil {
		return err
	}
	list, c, err := m.campaign(slot)
	if err != nil {
		return err
	}
	for _, o := range list {
		if o != c && strings.EqualFold(o.Name, name) {
			return fmt.Errorf("a campaign named %q is there already", o.Name)
		}
	}
	c.Name = name
	return m.writeCampaigns(list)
}

// every campaign quest file of a slot
func (m *Maker) deleteSlotFiles(slot int) {
	for _, id := range sortedKeys(m.ix.Camp) {
		if s, _, ok := campPlace(id); ok && s == slot {
			m.removeFiles(id)
		}
	}
	m.ix.rescanMine(m.in)
}

func (m *Maker) deleteCampaign(slot int) error {
	list, c, err := m.campaign(slot)
	if err != nil {
		return err
	}
	list = slices.DeleteFunc(list, func(o *Campaign) bool { return o == c })
	if c.Active && len(list) > 0 { // (the game keeps a campaign)
		list[0].Active = true
	}
	if err := m.writeCampaigns(list); err != nil {
		return err
	}
	m.deleteSlotFiles(slot)
	return nil
}

// save a campaign's quest (new: s.ID 0) in a rank with its part there
func (m *Maker) saveCampQuest(slot, rank, kind int, s *Spec) (*built, error) {
	list, c, err := m.campaign(slot)
	if err != nil {
		return nil, err
	}
	if rank < 0 || rank >= campRanks {
		return nil, errors.New("unknown rank")
	}
	if kind < questNormal || kind > questUrgent {
		kind = questNormal
	}
	n := -1
	if s.ID != 0 {
		sl, at, ok := campPlace(s.ID)
		if r, _, listed := c.find(s.ID); !ok || sl != slot || !listed || r != rank {
			return nil, fmt.Errorf("quest %d is not in this rank of the campaign", s.ID)
		}
		n = at
	} else {
		if len(c.Ranks[rank]) >= campPer {
			return nil, fmt.Errorf("%s has %d quests already: a rank has %d at most", campRankNames[rank], campPer, campPer)
		}
		taken := map[int]bool{}
		for _, e := range c.quests() {
			if _, at, ok := campPlace(e.ID); ok {
				taken[at] = true
			}
		}
		for p := 0; p < campPer && n < 0; p++ {
			if !taken[rank*campPer+p] {
				n = rank*campPer + p
			}
		}
		if n < 0 {
			return nil, fmt.Errorf("%s is full", campRankNames[rank])
		}
	}
	if s.Arena != 0 {
		k := 0
		for _, e := range c.quests() {
			if e.ID != s.ID && campArena(e.ID) {
				k++
			}
		}
		if k >= campArenaMax {
			return nil, fmt.Errorf("a campaign can have %d Arena quests at most", campArenaMax)
		}
	}
	s.Star = campStar(rank)
	s.campID = campID(slot, n, s.Arena != 0)
	old := s.ID
	b, err := m.save(s)
	if err != nil {
		return nil, err
	}
	if _, at, ok := c.find(old); old != 0 && ok {
		c.Ranks[rank][at] = CampEntry{b.id, kind}
	} else {
		at := len(c.Ranks[rank])
		if c.HideKeys { // (in any place: a new quest's says nothing of it)
			at = randomInt(at + 1)
		}
		c.Ranks[rank] = slices.Insert(c.Ranks[rank], at, CampEntry{b.id, kind})
	}
	if kind == questUrgent {
		oneUrgent(c.Ranks[rank], b.id)
	}
	c.sortRank(rank)
	if err := m.writeCampaigns(list); err != nil {
		return nil, err
	}
	return b, m.showRank(c, rank)
}

// a rank has one Urgent Quest: the others become plain quests
func oneUrgent(r []CampEntry, id int) {
	for i := range r {
		if r[i].Kind == questUrgent && r[i].ID != id {
			r[i].Kind = questNormal
		}
	}
}

func (m *Maker) setCampKind(slot, id, kind int) error {
	list, c, err := m.campaign(slot)
	if err != nil {
		return err
	}
	rank, at, ok := c.find(id)
	if !ok || kind < questNormal || kind > questUrgent {
		return fmt.Errorf("quest %d is not in this campaign", id)
	}
	c.Ranks[rank][at].Kind = kind
	if kind == questUrgent {
		oneUrgent(c.Ranks[rank], id)
	}
	c.sortRank(rank)
	if err := m.writeCampaigns(list); err != nil {
		return err
	}
	return m.showRank(c, rank)
}

// change a campaign's settings: its quests' order and files follow
func (m *Maker) setCampOptions(slot int, hideKeys, surprise bool, rnd randInt) error {
	list, c, err := m.campaign(slot)
	if err != nil {
		return err
	}
	mix := hideKeys && !c.HideKeys
	c.HideKeys, c.Surprise = hideKeys, surprise
	for r := range c.Ranks {
		if mix {
			mixRank(c.Ranks[r], rnd)
		}
		c.sortRank(r)
	}
	if err := m.writeCampaigns(list); err != nil {
		return err
	}
	ranks := make([]int, campRanks)
	for r := range ranks {
		ranks[r] = r
	}
	return m.showRank(c, ranks...)
}

func (m *Maker) removeCampQuest(slot, id int) error {
	list, c, err := m.campaign(slot)
	if err != nil {
		return err
	}
	rank, at, ok := c.find(id)
	if !ok {
		return fmt.Errorf("quest %d is not in this campaign", id)
	}
	c.Ranks[rank] = slices.Delete(c.Ranks[rank], at, at+1)
	if err := m.writeCampaigns(list); err != nil {
		return err
	}
	if s, _, ok := campPlace(id); ok && s == slot {
		m.removeFiles(id)
		m.ix.rescanMine(m.in)
	}
	return m.showRank(c, rank)
}

// a random number in 0..n-1
type randInt func(n int) int

// the campaigns as the maker's page shows them
type CampQuestView struct {
	ID        int    `json:"id"`
	Kind      int    `json:"kind"`
	Title     string `json:"title"`
	Objective string `json:"objective"`
	Monsters  []int  `json:"monsters"`
	Stage     int    `json:"stage"`
	Arena     bool   `json:"arena"`
	Missing   bool   `json:"missing,omitempty"`
	Shown     string `json:"shown,omitempty"` // its title in the game, in a Surprise campaign
}

type CampaignView struct {
	Name     string            `json:"name"`
	Slot     int               `json:"slot"`
	HideKeys bool              `json:"hideKeys"`
	Surprise bool              `json:"surprise"`
	Active   bool              `json:"active"`
	Ranks    [][]CampQuestView `json:"ranks"`
}

func (m *Maker) campaignViews() ([]CampaignView, error) {
	list, err := m.campaigns()
	if err != nil {
		return []CampaignView{}, err
	}
	out := []CampaignView{}
	for _, c := range list {
		v := CampaignView{Name: c.Name, Slot: c.Slot, HideKeys: c.HideKeys, Surprise: c.Surprise, Active: c.Active, Ranks: make([][]CampQuestView, campRanks)}
		for r, q := range c.Ranks {
			v.Ranks[r] = []CampQuestView{}
			for i, e := range q {
				it := CampQuestView{ID: e.ID, Kind: e.Kind, Monsters: []int{}}
				if rec := m.ix.rec(e.ID); rec != nil {
					it.Title, it.Objective, it.Stage, it.Arena = strings.ReplaceAll(rec.Title, "\r\n", " "), objectiveOf(rec.QD), rec.QD.Stage(), arenaID(e.ID)
					for _, b := range rec.QD.Bosses() {
						it.Monsters = append(it.Monsters, b.Em)
					}
					if c.Surprise {
						it.Shown = surpriseTitle(rec.QD, i+1)
					}
				} else {
					it.Missing = true
				}
				v.Ranks[r] = append(v.Ranks[r], it)
			}
		}
		out = append(out, v)
	}
	return out, nil
}
