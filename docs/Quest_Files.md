# Quest files

What a custom quest is made of on disk, field by field, as the maker writes it and as the game and the plugin read
it. Paths are under the mod's `romfs/nativeNX`. `<ID>` is the 7-digit quest ID.

## 1. The files of a quest

| File | Read by | What |
|---|---|---|
| `loc/arc/quest/q<ID>.arc` | the plugin (its image, online and offline) | the whole quest: questData, questLink, texts and every resource it names |
| `loc/arc/quest/q<ID>.cqid` | the plugin, at start | the quest's serial, and since 1.5 its tier (section 7) |
| `loc/quest/questData/questData_<ID>.ext` | the game's quest list loader | a copy of the archive's questData: the boards and lists read it |
| `loc/quest/questLink/questLink_<ID>.qdl` | | a copy of the archive's questLink, as DE writes it |
| `<lang>/quest/questData/questData_<ID>_<lang>.gmd` (7) | | copies of the archive's texts (eng, fre, ger, ita, spa, chT, chS), as DE writes them |
| `loc/arc/quest/q<ID>.ace` | the plugin | an Arena quest's loadouts (section 11; 1.5) |
| `loc/arc/quest/q<ID>.sur` | the plugin | a Surprise quest's archive as the other hunters get it online (section 13; 1.5) |
| `<lang>/quest/questData/questData_<ID>_<lang>_hidden.gmd` (7) | the plugin | a Surprise quest's texts as the others see them (1.5) |

The loose copies are the ones DE writes for its own quests. They must match the archive (`verify.py` checks it).
The map names in this file are the game's own short names.

## 2. The archive

MT Framework ARC as MHGU writes it: `ARC\0`, u16 version 0x11, u16 entry count, u32 0, then per entry 0x50 bytes
{char[64] path (backslashes, no extension), u32 type, u32 compressed size, u32 size | flags << 29, u32 offset}, then
the zlib streams. Every entry has flags 2; the data starts at the table's size rounded up to 0x8000.

Entry order, as in the game's and DE's quests (the game takes questData as the last entry and questLink as the
ninth from the end):

1. the resources the questLink names, in its slot order, each once
2. `loc\quest\questLink\questLink_<ID>`
3. the texts: `eng\quest\questData\questData_<ID>_eng`, then fre, ger, ita, spa, chT, chS
4. `loc\quest\questData\questData_<ID>`

| Type (DTI hash) | Entry |
|---|---|
| `0x1bbfd18e` | questData |
| `0x00e0bb1c` | questLink |
| `0x242bb29a` | text (GMD) |
| `0x2553701d` | `quest\boss\setEmMain\<name>`: a boss spawn set (32 bytes, section 12) |
| `0x32ca92f8` | `quest\zako\emSetList\<name>`: a small monster list |
| `0x5b3c302d` | `quest\rem\<name>`: a reward table (184 bytes) |
| `0x54539aee` | `quest\supp\<name>`: a supply box (40 x {u16 item, u8 count, u8 delivery label}); a quest's own is `supp_<ID>` |
| `0x26bec21c` | `quest\plus\questPlus_<number>`: extra quest settings (25 bytes) |

## 3. questData (369 bytes, little endian)

The order of the game's cQuestData properties. "New" is what a new quest gets; everything not written keeps the
base quest's value (`Maker.md` 6).

