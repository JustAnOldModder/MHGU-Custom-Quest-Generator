package main

// Restricted Mode: a new character in a save slot (a used one is replaced), at HR 13 with 5,000z and the starting kit, that
// plays campaign quests only. For the characters named in restrictedList the plugin hides the game's quests, the Event
// Quests and the Custom Quests, and switches on the tabbed item shop with its hunt unlocks, and every hunter art and
// canteen dish (plugin/src/extras). The other slots are not touched.
//
// The character is restricted.bin (a brand-new character with the kit: HR 13 uncapped, Pub travel, full boxes,
// Bulldrome and Jaggi armor, Lv4 starting weapons, 10 of every decoration) plus what every new character carries
// from the game itself (event quests, item packs, gift palicoes, default shoutouts, palico names and greetings),
// copied from a character already in the save, so none of it is in this program.

import (
	"bytes"
	"compress/zlib"
	"crypto/rand"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

//go:embed restricted.bin
var restrictedTemplate []byte

const (
	saveBytes = 5159100  // save_0/system
	saveHead  = 36       // its header; offsets below are after it
	charBytes = 0x11F8C4 // one character
	nameMax   = 10

	startZenny  = 5000   // the new character's money
	zennySelect = 0x24   // where the character select screen shows it from
	zennyWallet = 0x280F // where the game keeps it

	restrictedList = "restricted_characters.txt" // in the mod's romfs/nativeNX: the plugins read it
)

// what a new character carries from the game, as [from, to) within a character
var donorSpans = [][2]int{{0x2e37d, 0x322e7}, {0x395f3, 0xae367}, {0xcaa23, 0xd5c96}, {0xd5c99, 0x11b639}, {0x11cff8, 0x11f8c4}}

// the palicoes for hire: their levels are the new character's, their names and greetings come from the donor
const palicoList, palicoCount, palicoBytes = 0x2a606, 24, 324

type RestrictedReq struct {
	Name   string `json:"name"`
	Slot   int    `json:"slot"` // 1..3
	Female bool   `json:"female"`
}

type SaveSlot struct {
	Slot  int    `json:"slot"`
	Used  bool   `json:"used"`
	Name  string `json:"name"`
	HR    int    `json:"hr"`
	Hours int    `json:"hours"`
}

type RestrictedInfo struct {
	SaveDir    string     `json:"saveDir"`
	Slots      []SaveSlot `json:"slots"`
	Problem    string     `json:"problem"`    // why no character can be made now
	Warnings   []string   `json:"warnings"`   // what keeps the character from getting everything (modWarnings)
	Restricted []string   `json:"restricted"` // the characters in the list
}

// the folder that holds save_0: ours from the settings file, else as MHGURecomp chooses it
func (in *Install) saveDir() string {
	if s := loadSettings(in.ModDir); s.SaveDir != "" {
		return s.SaveDir
	}
	if e := os.Getenv("MHGU_SAVE_DIR"); e != "" {
		return e
	}
	if loc := iniSaveLocation(filepath.Join(in.Root, "mhgurecomp.ini")); loc != "" {
		if !filepath.IsAbs(loc) {
			loc = filepath.Join(in.Root, loc)
		}
		return loc
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(os.Getenv("APPDATA"), "MHGURecomp", "save")
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, _ := os.UserHomeDir()
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "MHGURecomp", "save")
}

// SaveLocation in the game's settings, read as the game reads it
func iniSaveLocation(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	loc, actions := "", false
	for _, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			actions = strings.HasPrefix(strings.ToLower(line), "[actions")
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if actions || !ok || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.ToLower(strings.NewReplacer(" ", "", "_", "", "-", "").Replace(k)) != "savelocation" {
			continue
		}
		if i := strings.IndexAny(v, ";#"); i >= 0 {
			v = v[:i]
		}
		loc = strings.TrimSpace(v)
	}
	return loc
}

