package main

// DE facts the maker needs that DE's files do not say (from DE's allocations.toml):

// DE's quests that run on another map than their stage byte names (DE's stage aliases: Battlequarters, Heaven's
// Mount, Sunken Hollow, Speartip Crag ...): their map says nothing about the GU map of that number.
var deAliasQuests = map[int]bool{738: true, 744: true, 841: true, 10445: true, 10547: true, 10549: true, 10552: true,
	10553: true, 10776: true, 10790: true, 10791: true, 10792: true, 10796: true, 10797: true, 11137: true, 11142: true,
	11256: true, 11372: true, 11383: true, 11385: true, 11391: true, 11392: true, 11394: true, 11395: true, 11396: true,
	11427: true, 11428: true, 11491: true, 11492: true, 11494: true, 11495: true, 11496: true,
	// newer DE: Oroshi Kirin's and White Monoblos's Everwood quests (stage 24)
	1074: true, 11154: true, 1076: true, 11155: true}

// DE monsters left out: they need DE's own maps or quests (Gogmazios, Dalamadur and Shah Dalamadur with their tails,
// Dah'ren Mohran, Rusted Kushala Daora) or are small monsters (Delex). Oroshi Kirin and White Monoblos are in, with
// no map of their own (their DE quests are on Everwood), so every map shows the not-in-the-game's-quests warning.
var deExcluded = map[int]bool{0x59: true, 0x5a: true, 0x15a: true, 0x5b: true, 0x15b: true, 0x5c: true, 0x118: true,
	0x1031: true}
