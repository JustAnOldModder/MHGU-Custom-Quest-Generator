package main

import "fmt"

// DE facts the maker needs that DE's files do not say (from DE's allocations.toml):

// DE's quests that run on another map than their stage byte names (DE's stage aliases: Battlequarters, Heaven's
// Mount, Sunken Hollow, Speartip Crag ...): their map says nothing about the GU map of that number.
var deAliasQuests = map[int]bool{738: true, 744: true, 841: true, 10445: true, 10547: true, 10549: true, 10552: true,
	10553: true, 10776: true, 10790: true, 10791: true, 10792: true, 10796: true, 10797: true, 11137: true, 11142: true,
	11256: true, 11372: true, 11383: true, 11385: true, 11391: true, 11392: true, 11394: true, 11395: true, 11396: true,
	11427: true, 11428: true, 11491: true, 11492: true, 11494: true, 11495: true, 11496: true,
	// newer DE: Oroshi Kirin's and White Monoblos's Everwood quests (stage 24)
	1074: true, 11154: true, 1076: true, 11155: true,
	// DE 6.0 and 6.1: the other quests of its monsters on Sunken Hollow, Heaven's Mount, Everwood, Tower Summit and
	// Battlequarters (the night Dunes has the Dunes' layout: not listed)
	740: true, 10554: true, 11141: true, 1077: true, 1073: true, 1080: true, 10683: true, 11153: true, 10579: true,
	11297: true, 11296: true}

// the monsters DE has Frenzy states for (the states 1 to 5 of its own list's rows, read from DE 6.0's subsdk1)
var frenzyEms = map[int]bool{}

// and those it has them for from 6.1 only: Red Khezu and Purple Gypceros (their start rows in DE's module/frenzy.c)
var frenzySince61 = map[int]bool{0x103: true, 0x109: true}

func init() {
	for _, e := range []int{0x1, 0x2, 0x3, 0x5, 0xf, 0x10, 0x11, 0x12, 0x13, 0x15, 0x17, 0x20, 0x2b, 0x39, 0x3d, 0x3f, 0x41, 0x42, 0x43,
		0x44, 0x45, 0x46, 0x4c, 0x4d, 0x101, 0x102, 0x105, 0x113, 0x115, 0x120, 0x139, 0x141, 0x142, 0x143, 0x145, 0x146, 0x14c, 0x207} {
		frenzyEms[e] = true
	}
	for e := range frenzySince61 {
		frenzyEms[e] = true
	}
}

// whether DE, as installed, has a Frenzy for the monster (a DE whose version cannot be read counts as a current one)
func (c *Catalog) frenzyOK(em int) bool {
	return frenzyEms[em] && !(frenzySince61[em] && olderThan(c.names.DEVersion, 6, 1))
}

// whether version v ("6.0.1", "6.1.0-pre.2") reads as older than major.minor
func olderThan(v string, major, minor int) bool {
	var a, b int
	if n, _ := fmt.Sscanf(v, "%d.%d", &a, &b); n != 2 {
		return false
	}
	return a < major || a == major && b < minor
}

// DE monsters left out: the tail halves of Dalamadur and Shah Dalamadur (a second boss of their quests, added for
// them), Rusted Kushala Daora (DE's own quests only) and a small monster (Delex). Oroshi Kirin and White Monoblos are
// in, with no map of their own (their DE quests are on Everwood), so every map shows the not-in-the-game's-quests
// warning; so does Gogmazios (its DE quests run on DE's Battlequarters, which DE loads for its own quests only).
// (maker 1.5 test 8: Dalamadur 0x5a, Shah Dalamadur 0x15a and Dah'ren Mohran 0x5c taken out again, the user's choice:
// DE builds their own maps only for its own quests)
var deExcluded = map[int]bool{0x5b: true, 0x15b: true, 0x118: true, 0x1031: true, 0x5a: true, 0x15a: true, 0x5c: true}