// where a slot's character starts in the file
func slotOffset(data []byte, s int) (int, error) {
	o := saveHead + int(binary.LittleEndian.Uint32(data[saveHead+0x10+4*s:]))
	if o < saveHead+0x20 || o+charBytes > len(data) {
		return 0, errors.New("this save is not laid out as expected")
	}
	return o, nil
}

func readSystem(saveDir string) ([]byte, error) {
	p := filepath.Join(saveDir, "save_0", "system")
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no save was found at %s: start the game once and create a character, then try again", p)
		}
		return nil, err
	}
	if len(data) != saveBytes {
		return nil, fmt.Errorf("%s is not an MHGU save (%d bytes)", p, len(data))
	}
	for s := range 3 {
		if _, err := slotOffset(data, s); err != nil {
			return nil, err
		}
	}
	return data, nil
}

func saveSlots(data []byte) []SaveSlot {
	var slots []SaveSlot
	for s := range 3 {
		sl := SaveSlot{Slot: s + 1, Used: data[saveHead+4+s] != 0}
		if o, err := slotOffset(data, s); err == nil && sl.Used {
			c := data[o : o+charBytes]
			name, _, _ := bytes.Cut(c[0x23B7D:0x23B7D+32], []byte{0})
			sl.Name = strings.ToValidUTF8(string(name), "?")
			sl.HR = int(binary.LittleEndian.Uint32(c[0x28:]))
			sl.Hours = int(binary.LittleEndian.Uint32(c[0x20:]) / 3600)
		}
		slots = append(slots, sl)
	}
	return slots
}

func restrictedName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("the character needs a name")
	}
	if utf8.RuneCountInString(s) > nameMax {
		return "", fmt.Errorf("the character's name can have up to %d characters", nameMax)
	}
	for _, r := range s {
		// ('<' starts a formatting code in the game's texts)
		if r != '<' && (r >= 0x20 && r < 0x7f || r >= 0xc0 && r < 0x100 && unicode.IsLetter(r)) {
			continue
		}
		return "", fmt.Errorf("the character's name can't have %q: use letters, digits and punctuation", r)
	}
	return s, nil
}

// whether a new character can be made as asked; the save as read
func (in *Install) checkRestricted(q *RestrictedReq) ([]byte, error) {
	name, err := restrictedName(q.Name)
	if err != nil {
		return nil, err
	}
	q.Name = name
	if q.Slot < 1 || q.Slot > 3 {
		return nil, errors.New("choose a save slot, 1 to 3")
	}
	if gameRunning() {
		return nil, errors.New("close the game first: it would overwrite the new character when it saves")
	}
	data, err := readSystem(in.saveDir())
	if err != nil {
		return nil, err
	}
	used := 0
	for _, s := range saveSlots(data) {
		if !s.Used {
			continue
		}
		used++
		if s.Slot != q.Slot && strings.EqualFold(s.Name, name) {
			return nil, fmt.Errorf("slot %d already has a character named %s: the mods tell characters apart by name", s.Slot, s.Name)
		}
	}
	if used == 0 {
		return nil, errors.New("create any character in the game first: the new one takes the game's event quests and item packs from it")
	}
	return data, nil
}

// the new character's data; donor is a character of the same save
func restrictedCharacter(donor []byte, q *RestrictedReq, now time.Time) ([]byte, error) {
	z, err := zlib.NewReader(bytes.NewReader(restrictedTemplate))
	if err != nil {
		return nil, err
	}
	c, err := io.ReadAll(z)
	if err != nil {
		return nil, err
	}
	if len(c) != charBytes {
		return nil, errors.New("the character template is damaged")
	}
	for _, s := range donorSpans {
		copy(c[s[0]:s[1]], donor[s[0]:s[1]])
	}
	for k := range palicoCount {
		r := palicoList + palicoBytes*k
		copy(c[r:r+32], donor[r:])
		copy(c[r+0x60:r+0x60+60], donor[r+0x60:])
	}
	binary.LittleEndian.PutUint32(c[zennySelect:], startZenny)
	binary.LittleEndian.PutUint32(c[zennyWallet:], startZenny)
	copy(c[0:32], q.Name)                            // the character select's
	copy(c[0x23B7D:0x23B7D+32], q.Name)              // the character's
	for i, u := range utf16.Encode([]rune(q.Name)) { // the guild card's
		binary.LittleEndian.PutUint16(c[0xC71BD+2*i:], u)
	}
	if q.Female {
		c[0x244], c[0x23B4B], c[0xC71D9] = 1, 1, 1
	}
	// a guild card ID of its own (the fourth byte is the same on a save's characters)
	id := c[0xC7A6D : 0xC7A6D+8]
	if _, err := rand.Read(id); err != nil {
		return nil, err
	}
	id[3] = donor[0xC7A6D+3]
	binary.LittleEndian.PutUint32(c[0x2bfb:], uint32(now.Unix())) // made now
	return c, nil
}

