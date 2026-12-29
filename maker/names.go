package main

// Names: the game's monsterName / questMessage tables (resident_<lang>.arc), DE's monsters from its data files
// (mhgu_de/<name>.bin: header em_id, NAME = monsterName entry + 7 names, or a TXTA append of monsterName).

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Names struct {
	Monster   map[string][]string // lang -> monsterName entries
	QMsg      map[string][]string // lang -> questMessage entries
	DE        map[int]*DEMonster  // DE em_id -> monster
	DEVersion string              // DE's version, "" when it cannot be read
	Nando     [][8]float32        // em_nando_tbl: per stat row, HP / attack / ... multipliers
	Sizes     map[int][6]float32  // em_size_scale_data by registry index: base cm, mini, silver, gold, quest min, max
}

type DEMonster struct {
	Em      int               `json:"em"`
	Package string            `json:"package"`
	Names   map[string]string `json:"-"`
}

func loadNames(in *Install) *Names {
	n := &Names{Monster: map[string][]string{}, QMsg: map[string][]string{}, DE: map[int]*DEMonster{}}
	for _, l := range langs {
		p := in.residentLang[l]
		if p == "" {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		toc, err := arcTable(b)
		if err != nil {
			continue
		}
		for _, t := range toc {
			if t.Type != typeGMD {
				continue
			}
			var dst map[string][]string
			switch {
			case strings.HasSuffix(t.Path, `\monsterName_`+l):
				dst = n.Monster
			case strings.HasSuffix(t.Path, `\questMessage_`+l):
				dst = n.QMsg
			default:
				continue
			}
			if d, err := t.read(b); err == nil {
				if s, err := gmdStrings(d); err == nil {
					dst[l] = s
				}
			}
		}
	}
	if in.resident != "" { // crown sizes: 8-byte header, records {u32 registry index, f32 base cm, mini, silver, gold,
		// quest min, quest max} (main 0x67310 gives a gold crown at a size % >= (gold + 0.005) x 100)
		if d, err := entryOf(in.resident, `enemy\resident\em_size_scale_data`); err == nil && len(d) >= 8 {
			n.Sizes = map[int][6]float32{}
			for o := 8; o+28 <= len(d); o += 28 {
				var r [6]float32
				for i := range r {
					r[i] = math.Float32frombits(binary.LittleEndian.Uint32(d[o+4+4*i:]))
				}
				n.Sizes[int(binary.LittleEndian.Uint32(d[o:]))] = r
			}
		}
	}
	if in.resident != "" {
		if d, err := entryOf(in.resident, `enemy\resident\em_nando_tbl`); err == nil && len(d) > 16 {
			for o := 16; o+32 <= len(d); o += 32 {
				var row [8]float32
				for i := range row {
					row[i] = math.Float32frombits(binary.LittleEndian.Uint32(d[o+4*i:]))
				}
				n.Nando = append(n.Nando, row)
			}
		}
	}
	if in.DEDir != "" {
		n.DEVersion = deVersion(in.DEDir)
		files, _ := filepath.Glob(filepath.Join(in.DEDir, "mhgu_de", "*.bin"))
		for _, f := range files {
			if m := readDEMonster(f); m != nil {
				n.DE[m.Em] = m
			}
		}
	}
	return n
}

// DE's version, from the mod.json it ships at its mod folder's root, beside romfs/ (deDir is romfs/nativeNX)
func deVersion(deDir string) string {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(deDir)), "mod.json"))
	if err != nil {
		return ""
	}
	var m struct{ ID, Version string }
	if json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), &m) != nil || !strings.HasSuffix(m.ID, "definitive-edition") {
		return ""
	}
	return m.Version
}

func cstr(b []byte, o int) string {
	if o < 0 || o >= len(b) {
		return ""
	}
	e := bytes.IndexByte(b[o:], 0)
	if e < 0 {
		return string(b[o:])
	}
	return string(b[o : o+e])
}

