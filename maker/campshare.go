package main

// Sharing campaigns: a campaign as one .zip file (campaign.json and every file of its quests), made by one player's
// maker and added by another's. Each hunter's progress is kept by the campaign's number: an import that replaces a
// campaign keeps its number (quests that stayed the same stay cleared), a new one takes its own when free. Players who
// play it together need the same campaign, not the same number (the quests' IDs in the game come from their places).

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	shareFormat = 2
	shareFile   = 4 << 20   // one file of it at most
	shareZip    = 128 << 20 // and the whole
)

type shareInfo struct {
	Format   int           `json:"format"`
	Name     string        `json:"name"`
	Slot     int           `json:"slot"`
	HideKeys bool          `json:"hideKeys"`
	Surprise bool          `json:"surprise"`
	Ranks    [][]CampEntry `json:"ranks"`
}

// a quest's file's path in the zip: its place in the mod, the quest ID left out
func shareName(out, path string, id int) string {
	rel, err := filepath.Rel(out, path)
	if err != nil {
		rel = path
	}
	rel = filepath.ToSlash(rel)
	rel = strings.ReplaceAll(rel, fmt.Sprintf("%07d", id), "{id}")
	return "quests/" + strings.ReplaceAll(rel, secretName(id), "{hidden}")
}

// the campaign in this slot as a .zip
func (m *Maker) exportCampaign(slot int) (name string, data []byte, err error) {
	_, c, err := m.campaign(slot)
	if err != nil {
		return "", nil, err
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	add := func(name string, b []byte) error {
		w, err := z.Create(name)
		if err == nil {
			_, err = w.Write(b)
		}
		return err
	}
	info := shareInfo{Format: shareFormat, Name: c.Name, Slot: c.Slot, HideKeys: c.HideKeys, Surprise: c.Surprise,
		Ranks: make([][]CampEntry, campRanks)}
	for r, list := range c.Ranks {
		info.Ranks[r] = []CampEntry{}
		for i, e := range list {
			if s, _, ok := campPlace(e.ID); !ok || s != slot || m.ix.rec(e.ID) == nil {
				return "", nil, fmt.Errorf("%s quest %d can't be shared (its files are missing, or it is a custom quest): remove it from the campaign first", campRankNames[r], i+1)
			}
			info.Ranks[r] = append(info.Ranks[r], e)
			for _, p := range m.questFiles(e.ID) {
				b, err := os.ReadFile(p)
				if os.IsNotExist(err) {
					continue
				}
				if err != nil {
					return "", nil, err
				}
				_, at, _ := campPlace(e.ID)
				if err := add(fmt.Sprintf("%d/%s", at, shareName(m.root(e.ID), p, e.ID)), b); err != nil {
					return "", nil, err
				}
			}
		}
	}
	j, err := json.MarshalIndent(info, "", " ")
	if err != nil {
		return "", nil, err
	}
	if err := add("campaign.json", j); err != nil {
		return "", nil, err
	}
	if err := z.Close(); err != nil {
		return "", nil, err
	}
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return -1
		}
		return r
	}, c.Name))
	if name == "" {
		name = "Campaign"
	}
	return name + " campaign.zip", buf.Bytes(), nil
}

// a quest file as the quest at another ID
func moveQuestFile(path string, b []byte, from, to int) ([]byte, error) {
	if from == to {
		return b, nil
	}
	names := func(b []byte) []byte {
		b = bytes.ReplaceAll(b, []byte(fmt.Sprintf("%07d", from)), []byte(fmt.Sprintf("%07d", to)))
		return bytes.ReplaceAll(b, []byte(secretName(from)), []byte(secretName(to)))
	}
	u32 := func(v int) []byte { return binary.LittleEndian.AppendUint32(nil, uint32(v)) }
	data := func(b []byte) []byte { // questData: the ID at +0xc, and its texts' names
		b = bytes.Clone(b)
		if len(b) >= 0x10 && binary.LittleEndian.Uint32(b[0xc:]) == uint32(from) {
			copy(b[0xc:], u32(to))
		}
		return names(b)
	}
	switch filepath.Ext(path) {
	case ".arc", ".sur", ".secret", ".real", ".realsur":
		ents, err := readArc(b)
		if err != nil {
			return nil, err
		}
		for i, e := range ents {
			ents[i].Path = string(names([]byte(e.Path)))
			switch e.Type {
			case typeQD:
				ents[i].Data = data(e.Data)
			case typeLink, typeGMD:
				ents[i].Data = names(e.Data)
			default:
				if bytes.HasPrefix(e.Data, []byte("CQAE")) {
					ents[i].Data = bytes.ReplaceAll(e.Data, u32(from), u32(to))
				}
			}
		}
		return buildArc(ents)
	case ".ext":
		return data(b), nil
	case ".ace":
		return bytes.ReplaceAll(b, u32(from), u32(to)), nil
	case ".qdl", ".gmd":
		return names(b), nil
	}
	return b, nil
}

// what an import found: the campaign of the same name there already (not replaced), else what was done
type importResult struct {
	Conflict string
	Slot     int
}