// createRestricted makes the character, after copying what it changes to a backup folder; that folder
func (in *Install) createRestricted(q *RestrictedReq) (string, error) {
	data, err := in.checkRestricted(q)
	if err != nil {
		return "", err
	}
	s := q.Slot - 1
	slots := saveSlots(data)
	replaced := slots[s] // (a used slot's character goes; the backup has it)
	donorSlot := slices.IndexFunc(slots, func(sl SaveSlot) bool { return sl.Used })
	d, err := slotOffset(data, donorSlot)
	if err != nil {
		return "", err
	}
	c, err := restrictedCharacter(data[d:d+charBytes], q, time.Now())
	if err != nil {
		return "", err
	}
	o, err := slotOffset(data, s)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(in.saveDir(), "save_0")
	backup := filepath.Join(in.saveDir(), "custom-quest-backups", time.Now().Format("2006-01-02_15-04-05"))
	if err := os.MkdirAll(backup, 0o755); err != nil {
		return "", err
	}
	for _, f := range []string{"system", "system_backup", "campaign_flags.bin", "custom_quest_flags.bin", "shop_unlocks.bin", "shop_new.bin"} {
		if err := copyIfThere(filepath.Join(dir, f), filepath.Join(backup, f)); err != nil {
			return "", err
		}
	}
	// the list first: should writing the save fail, a name in the list without a character does nothing
	if err := in.setRestricted(q.Name, true); err != nil {
		return "", err
	}
	copy(data[o:o+charBytes], c)
	data[saveHead+4+s] = 1
	if err := writeFileAtomic(filepath.Join(dir, "system"), data); err != nil {
		in.setRestricted(q.Name, false)
		return "", err
	}
	// the game writes system_backup like system, under a header of its own: so does this. (Should it fail, system
	// has the character, and the game writes the backup anew at its next save.)
	if b, err := os.ReadFile(filepath.Join(dir, "system_backup")); err == nil && len(b) == len(data) {
		copy(b[saveHead:], data[saveHead:])
		_ = writeFileAtomic(filepath.Join(dir, "system_backup"), b)
	}
	// files other mods keep for this slot belong to a character that is gone
	for _, f := range []string{fmt.Sprintf("mhgu-sdk-%d.json", s), fmt.Sprintf("mhgu_de_%d.bin", s+1),
		fmt.Sprintf("mhgu_de_%d_eq0.bin", s+1), fmt.Sprintf("mhgu_de_%d_eq1.bin", s+1),
		fmt.Sprintf("skill_simulator_character_%d.ini", s+1)} {
		if isFile(filepath.Join(dir, f)) {
			if err := os.Rename(filepath.Join(dir, f), filepath.Join(backup, f)); err != nil {
				return backup, err
			}
		}
	}
	// campaign progress, custom quest progress and shop unlocks are kept by name: a new character starts without any,
	// and a replaced one's go with it (unless another slot has that name)
	if replaced.Used && !strings.EqualFold(replaced.Name, q.Name) &&
		!slices.ContainsFunc(slots, func(o SaveSlot) bool { return o.Used && o.Slot != q.Slot && strings.EqualFold(o.Name, replaced.Name) }) {
		if err := in.setRestricted(replaced.Name, false); err != nil {
			return backup, err
		}
		if err := clearProgress(dir, replaced.Name); err != nil {
			return backup, err
		}
	}
	return backup, clearProgress(dir, q.Name)
}