// monsters that only work on their own map: Dalamadur and Shah Dalamadur on stage 18, as DE's quests have them (DE
// loads its Speartip Crag there for its own quests only: module/port.c stage_of, by quest ID), Dah'ren Mohran and
// GU's Lao-Shan Lung on the Fortress (26)
var fixedStage = map[int]int{0x5a: 18, 0x15a: 18, 0x5c: 26, 0xc: 26}

// the only map a random quest puts these on (by hand, any map): Nakarkos (Wyvern's End), Amatsu (S. Pinnacle),
// Ahtal-Ka and DE's Gogmazios (Forlorn Citadel)
const (
	emNakarkos    = 0x54
	questNakarkos = 10722 // "Hellfire Star", the Hub's High Rank Nakarkos quest
)

var randomStage = map[int]int{0x54: 21, 0x3a: 18, 0x58: 27, 0x59: 27}

// Dalamadur's and Shah Dalamadur's tail halves: the second boss of their quests (DE's are so: head, then tail)
var deTail = map[int]int{0x5a: 0x5b, 0x15a: 0x15b}

// a monster that needs a second one to work: Ahtal-Ka (0x58) and Ahtal-Neset (0x57), boss 2 of both of the game's
// Ahtal-Ka quests (11432, event 1011030: same rows or close, size 100, table 0, both at the start). Without it Ahtal-Ka
// does not work, on its own map either; with it, on any map (the user's tests, 2026-12-24). The maker adds it (build)
// and takes it out of the list it shows (load), so a quest has at most 4 monsters of the user's with it, and one
// Ahtal-Ka. In a Hunt or Capture quest Ahtal-Ka is the target; in Hunt all large monsters it comes in last, with
// Ahtal-Neset (kaLast), since Ahtal-Neset never falls; no Hunt-A-Thon.
var companion = map[int]int{0x58: 0x57}

// Ahtal-Ka in Hunt all large monsters. The game's hunt-all objective (tally 0x3a75c8, its branch at 0x3a7afc) is done
// when every boss slot that spawned has its kill bit and as many slots spawned as the quest has bosses: Ahtal-Neset
// never falls, so it never is. A wave of the spawn order (questData +0xb2: groups of 1 or 2, the next one when no boss
// is left on the map) never comes after a group holding Ahtal-Neset either. So Ahtal-Ka and Ahtal-Neset are the last
// group, of two, and the quest has a second objective, hunt Ahtal-Ka, with clear type 2: either objective clears it
// (the game's Hunt-a-thons and Fungus Fetch, 505; the rule table 0x162a75a: 0 objective 1, 1 both, 2 either; the
// failure check 0x3a027c). By the time Ahtal-Ka comes in, every other monster is down.
func kaLast(bs []Boss) (k, tail int, ok bool) {
	for i, b := range bs {
		if t, ok := companion[b.Em]; ok {
			return i, t, true
		}
	}
	return -1, 0, false
}

// the spawn orders (questData +0xb2) that bring n bosses in as groups whose last one is two: Ahtal-Ka's and
// Ahtal-Neset's (types 0-7; type 8 brings them one by one)
func kaSpawnOK(v, n int) bool {
	t := spawnSplits()
	if v < 0 || v >= 8 {
		return false
	}
	left, last := n, 0
	for _, g := range t[v] {
		if left <= 0 || g == 0 {
			break
		}
		last = min(g, left)
		left -= last
	}
	return left == 0 && last == 2
}

// the second boss a monster brings (its tail half or companion), if any
func partnerOf(em int) (int, bool) {
	if t, ok := deTail[em]; ok {
		return t, true
	}
	if t, ok := companion[em]; ok {
		return t, true
	}
	t, ok := modPartner[em]
	return t, ok
}

// whether boss k is the partner the maker added for another boss of the list (Ahtal-Neset, Dalamadur's tail)
func isPartner(bs []Boss, k int) bool {
	for i, b := range bs {
		if t, ok := partnerOf(b.Em); ok && i != k && bs[k].Em == t {
			return true
		}
	}
	return false
}
