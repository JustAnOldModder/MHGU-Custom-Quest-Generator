package main

// A monster's options in the quest: Hyper and Always Enraged, together or alone.
//
// Hyper is the game's own: byte 3 of the boss record (mAuraType, an s8 property: cQuestData +0x67 + 14 k) = 1. The
// game loads a Hyper monster's files only for that value, so that byte keeps the game's own values: 0, 1, and 6 for
// Bloodbath Diablos with Always Enraged (the game's own byte for its last, all-red stage: 0xd3522c, 0xd34dcc).
//
// Always Enraged is the plugin's (cq.nro). It is kept in a field none of the game's quests use (0 in all of them):
// questData +0x45 (u32), the property mFailedRemVillagePoint (s32 at cQuestData +0x44, 0x371a50, by its name the
// Wycademy points of a failed quest), which the game sends to the other players with the quest's data (0x396e40). Bit
// 2 k is Always Enraged of boss k (0..4, the record's own order). The plugin reads it in the running quest's data, for
// our quest IDs only. A side effect: a failed quest with the option may give that many Wycademy points (at most 341).
//
// Always Swimming (Plesioth, bit 2 k + 1) was offered from test 11 to test 15 and removed in test 16 (the user's
// choice): a quest saved with it reads it no more, and saving it again drops the bit.
//
// Maker tests 11 to 13 wrote the options in byte 3 instead: 0x81 Always Enraged, 0x8a Always Swimming, 0x90 both,
// 0x82 / 0x88 / 0x91 the same with Hyper, 3 Plesioth swimming (test 11). Still read here (swimming dropped) and by the
// plugin; saving the quest again writes it the new way.
const (
	auraHyper   = 1
	emPlesioth  = 0x0a
	emBloodbath = 0x407
	auraFinal   = 6 // Bloodbath Diablos: its last rage stage from the start (the game's own)
	auraSwimOld = 3 // maker 1.5 test 11: Plesioth's Always Swimming (read as no option)
	qdOptions   = 0x45
)

// option bits of a boss (bit 2 k + 1, Always Swimming until test 15, is no longer read or written)
const (
	optEnraged = 1
	optSwim    = 2
)

// test 12 / 13's byte 3 codes: [options][Hyper]
var auraCodes = [4][2]int{{0, 1}, {0x81, 0x82}, {0x8a, 0x88}, {0x90, 0x91}}

// a boss's byte 3: the game's own values (Hyper only where the game has the monster Hyper: validate)
func encodeAura(em int, hyper, enraged bool) int {
	switch {
	case hyper:
		return auraHyper
	case em == emBloodbath && enraged:
		return auraFinal
	}
	return 0
}

// the options a boss's byte 3 holds (the game's own quests: 0 or 1; tests 11 to 13 had the options there too; their
// swimming codes read as no option)
func decodeAura(em, aura int) (hyper, enraged bool) {
	switch {
	case aura == auraFinal && em == emBloodbath:
		return false, true
	case aura == auraSwimOld && em == emPlesioth:
		return false, false
	}
	for o, hs := range auraCodes {
		for h, v := range hs {
			if v == aura {
				return h == 1, o&optEnraged != 0
			}
		}
	}
	return false, false
}

// Frenzy (bits 10 + 2 k, two per boss): 0 none, frzStart frenzied from the start, frzLater turns frenzied in the hunt
// (the states 1 and 2 of DE's list, which the plugin writes for the quest)
const (
	frzStart = 1
	frzLater = 2
	frzShift = 10
)

// the quest's option field for its bosses (in the record's order)
func optionBits(bs []Boss) int {
	v := 0
	for k, b := range bs {
		if k >= 5 {
			break
		}
		if b.Enraged {
			v |= optEnraged << (2 * k)
		}
		if b.Frenzy == frzStart || b.Frenzy == frzLater {
			v |= b.Frenzy << (frzShift + 2*k)
		}
	}
	return v
}

// the Hyper part alone: the byte the game's own quests would hold (the quest icon's)
func (b *Boss) hyperAura() int {
	if b.Hyper {
		return auraHyper
	}
	return 0
}