func copyIfThere(from, to string) error {
	b, err := os.ReadFile(from)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return os.WriteFile(to, b, 0o644)
}

// the plugin's progress files (plugin/src/cquest.rs, lib.rs and extras/unlocks.rs): clear every record of this name
func clearProgress(dir, name string) error {
	var key [32]byte
	for i, u := range utf16.Encode([]rune(name)) {
		if 2*i+1 < len(key) {
			binary.LittleEndian.PutUint16(key[2*i:], u)
		}
	}
	same := func(k []byte) bool {
		low := func(b []byte) []byte {
			out := slices.Clone(b)
			for i := 0; i+1 < len(out); i += 2 {
				if out[i+1] == 0 && out[i] >= 'A' && out[i] <= 'Z' {
					out[i] += 'a' - 'A'
				}
			}
			return out
		}
		return bytes.Equal(low(k), low(key[:]))
	}
	zero := func(b []byte, from, n int) {
		if from >= 0 && from+n <= len(b) {
			clear(b[from : from+n])
		}
	}
	edit := func(file string, f func(b []byte) bool) error {
		p := filepath.Join(dir, file)
		b, err := os.ReadFile(p)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !f(b) {
			return nil
		}
		return writeFileAtomic(p, b)
	}
	err := edit("campaign_flags.bin", func(b []byte) bool {
		const main, ex, places, exPlaces = 275, 25, 2200, 200
		if len(b) < 8 || string(b[:4]) != "CMF1" {
			return false
		}
		all := int(binary.LittleEndian.Uint32(b[4:]))
		n, rec, changed := min(all, 16), 32+2*main, false
		ply := 8 + all*rec + 4*places
		for i := range n {
			o := 8 + i*rec
			if o+rec > len(b) || !same(b[o:o+32]) {
				continue
			}
			changed = true
			zero(b, o+32, 2*main)
			exr := ply
			if ply+4 <= len(b) && string(b[ply:ply+4]) == "PLY1" {
				zero(b, ply+4+i*main, main)
				exr = ply + 4 + n*main
			}
			if exr+4 <= len(b) && string(b[exr:exr+4]) == "EXR1" {
				zero(b, exr+4+4*exPlaces+i*3*ex, 3*ex)
			}
		}
		return changed
	})
	if err != nil {
		return err
	}
	err = edit("shop_unlocks.bin", func(b []byte) bool {
		const rec = 900 // the name, then the rank and the monsters hunted
		if len(b) < 8 || string(b[:4]) != "SHP1" {
			return false
		}
		changed := false
		for i := range int(binary.LittleEndian.Uint32(b[4:])) {
			o := 8 + i*rec
			if o+rec > len(b) {
				break
			}
			if same(b[o : o+32]) {
				changed = true
				zero(b, o+32, rec-32)
			}
		}
		return changed
	})
	if err != nil {
		return err
	}
	// (the shop's NEW marks: the whole record, so the new character starts as one never seen)
	err = edit("shop_new.bin", func(b []byte) bool {
		const rec = 32 + 2*512 // the name, then the items the shop has offered and those still NEW
		if len(b) < 8 || string(b[:4]) != "SHN1" {
			return false
		}
		changed := false
		for i := range int(binary.LittleEndian.Uint32(b[4:])) {
			o := 8 + i*rec
			if o+rec > len(b) {
				break
			}
			if same(b[o : o+32]) {
				changed = true
				zero(b, o, rec)
			}
		}
		return changed
	})
	if err != nil {
		return err
	}
	return edit("custom_quest_flags.bin", func(b []byte) bool {
		const v2, v2Bytes, xBytes = 700, 88, 12
		if len(b) < 8 || (string(b[:4]) != "CQF1" && string(b[:4]) != "CQF2") {
			return false
		}
		all := int(binary.LittleEndian.Uint32(b[4:]))
		rec, changed := 32+2*v2Bytes, false
		x := 8 + all*rec + 4*v2
		for i := range min(all, 16) {
			o := 8 + i*rec
			if o+rec > len(b) || !same(b[o:o+32]) {
				continue
			}
			changed = true
			zero(b, o+32, 2*v2Bytes)
			if x+8 <= len(b) && string(b[x:x+4]) == "CQX1" && i < int(binary.LittleEndian.Uint32(b[x+4:])) {
				zero(b, x+8+i*2*xBytes, 2*xBytes)
			}
		}
		return changed
	})
}