func readDEMonster(path string) *DEMonster {
	d, err := os.ReadFile(path)
	if err != nil || len(d) < 32 || string(d[:4]) != "MH4P" {
		return nil
	}
	nsec := int(binary.LittleEndian.Uint16(d[6:]))
	em := int(binary.LittleEndian.Uint32(d[28:]))
	if em == 0 {
		return nil
	}
	m := &DEMonster{Em: em, Package: strings.TrimSuffix(filepath.Base(path), ".bin"), Names: map[string]string{}}
	nl := 7
	if binary.LittleEndian.Uint16(d[4:]) < 2 {
		nl = 5
	}
	for k := 0; k < nsec && 32+12*k+12 <= len(d); k++ {
		tag := string(d[32+12*k : 36+12*k])
		off := int(binary.LittleEndian.Uint32(d[36+12*k:]))
		size := int(binary.LittleEndian.Uint32(d[40+12*k:]))
		if off+size > len(d) {
			continue
		}
		s := d[off : off+size]
		switch tag {
		case "NAME":
			for i := 0; i < nl && 4+4*i+4 <= len(s); i++ {
				m.Names[langs[i]] = cstr(s, int(binary.LittleEndian.Uint32(s[4+4*i:])))
			}
		case "TXTA":
			cnt := int(binary.LittleEndian.Uint32(s))
			for i := 0; i < cnt && 4+16*i+16 <= len(s); i++ {
				r := s[4+16*i:]
				if cstr(s, int(binary.LittleEndian.Uint32(r))) != "monsterName" {
					continue
				}
				count := int(binary.LittleEndian.Uint32(r[8:]))
				strs := int(binary.LittleEndian.Uint32(r[12:]))
				for L := 0; L < nl; L++ {
					o := strs + 4*(L*count)
					if o+4 <= len(s) {
						m.Names[langs[L]] = cstr(s, int(binary.LittleEndian.Uint32(s[o:])))
					}
				}
			}
		}
	}
	if m.Names["eng"] == "" { // no name of its own (an Apex variant, a part): from its package name
		words := strings.Split(m.Package, "_")
		for i, w := range words {
			if w != "" {
				words[i] = strings.ToUpper(w[:1]) + w[1:]
			}
		}
		m.Names["eng"] = strings.Join(words, " ")
	}
	return m
}

// variants that share their monsterName text with another (told apart in the maker's lists)
var variantTag = map[int]string{0x517: "Furious Rajang", 0x52b: "Savage Deviljho", 0x10d: "Crimson Fatalis",
	0x20d: "White Fatalis", 0x53f: "Raging Brachydios", 0x547: "Chaotic Gore Magala"}

func (n *Names) monster(em int, lang string) string {
	if s := modName(em); s != "" {
		return s
	}
	if m, ok := n.DE[em]; ok {
		if s := m.Names[lang]; s != "" {
			return s
		}
		return m.Names["eng"]
	}
	if lang == "eng" {
		if s, ok := variantTag[em]; ok {
			return s
		}
	}
	idx, ok := emRegistry[em]
	if !ok {
		return ""
	}
	t := n.Monster[lang]
	if len(t) == 0 {
		t = n.Monster["eng"]
	}
	if idx < len(t) {
		return t[idx]
	}
	return ""
}

func (n *Names) qmsg(i int, lang string) string {
	t := n.QMsg[lang]
	if len(t) <= i {
		t = n.QMsg["eng"]
	}
	if i >= 0 && i < len(t) {
		return t[i]
	}
	return ""
}

func stageIndex(stage int) int {
	if stage > 100 {
		return 28 + stage - 100
	}
	return stage
}

func (n *Names) stage(stage int, lang string) string {
	i := stageIndex(stage)
	if i < 0 || i >= len(stageMsg) || stageMsg[i] == 0 {
		return modStageNames[stage]
	}
	return n.qmsg(stageMsg[i], lang)
}

// requirement n -> questMessage 48 + n ("None", "HR 2 and up", ...)
func (n *Names) requirement(r int, lang string) string { return n.qmsg(48+r, lang) }

func sortedKeys[K int | string, V any](m map[K]V) []K {
	out := make([]K, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