| Offset | Size | Field | The maker writes |
|---|---|---|---|
| `+0x00` | 12 | header `00 00 'K' 'C'`, u32 1, u32 0 | kept |
| `+0x0C` | u32 | quest ID | the ID |
| `+0x10` | u8 | quest type: 0 hunt, 1 slay, 2 capture, 3 gather, 4 hunt-a-thon, 5 multi-monster | 0, 1, 2, 4 or 5 |
| `+0x11` | u8 | board (10 = the Hub) | 10 |
| `+0x12` | s8 | star: 1-7 Hub, 11-14 G1-G4, 101+ Special Permit levels (116 = EX) | the star (116 for Musou too) |
| `+0x13` | u8 | rank tier: 1 Low, 3 High, 5 G (main `0x3a8d68`) | from the star |
| `+0x14` | u8 | map | the map |
| `+0x15` | u8 | start: 0 base camp, 1 random | |
| `+0x16` | u8 | time limit, minutes | |
| `+0x17` | u8 | faints | |
| `+0x18` | u8 | arena gear set (0 = the hunter's own gear) | 0 (an Arena quest's loadouts are the plugin's: section 11) |
| `+0x19` | u8 | music | kept |
| `+0x1A` | u8 | requirement 1 (section 6) | |
| `+0x1B` | u8 | requirement 2 | |
| `+0x1C` | u8 | 0 = both requirements must be met, 1 = either (main `0x3a3514`); 0 in every game quest | 0 |
| `+0x1D` | u8 | clear rule: 0 objective 1, 1 both objectives, 2 either (table main `0x162a75a`) | 0; 2 in a Hunt-A-Thon and in a Hunt all quest with Ahtal-Ka |
| `+0x1E` | u8 | repel condition (25 in the game's "...or repel it" quests) | 0 |
| `+0x1F` | u8 | objective 1: 1 hunt, 2 capture, 3 all large monsters, 4 slay a number of small monsters, 5 deliver, 7 deliver a Paw Pass Ticket, ... | 1, 2, 3 or 7 |
| `+0x20` | u16 | objective 1's monster | the target |
| `+0x22` | u16 | objective 1's count | 1 |
| `+0x24` | 5 | objective 2 (u8 type, u16 monster, u16 count) | 0; a Hunt-A-Thon's hunt of its monster (count = its restore); in Hunt all, hunt Ahtal-Ka x1 |
| `+0x29` | 5 | subquest (u8 type, u16, u16) | 0 |
| `+0x2E` | 3 | gathering levels | the base quest's for the rank |
| `+0x31` | u32 | contract fee | |
| `+0x35` | u32 | (unknown) | kept |
| `+0x39` | u32 | reward | a multiple of 100 z x faints |
| `+0x3D` | u32 | subquest reward | 0 |
| `+0x41` | u32 | Wycademy points | from the reward |
| `+0x45` | u32 | mFailedRemVillagePoint (the Wycademy points of a failed quest): 0 in every game quest | the monster options: bit 2 k = Always Enraged of boss k (1.5); 0 without |
| `+0x49` | u32 | subquest Wycademy points | 0 |
| `+0x4D` | u32 | HR points | |
| `+0x51` | u32 | subquest HR points | 0 |
| `+0x55` | 3 | extra reward draws | new: 0 |
| `+0x58` | 12 | 2 supply deliveries, {u8 label, u8 type, u16 monster, u16 count} | new: the first 1 and 1, the second 4 and 4, the rest 0; a Hunt-A-Thon's second: label 2, type 2 (that many hunted), its monster, the kills |
| `+0x64` | 65 | 5 boss records of 13 bytes (section 4) | the monsters |
| `+0xA5` | 3 | small monsters' HP, attack and other rows | |
| `+0xA8` | 10 | small monster set conditions (2 x 5) | new: 0 |
| `+0xB2` | u8 | spawn order of a multi-monster quest (`Maker.md` 6) | the order, or 0 |
| `+0xB3` | 20 | monster appear conditions (5 x 4) | new: 0 |
| `+0xC7` | 15 | intruder settings | new: 0 |
| `+0xD6` | 5 | board icons | the monsters' icons |
| `+0xDB` | u32 | (unknown) | kept |
| `+0xDF` | 140 | 7 text references {u32 `0x242bb29a`, char[16] `<ID>_<lang>`} | for the ID |
| `+0x16B` | u32 | set by the Hub's special boards only | 0 |
| `+0x16F` | u16 | flags: bit 0 urgent quest, bit 3 key quest | new: 0x300 |

**The hunt-all objective** (objective 3; the kill tally main `0x3a75c8`, its branch at `0x3a7afc`) is done when every
boss slot that spawned (quest `+0x12d8 + 16 i`) has its kill bit and as many slots spawned as the quest has bosses
(loader entries `+0x1324 + 36 k`). A spawn order's next group comes in when no boss is left on the map
(`Maker.md` 6). A boss that never falls (Ahtal-Neset) keeps both from happening: `Maker.md` 12.

**The faint rule.** At quest start the game sets the faint limit to the faints, the penalty to reward / faints
(rounded down), and the limit to faints + 1 when reward / penalty leaves a remainder (main `0x3abc00`; 0 when the
reward is less than the faints). So a reward must be a multiple of the faint count, as every game quest's is.

## 4. A boss record (13 bytes)

| Offset | Field |
|---|---|
| `+0` | u16 monster ID: variant << 8 \| number (0x139 = em057 variant 1, Stygian Zinogre) |
| `+2` | subtype (for Deviants, the AI tier: 0, 1, 2) |
| `+3` | aura (mAuraType): 1 = Hyper (the game loads Hyper files only for 1); 6 = Bloodbath Diablos in its last stage from the start (the maker's Always Enraged) |
| `+4` | restore |
| `+5` | HP row of `em_nando_tbl` |
| `+6` | attack row |
| `+7` | other row (defense, part HP...) |
| `+8` | difficulty |
| `+9` | u16 size, percent |
| `+11` | size table |
| `+12` | stamina table |

## 5. questLink (308 bytes)

Header `00 00 'K' 'C' 01 00 00 00`, then 15 slots of {u32 type, char[16] name}:

| Slot | What | Empty |
|---|---|---|
| 0-4 | boss spawn sets, one per boss record (the game's names, or a quest's own `b_q<ID>_<k>`: section 12) | `b_m00em000_00` |
| 5-7 | small monster lists | `z_m00d_000` |
| 8-12 | rewards: main, second, two extra, subquest | `rem_000000` |
| 13 | supply box (the game's, or a quest's own `supp_<ID>`) | |
| 14 | questPlus number (4 digits) | `0000` |

## 6. Requirements

A requirement is an index into the game's table at main `0x1753ec8` (50 rows of {u8 kind, u8, u16 p1, u16 p2}); its
text is `questMessage` entry 48 + the index. The checker (main `0x3bcac4`) runs at the counter for both
requirements when a hunter takes or joins a quest (main `0x54c130`, `0x54ce08`, `0x780728`). An index past 49 reads
whatever follows the table (row 50 has kind 255, which never passes).

| Index | Text | Kind: the check |
|---|---|---|
| 0 | None | |
| 1-19 | HR 2, 3, ... 13, 20, 25, 30, 45, 50, 60, 100 and up | 1: Hunter Rank from p1 to p2 (999) |
| 20-33 | Great Swords only ... Bows only | 3: the weapon's type is p2 |
| 34, 35 | Blademasters only, Gunners only | 3: a blade or a gun |
| 36-41 | Guild, Striker, Aerial, Adept, Valor, Alchemy Style only | 4: the hunter's style is p2 |
| 42, 43 | No Prowlers, Prowlers only | 5: Prowler or not |
| 44 | RARE 1 weapons only | 3: the weapon's rarity is p2 (0 = RARE 1) |
| 45 | No armor/talismans | 2: armor slots and the talisman empty |
| 46 | On-site items only | 7 |
| 47-49 | One, Two, Three players max | 6: at most p2 players |

The maker offers every row but 43. The game's own quests use Hunter Rank rows (1-12 and 19), 45 (two event quests),
46 (Special Permits, as the second requirement) and 48 (arena quests); 40 and 41 appear only in two placeholder
quests.

## 7. The serial file (`q<ID>.cqid`)

8 bytes: `CQID` and a u32 serial, random and never 0, new on every save. The plugin compares it with the serial it
kept for the quest's slot: another serial means another quest, whose clear and NEW marks start over. A quest
without the file has serial 0 (the bundled EX hunts).

Since 1.5 the maker adds `CQT1` and a u32 tier: 117 for Musou, else 0 (the game sees a Musou quest as EX, star 116).
The plugin reads only the first 8 bytes.

## 8. The flags file (`custom_quest_flags.bin`)

In the save folder (the game's savedata). Little endian:

| Part | Size | What |
|---|---|---|
| magic | 4 | `CQF2` (`CQF1` in builds 7-16: the same without the serials) |
| records | u32 | number of hunter records, 16 at most |
| per record | 208 | 32-byte key (the hunter's name, UTF-16, zero padded), 88 bytes of cleared bits, 88 bytes of NEW-seen bits (bit k = slot k) |
| serials | 700 x u32 | per slot, the serial of the quest its bits belong to |
| Arena part (1.5) | | `CQX1`, then per record the bytes 88-99 of both bit maps (slots 700-799), then 100 serials. Build 20 reads the file up to here and drops this part when it writes |

## 9. The EX hunts of 1.4

18 EX hunts, one per Deviant, at the EX tier (star 116), 10 minutes, 3 faints, requirement HR 100 and up. They came
from the author's earlier quest pack (`History.md` 2) and with the 1.4 release; the 1.5 release holds no quests, so
that copying it over 1.4 keeps them as they are (and any edits). They stay in the repository (`mod/romfs`). Board
10, G Rank, no serial file.

| ID | Title | Monster | Map | Reward | MD5 of the archive |
|---|---|---|---|---|---|
| 1080000 | Redhelm EX: Hunt | Redhelm Arzuros (0x43c) | S. Pinnacle | 31200 | `0d0bc115df5edf82cd3cb04ca1925c06` |
| 1080001 | Snowbaron EX: Hunt | Snowbaron Lagombi (0x43d) | Polar Field | 33000 | `2d70fd94fe579a552787093265a41897` |
| 1080002 | Stonefist EX: Hunt | Stonefist Hermitaur (0x413) | Ingle Isle | 34800 | `6f1d928ba951fbafd777208fcf98f3d2` |
| 1080003 | Dreadqueen EX: Hunt | Dreadqueen Rathian (0x401) | Sanctuary | 38700 | `4045f363ddd6211a865bf27ed7e6e441` |
| 1080004 | Drilltusk EX: Hunt | Drilltusk Tetsucabra (0x442) | Ingle Isle | 36600 | `f83484af997b49e0533585e3704be76a` |
| 1080005 | Silverwind EX: Hunt | Silverwind Nargacuga (0x425) | S. Pinnacle | 40500 | `b33831ed3fafb19d2d6c7a7046c5ae5c` |
| 1080006 | Crystalbeard EX: Hunt | Crystalbeard Uragaan (0x42d) | Ingle Isle | 42300 | `5e4f4e722f6869cbfe281a4e59c4595f` |
| 1080007 | Deadeye EX: Hunt | Deadeye Yian Garuga (0x412) | Sanctuary | 44100 | `04223f24f347307e62309fa3e970206c` |
| 1080008 | Dreadking EX: Hunt | Dreadking Rathalos (0x402) | Ingle Isle | 45900 | `5a563d9c70ce97de15a53f7cc5cab69b` |
| 1080009 | Thunderlord EX: Hunt | Thunderlord Zinogre (0x439) | Sanctuary | 48000 | `42389362e7e21230b3c73e2e21e2541c` |
| 1080010 | Grimclaw EX: Hunt | Grimclaw Tigrex (0x420) | Sanctuary | 49800 | `1350d3325685af4182c34a0b69b461fc` |
| 1080011 | Hellblade EX: Hunt | Hellblade Glavenus (0x450) | Ingle Isle | 51600 | `9290f9964920d0ba06e4fc5786210802` |
| 1080012 | Nightcloak EX: Hunt | Nightcloak Malfestio (0x44f) | Sanctuary | 37800 | `ff217b33bd09bd8ff229d4e5e70a97e1` |
| 1080013 | Rustrazor EX: Hunt | Rustrazor Ceanataur (0x414) | Ingle Isle | 39600 | `fea5c9568ef19cd86af42590cd2cb5dc` |
| 1080014 | Soulseer EX: Hunt | Soulseer Mizutsune (0x452) | S. Pinnacle | 51600 | `57dddb9f466dd08ff12cc7003c7e934e` |
| 1080015 | Boltreaver EX: Hunt | Boltreaver Astalos (0x451) | Sanctuary | 51600 | `54aa2377db53038b9a1f68cb7b65c89f` |
| 1080016 | Elderfrost EX: Hunt | Elderfrost Gammoth (0x453) | Polar Field | 51600 | `bbd171c886f7cfab35ea7a612ebe6712` |
| 1080017 | Bloodbath EX: Hunt | Bloodbath Diablos (0x407) | Ingle Isle | 53400 | `2d16c05868682f56b50a346c116b3f96` |

Every reward is a multiple of 300 z, so each quest has its 3 faints.

## 10. The online image

What the plugin hands the game for one of our quests, and what the game sends to the other players:

| Part | Size | What |
|---|---|---|
| ID | u32 | the quest ID |
| size | u32 | the packed archive's size |
| packed archive | up to 0x1BF8 | the quest archive's header and table, then each entry's zlib stream right after the table, the table's offsets set to match |

0x1C00 bytes in all (the game's buffer and network message). The plugin builds it from the quest's archive each
time the quest is picked; the maker warns when a quest wouldn't fit. A Surprise quest sends its hidden copy's image
(section 13) and an Arena quest its loadout entry in the 0x800-byte buffer beside the image (section 11,
`Plugin.md` 12).

## 11. Arena loadouts (`q<ID>.ace`, 1.5)

| Part | Size | What |
|---|---|---|
| magic | 4 | `CQAE` |
| version | u32 | 1 |
| source | u32 | 0 (a game Arena quest the loadouts came from, in test builds) |
| size | u32 | the entry's size |
| entry | 942 | `cAcPlayerEquip` as the game's `ac_pl_equip` holds it (read by main `0x346544`) |
| slots | 4 + 5 | `CQAX` and the five talismans' real slot counts |

The entry: u32 quest ID, a byte (2), the grades' time limits (3 u32, seconds) and points (3 u32), 5 loadouts of 182
bytes, 3 bytes. A loadout: weapon type, level, u16 weapon, 3 u16 decorations, the bowgun's attachments, the style,
3 u16 Hunter Arts, 14 bytes (the talisman's skills and points; the kinsect's type, level, power, speed and stamina,
each + 1), 5 armor pieces {u16 series, level, 3 u16 decorations}, the talisman {u16 name, level, 3 u16
decorations}, 24 pouch slots {u16 item, count}, 8 ammo or coating slots. The game gives an Arena talisman 3 slots
(main `0x3c1ce0`), so its real slots are kept after the entry; the plugin reads only the entry.

## 12. Spawn files (`quest\boss\setEmMain\<name>`)

32 bytes: f32 1.0, u32 1 (one point), u32 start state, u32 area (the game's own area numbers), f32 angle in degrees,
f32 x, y, z. The game's quests use 488 of them (547 with DE's); 33 have a start state other than 0, nearly all for
the second monster of a two-monster quest (probably asleep). A boss uses the file named in its questLink slot.

The maker names the game's (or DE's) own files, which it copies into the archive. One kind is its own: when a chosen
start area's point has a start state other than 0, the quest gets a copy with state 0, `b_q<ID>_<k>` (k the boss),
in its archive (1.5, `Maker.md` 12). The game builds a resource's path from its folder and the questLink's name
(main `0x232300`, `0x3c3dd0`), so any name the archive holds works, as the quest's own supply table
`supp_<ID>` does (capture quests and Hunt-A-Thons).

## 13. The Surprise copy (`q<ID>.sur`, 1.5)

The quest's archive with two changes: the questData's board icons are all 42 (the game's ? icon) and the 7 texts
have the objective without the monster's name (Hunt-A-Thon: the objective and failure lines). The loose
`..._hidden.gmd` files hold the same texts; the plugin puts them in the quest's data message online
(`Plugin.md` 13).