// add an exported campaign; replace: in place of the one of its name
func (m *Maker) importCampaign(data []byte, replace bool) (importResult, error) {
	var res importResult
	bad := errors.New("this is not a campaign exported by Custom Quest Maker")
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return res, bad
	}
	files := map[string]*zip.File{}
	for _, f := range z.File {
		files[f.Name] = f
	}
	read := func(f *zip.File) ([]byte, error) {
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer r.Close()
		b, err := io.ReadAll(io.LimitReader(r, shareFile+1))
		if err == nil && len(b) > shareFile {
			err = bad
		}
		return b, err
	}
	var info shareInfo
	if f := files["campaign.json"]; f == nil {
		return res, bad
	} else if b, err := read(f); err != nil || json.Unmarshal(b, &info) != nil || info.Format < 1 {
		return res, bad
	}
	if info.Format > shareFormat {
		return res, errors.New("this campaign comes from a newer Custom Quest Maker: update yours")
	}
	name, err := campName(info.Name)
	if info.Format == 1 && len(info.Ranks) == rankEX { // (from before EX Rank)
		info.Ranks = append(info.Ranks, []CampEntry{})
	}
	if err != nil || len(info.Ranks) != campRanks || info.Slot < 0 || info.Slot >= campSlots {
		return res, bad
	}
	seen := map[int]bool{}
	for r, list := range info.Ranks {
		if len(list) > campPer {
			return res, bad
		}
		for _, e := range list {
			s, at, ok := campPlace(e.ID)
			if !ok || s != info.Slot || at/campPer != r || seen[at] || e.Kind < questNormal || e.Kind > questUrgent ||
				files[fmt.Sprintf("%d/quests/loc/arc/quest/q{id}.arc", at)] == nil {
				return res, bad
			}
			seen[at] = true
		}
	}
	list, err := m.campaigns()
	if err != nil {
		return res, err
	}
	same := slices.IndexFunc(list, func(c *Campaign) bool { return strings.EqualFold(c.Name, name) })
	if same >= 0 && !replace {
		res.Conflict = list[same].Name
		return res, nil
	}
	used := map[int]bool{}
	for i, c := range list {
		if i != same {
			used[c.Slot] = true
		}
	}
	slot := info.Slot
	if same >= 0 {
		slot = list[same].Slot // (its progress goes on)
	} else if used[slot] {
		var free []int
		for s := range campSlots {
			if !used[s] {
				free = append(free, s)
			}
		}
		if len(free) == 0 {
			return res, fmt.Errorf("there can be %d campaigns at most: delete one first", campSlots)
		}
		slot = free[randomInt(len(free))]
	}
	// every file made ready before anything changes
	out := map[string][]byte{}
	c := &Campaign{Name: name, Slot: slot, HideKeys: info.HideKeys, Surprise: info.Surprise, Active: true}
	total := 0
	for r, q := range info.Ranks {
		for _, e := range q {
			_, at, _ := campPlace(e.ID)
			id := campID(slot, at, campArena(e.ID))
			c.Ranks[r] = append(c.Ranks[r], CampEntry{id, e.Kind})
			for _, p := range m.questFiles(id) { // (only the files a quest has, at their places)
				f := files[fmt.Sprintf("%d/%s", at, shareName(m.root(id), p, id))]
				if f == nil {
					continue
				}
				b, err := read(f)
				if err != nil {
					return res, bad
				}
				if total += len(b); total > shareZip {
					return res, bad
				}
				if b, err = moveQuestFile(p, b, e.ID, id); err != nil {
					return res, bad
				}
				out[p] = b
			}
		}
	}
	if same >= 0 {
		old := list[same].Slot
		list = slices.Delete(list, same, same+1)
		if err := m.writeCampaigns(list); err != nil {
			return res, err
		}
		m.deleteSlotFiles(old)
	}
	m.deleteSlotFiles(slot) // (nothing lists them)
	for p, b := range out {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return res, err
		}
		if err := writeFileAtomic(p, b); err != nil {
			return res, err
		}
	}
	for _, o := range list {
		o.Active = false
	}
	if err := m.writeCampaigns(append(list, c)); err != nil {
		return res, err
	}
	m.ix.rescanMine(m.in)
	res.Slot = slot
	ranks := make([]int, campRanks)
	for r := range ranks {
		ranks[r] = r
	}
	_, herr := m.holdCampaignLoot() // (one made by an earlier maker: hyperloot.go)
	_, lerr := m.fixLevels()        // (and levels.go)
	return res, errors.Join(herr, lerr, m.showRank(c, ranks...))
}

// no campaign in the game
func (m *Maker) stopCampaign() error {
	list, err := m.campaigns()
	if err != nil || len(list) == 0 {
		return err
	}
	for _, o := range list {
		o.Active = false
	}
	return m.writeCampaigns(list)
}

// the campaign the game shows
func (m *Maker) playCampaign(slot int) error {
	list, c, err := m.campaign(slot)
	if err != nil {
		return err
	}
	for _, o := range list {
		o.Active = o == c
	}
	return m.writeCampaigns(list)
}