// -- the list the plugins read ---------------------------------------------------------------------------------

func (in *Install) restrictedPath() string { return filepath.Join(in.OutDir, restrictedList) }

func (in *Install) restrictedNames() []string {
	b, err := os.ReadFile(in.restrictedPath())
	if err != nil {
		return nil
	}
	var names []string
	for _, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			names = append(names, line)
		}
	}
	return names
}

func (in *Install) setRestricted(name string, on bool) error {
	names := slices.DeleteFunc(in.restrictedNames(), func(n string) bool { return strings.EqualFold(n, name) })
	if on {
		names = append(names, name)
	}
	if len(names) == 0 {
		if err := os.Remove(in.restrictedPath()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(in.OutDir, 0o755); err != nil {
		return err
	}
	return writeFileAtomic(in.restrictedPath(), []byte(strings.Join(names, "\n")+"\n"))
}

// what keeps a restricted character from getting everything: an older plugin here, or one of the three mods that are
// part of it now still installed and on (the plugin leaves their job to them)
func (in *Install) modWarnings() []string {
	var warnings []string
	if b, err := os.ReadFile(filepath.Join(in.OutDir, "plugins", "cq.nro")); err != nil || !bytes.Contains(b, []byte("item shop: ")) {
		warnings = append(warnings, "The plugin in this folder is missing or an older version: copy the whole Custom Quest folder over it.")
	}
	var old []string
	off := modsOff(in.Root)
	listed := isFile(filepath.Join(in.Root, "mods", "load_order.txt")) // (without it, a "_" folder is off)
	ents, _ := os.ReadDir(filepath.Join(in.Root, "mods"))
	for _, e := range ents {
		name := e.Name()
		if strings.HasPrefix(name, ".") || off[strings.ToLower(name)] || !listed && strings.HasPrefix(name, "_") {
			continue
		}
		dir := filepath.Join(in.Root, "mods", name)
		for _, depth := range []string{"", "*"} {
			files, _ := filepath.Glob(filepath.Join(dir, depth, "romfs", "nativeNX", "plugins", "*.nro"))
			if slices.ContainsFunc(files, func(f string) bool {
				n := strings.ToLower(filepath.Base(f))
				return n == "free_shop.nro" || n == "hunt_drops.nro" || n == "unlock_all.nro"
			}) {
				old = append(old, name)
				break
			}
		}
	}
	if len(old) > 0 {
		warnings = append(warnings, fmt.Sprintf("Delete these old mods from the mods folder, as Custom Quest does their job now: %s. (First move any character name .txt file you use to Custom Quest\\romfs\\nativeNX.)",
			strings.Join(old, ", ")))
	}
	return warnings
}

func (in *Install) restrictedInfo() RestrictedInfo {
	info := RestrictedInfo{SaveDir: in.saveDir(), Warnings: in.modWarnings(), Restricted: in.restrictedNames(), Slots: []SaveSlot{}}
	data, err := readSystem(info.SaveDir)
	switch {
	case err != nil:
		info.Problem = err.Error()
	default:
		info.Slots = saveSlots(data)
		used := 0
		for _, s := range info.Slots {
			if s.Used {
				used++
			}
		}
		if used == 0 {
			info.Problem = "create any character in the game first"
		}
	}
	return info
}
