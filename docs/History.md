# History

Every build tested in game, what was found, why, and what changed. Builds 1-15 and tests 16-23 were all made and
tested on 23 December 2026, the 1.5 tests (section 11) on the 24th, by the author with a friend for the online
tests.

## 0. The goals

Set at the start:

- a "Custom Quest" tab for Low, High and G Rank, in the Hub;
- made for MHGURecomp 0.23.5 with MHGU Definitive Edition and 0-mhgu-sdk v8, and must not conflict with the SDK;
- for a public release; only the game's and DE's monsters and maps;
- a desktop program to make the quests, balanced automatically with overrides;
- objectives: Hunt / Slay one monster, and arena-style multi-monster quests;
- it replaces the author's earlier quest pack ("Custom Quests": 18 Deviant EX quests and DE's quest 11493).

## 1. The tab (builds 1-16)

Each build was a plugin with three test quests: 10800, 10900 and 11500, copies of the game's 10101, 10401 and 11101
with a new title (`tools/history/clonequest.py`).

| Build | Found in the build before | Why | Change |
|---|---|---|---|
| 1 | | | Our boards for the Hub's unused tabs 8-10, our entry codes 7-9 in the rank tab list, the "Custom Quest" label, the quest list block at 2048. The tab showed in the Hunters' Pub only (town 7) |
| 2 | The test quests never reached the boards | The loader (main `0x3b8090`) reads a quest's star from its ID's digits and dropped 108xx and 115xx | Loader filter hooked: ours always load |
| 3 | Low Rank's tab row drew 8 stars and an Event button, then the game crashed; High Rank showed extra "HR7" tabs; G Rank's stars were gone | The tab row draw (main `0x616574`) draws the stars as one range up to the last entry's code + 1; our code at the end set that range | Tab row hooked: the real range, then our button drawn as the game draws the button of code 0xf |
| 4 | The cursor wrapped before reaching our tab | The builder set the tab cursor for the old count before our entry was added | Cursor set again for the new count |
| 5 | The cursor reached the tab; A did nothing | A star tab opens when one of its quests passes main `0x54af8c`, which asks the game's quest-open script about a non-event quest: the script says no to a quest it doesn't know | `0x54af8c` hooked |
| 6 | The tab opened with an empty list | The list builder (main `0x54b994`) asks the script (main `0x3b2174`) itself | `0x3b2174` hooked |
| 7 | The quests posted, played and cleared, but got no check mark, and NEW stayed | The save's cleared map has 2048 places; ours, at 2048 and up, fall past it into the seen map | The four flag functions hooked; flags kept in `custom_quest_flags.bin`, keyed by the first 32 bytes of the user data, taken for a hunter name |
| 8 | (logs) Both hunters of the test save had the same key | Those bytes are a vtable address, the same for every hunter; no name in the user data | One shared record for now; the town logged |
| 9 | The starter Hub had no tab | The Hub test took the Pub (town 7) only; build 8's log made the starter Hub look like town 6 | Towns 6 and 7 |
| 10 | The Village's 8-10 star tabs read "Custom Quest" | Town 6 is a village; the starter Hub is town 0 | Towns 0 and 7 |
| 11 | | | Installed quests found at start (the romfs for the 700 IDs) instead of a fixed list; the quest list header (the Event header's look and our title); the name search widened |
| 12 | No name in the user data | | The guild card searched, through a pointer that turned out to be the wrong manager |
| 13 | | | The save manager the constructor (main `0x3d8b10`) stores at `[0x188c56c]`; still no ASCII name |
| 14 | | | UTF-16 search: the name is at guild card `+0x20` |
| 15 | | | Flags keyed by that name; the shared record goes to the first hunter seen without one |
| 16 | | | Build 15 with a new label, for the first package with quests (test 16) |

## 2. The old pack's Deviant quests (tests 16 and 17)

The old pack replaced 18 of the game's own Special Permit quests (40116, 40216 ... 41816, the EX level of each
Deviant) with changed copies, and one of DE's (11493). In this mod they are custom quests of their own, so the
game's quests are its own again. `tools/history/migrate_old.py` moved them to 11500-11517 (G Rank, board 10, star
116 kept). 11493 was left out: the pack's copy was the same as DE's own quest by then.

**Test 16.** Everything worked, but some Deviant quests had 50 minutes, not 10.

**Why.** 7 of the 18 source archives still said 50 minutes (questData `+0x16`), in the archive and in the loose
questData.

**Fix (test 17).** The move sets 10 minutes in all 18, archive and loose copy. From test 17 the plugin's file is
`plugins/cq.nro`.

## 3. The maker (tests 18 and 19)

**Test 18** brought Custom Quest Maker 1.0 and eight quests made with it:

| | Quest | Star | What it tested |
|---|---|---|---|
| A | Great Maccao | Low Rank 2 | a plain hunt |
| B | Tigrex (Slay) | High Rank 6 | a Slay quest |
| C | Hellblade Glavenus | High Rank 7 | a Deviant |
| D | Pink Rathian (DE) | High Rank 6 | a DE monster under its own ID |
| E | Zinogre and Rathalos, Arena | G2 | two monsters together (spawn order 8) |
| F | Zinogre, Rathalos and Congalala | G3 | three monsters (spawn order 5) |
| G | Hyper Rathalos | G4 | Hyper |
| H | Stygian Zinogre (DE) | G4 | a DE monster under its own ID |

All passed. In F the third monster came only after the other two fell; it looked as if the Rathalos had to fall
first.

**Why.** Spawn order 5 means groups of 2, then 1: a group comes in when no monster of the last one is left (main
`0x3a08e8`, the group table at `0x162a680`). Order 8 is the one that keeps two on the map. F's own description had
promised the third monster "after one of them falls", which is order 8, and the window's names for the orders didn't
say how groups come in.

**Changes (test 19).** The orders are offered in words, only those that fit the number of monsters ("One at a time",
"Two at a time: the next one comes in when one of them falls", "In groups of 2, then 1"). An EX tier, asked for after
test 18: star 116, above G4, balanced on the game's EX Special Permit quests (their stat rows, size and AI tier for
the Deviants). DE monsters were no longer marked experimental after D and H.

Found in the maker's own tests before shipping: the map names were read two entries off (table main `0x1634f74`, not
`0x1634f7c`); the search for the game's folder under `data` didn't stop at the first match; a settings file with
single backslashes didn't load.

## 4. Test 19

All good, but a quest using the ID of a quest cleared and deleted before showed cleared from the start. And a clue:
the game's event quests only need the host to have them online.

## 5. Clears belong to quests, not IDs (tests 20 and 21)

**Why.** Clears are kept per slot (the ID's place), and the maker reuses free slots.

**Fix (test 20, plugin 17, maker 1.1).** Each quest gets a random serial in `q<ID>.cqid`. The flags file (now
`CQF2`) keeps the serial each slot's flags belong to; a quest with another serial loses its clear and NEW marks, for
every hunter (`Plugin.md` 6).

The fix worked. Wanted next: an edited quest should lose its check mark too, and White Monoblos and Oroshi Kirin,
which may work outside their DE maps, should be offered there.

**Changes (test 21, plugin 18, maker 1.2).** Every save gives a new serial. Oroshi Kirin and White Monoblos are
offered on every map, with the warning that the map isn't one of theirs.

## 6. Online (test 21)

**Why the quests weren't shared.** The game sends a quest to the other players only when it is an event quest (an
ID with millions digit 1): it loads it from an image and sends that image (`Plugin.md` 8). Our Hub IDs (10800...,
11500...) weren't.

**Change (test 21).** Quest IDs in the event range, 1090000 + slot (Low / High) and 1190000 + slot - 200 (G), and
`event_image`, which builds the image from the quest's archive. Two test quests: 1090199 (Great Maccao) and
1190499 (Stygian Zinogre, DE).

**Test 21.** Online with a friend without mods works (the host's log: the image sent to everyone, the
quest cleared with 2 hunters). The DE test couldn't be done: 1190499 was a Prowler quest. "No quest should be Prowler
only."

## 7. Hunter event IDs (test 22, plugin 19, maker 1.3)

**Why.** An event ID's hundred-thousands digit 1 makes a Prowler quest (the game's 111xxxx are its Prowler event
quests); its ten-thousands digit picks the kind of event, and `(id / 100) % 100` a guild card counter.

**Change.** Every quest gets a hunter event ID: `10D 0 0|1 NN` with D 6-9 (`Plugin.md` 7). The maker moves quests of
earlier IDs to their slot's new ID when it starts, serial file included, so clears stay (`Maker.md` 8). The plugin
took the old IDs too for a while (dropped in build 20). The Deviant quests moved to 1080000-1080017; Snowbaron EX got
the `questPlus_0000` resource its archive had lacked since the old pack (`tools/quest/fixplus.py`).

Found in the maker's own tests: moving a quest renamed the path of every resource with the ID in it, but a supply
box named after the old ID is still named so in the questLink. Now only the questData, questLink and text paths
change.

## 8. A DE quest online (test 22)

A friend with DE couldn't see the monster of a Stygian Zinogre quest, and the quest's icon read Rathian. Both logs
sent were from the author's game.

**Why.** Not the mod: the friend's game ran without DE.

- His hub had the same session code as in the no-mods test 15 minutes earlier. MHGURecomp makes a new code when a
  hub is made, so his game hadn't restarted, and mods load only when the game starts.
- His game still held the earlier test's Maccao quest and sent it when the author joined his hub.
- Without DE: no Stygian Zinogre model (em057 variant 1) to show, and the game's icon function (main `0x3a3178`)
  has no picture for DE's icon number (207), so the icon slot kept its default, Rathian.

He had forgotten DE. With DE loaded, all tests passed.

Custom Quest 1.3 was released from test 22 without its two test quests.

## 9. Finishing touches (test 23, plugin 20, maker 1.4)

The last list of requests, and what was found:

1. **The multiplayer HP bonus from MHGURecomp's menu didn't apply.** Not the mod. MHGURecomp's HP setting counts our
   quests as Hub quests and scaled them (`[hpscale] quest 1080018, 2 hunter(s) ... x 1.00 (the hub host's setting)`),
   but in a joined hub every game uses the hub host's settings. The friend hosted, with x1.00 for two hunters.
2. **Hunt and Slay seemed the same.** They are: both write objective 1 (hunt the target), and the quest type only
   names it on the board. The game's own Slay quests are monsters that can't be captured (Kirin, the Elder Dragons,
   Ahtal-Ka), and arena and challenge quests. The maker now has one Hunt objective and makes a Slay quest by itself
   for a monster the game only ever slays, with the game's own line ("Slay a Kushala Daora"). The text comes from a
   quest without a repel condition: those add "or repel it", and ours can't be repelled.
3. **A quest with 9 faints gave 10.** The game's faint limit comes from the reward (`Quest_Files.md` 3): with a
   reward that isn't a multiple of the faint count, one more faint fits. The maker rounds the reward to a multiple of
   100 z x faints, shows it, and fixes the rewards of earlier quests when it starts, keeping their serials. Every
   game quest with a reward follows this rule; the bundled quests already did.
4. **The ID ranges, to reserve them.** `README.md`, "Numbers the mod uses". The plugin no longer takes the old Hub
   IDs, so the event ranges are the only ones the mod uses.
5. **Requirements such as Low / High / G Rank gear only, or no gear.** The game's own requirement table
   (`Quest_Files.md` 6) has two slots per quest, both checked by every player's game when taking or joining the
   quest, mod or not. The maker offers both, with every rule of the table but "Prowlers only": "No armor/talismans"
   is the game's "no gear" (a weapon is still needed). The game has no rank-of-gear rule; one checked by the mod
   alone wouldn't apply to players without it, and an index past the table fails for them. It was left
   out.

All good.

## 10. Custom Quest 1.4

Test 23's files, published as MHGU Custom Quest Generator under the MIT license: the README names the project and
its license, `LICENSE.txt` and `THIRD_PARTY_NOTICES.txt` were added, and the maker was rebuilt from the published
source after comment-only edits (`README.md`).

## 11. Custom Quest 1.5 (maker tests 1-16, plugin builds 21-30)

The requests after 1.4, in the order they came, and what each test found.

1. **Arena quests** (plugin 21). An ID with a 2 in its ten-thousands digit is a challenge quest to the game: the
   hunters take one of 5 fixed loadouts. Ours became 1020100-1020199 and the plugin gives the game their loadouts
   (`Plugin.md` 12). The first test: the list, the loadout choice, the gear and the rewards worked, but no grade at
   the end: the game grades only the 60 quests of its own Arena list. Plugin 22 writes the time, grade and points for
   ours.
2. **A loadout editor** (tests 2-4). First the game's own Arena loadouts were offered, then the loadouts were made
   from scratch with the game's gear tables. The talisman part follows the game's talisman maker (main `0x14bba8`:
   its skill tables, slot table and name rule), so only a talisman the game could give is accepted; 21 of the game's
   own 55 Arena talismans are not, and are corrected with the least change. In test 3 the Arena monsters were as weak
   as in the game's Arena quests, whose rows the maker had taken (the user's log: HP row 25 where a normal 7-star
   quest has 49): an Arena quest is now balanced as any other.
3. **Capture, sizes, more monsters** (tests 5, 6). A Capture objective with capture supplies in the box. Sizes:
   a size other than 100 % is exact (the size table off), at 100 % random as in the game. Gogmazios, Dalamadur, Shah
   Dalamadur and Dah'ren Mohran from DE were added; test 8 took the last three out again at the author's choice.
4. **Hunt-A-Thon, Surprise, row limits** (test 7, plugin 23). A Hunt-A-Thon in the game's own format. Surprise
   quests: online, the others see the ? icon of the game's secret quests. HP and attack rows past the game's table
   take its first or last row.
5. **Musou** (tests 8, 9): EX with every monster's HP and attack rows at 140 and gold crown sizes, kept in the
   quest's `.cqid`. Every number past its range takes the range's end. The Arena pouch offers only items the game
   lets a hunter carry.
6. **A Surprise Arena quest failed to start online** ("Quest initiation failed. The quest data may be incorrect or
   out of date."). The host's departure builds the quest from its own broadcast image and compares it with the
   quest's data, icons included: the hidden image's ? icons didn't match. Plugin 24 leaves the icons out of that
   comparison for our Surprise quests.
7. **The others still saw "Hunt an Arzuros"** (plugin 24). The quest's data message carries its 7 texts, which the
   others' games show. Maker test 10 writes the hidden texts as loose files and plugin 25 puts them in the message.
   The author: all good.
8. **Monster options** (plugins 26-29, tests 11-14). Plesioth always swimming and Bloodbath Diablos in its last,
   all-red stage from the start, then Always Enraged for every monster. Plugin 27 read the options when a monster
   spawned and saw none (the user's log): plugin 28 reads them from the running quest's data, by the monster's ID, and
   puts Bloodbath in its last stage itself if the game didn't. Hyper could not go with them, because the game loads
   a Hyper monster's files only for byte 3 = 1: plugin 29 and test 14 keep the options in a field of their own
   (`Quest_Files.md` 3). The author: Always Enraged works; Always Swimming was taken out in test 16.
9. **Ahtal-Ka** (test 13). It didn't work, on its own map either: it needs Ahtal-Neset, which the game's Ahtal-Ka
   quests have as their second boss. The maker adds it, and Ahtal-Ka then works on any map (the author's test).
10. **Start areas** (test 15): the area where each monster starts, by the game's area numbers (`Maker.md` 12).
11. **Ahtal-Ka in Hunt all large monsters** (test 16). At most 4 monsters of the user's and one Ahtal-Ka, as asked;
    and since Ahtal-Neset never falls, the game's hunt-all objective would never end and no spawn group could come
    after it. Ahtal-Ka and Ahtal-Neset now come last, together, with a second objective that ends the quest when
    Ahtal-Ka falls. The Ahtal-Ka icon Map Assist showed was the game's own Ahtal-Neset icon (the game's target box
    showed the same one): not the quest's, and Map Assist was left as it is.

DE's own maps (Battlequarters, Heaven's Mount, Speartip Crag) were asked about: DE swaps them in only for its own
quest IDs, and only DE has their per-map data, so they aren't offered.

## 12. Custom Quest 1.5

Plugin build 30 and maker test 16, with "Usual" taken out of the start area list (the usual area is shown selected)
and the version lines set to 1.5: plugin build 31, maker 1.5, built from the published source. The release holds no
quests, at the author's request, so that copying it over 1.4 keeps everyone's own; the 18 EX hunts stay in the
repository (`mod/romfs`).

## 13. Custom Quest 1.6 (maker tests 17-35, plugin builds 31-32)

Made and tested on 25 and 26 December 2026.

- Tests 17-21: Elzelion and the Estrellians, read from the player's own mods. Their bodies stay, so they come last
  or must be there from the start; an Estrellian needs its butterfly in the quest (without it the game crashed).
- Tests 22-25: the Frontier monsters, the MHXR monsters and the two Lightennas.
- Test 26: a quest with a missing loose file left the game loading for ever. The maker writes such files back from
  the quest's archive, and plugin build 32 leaves the quest off the list until then.
- Test 27: the Lightennas' bodies stay.
- Tests 28-29: the SP art of an Arena loadout; each monster's HP in its stats.
- Tests 31-33: the supply box, edited slot by slot. A slot holds no more than a hunter carries. A delivery's label
  is its condition: 1 timed, 2 a hunt, 3 a delivery of items, 4 the subquest.
- Tests 34-35: subquests (questData +0x29, their reward table in questLink 12) and the delivery conditions. The
  "after a hunt" delivery was taken out again: the subquest one does the same.

Test 30 (the mod monsters' quest board icons) was set aside and is not in 1.6.

## 14. Custom Quest 1.7 (maker 1.6.1 tests 1-19, plugin builds 33-48)

Made and tested from 26 to 28 December 2026.

- Deviants hit like their Special Permit quests; rewards only of the quest's rank (First-aid Med+ carves below a
  monster's rank); no Mounting subquest where it can't happen; Seltas Queen brings her Seltas; no random HP roll;
  Hunt All monsters that arrive together start apart.
- DE's Apex monsters and Frenzy: the plugin lends rows of DE's own quest list to the quest being played.
- Campaigns: the Hub's Campaign button, ranks HR1-HR7, G1-G4 and later EX, random campaigns, export and import.
- One rank list that scrolls, not two pages with tabs.
- Campaigns moved from IDs of their own to IDs kept among the custom quests'; only the one in play is in the game.
- Nakarkos in Low Rank stayed at 1 HP and never died, so it is High Rank and up only.
- Linux and macOS builds of the maker, built by GitHub.

## 15. Custom Quest 1.8 (maker 1.7.1 tests 1-13 and 1.8 tests 14-15, plugin builds 49-61)

Made and tested on 28 and 29 December 2026.

- Every hunter art and canteen dish, a free item shop and the materials of each hunt began as three mods of their own,
  then went into the plugin. The shop ended up selling at twice each item's value, with LR, HR and GR tabs that fill as
  the character hunts, and NEW on what was just unlocked.
- Restricted Mode: a campaign can bring a character of its own. The game keeps a character's money twice: a new one
  showed 0z until the maker wrote the wallet too.
- The shop's lists were corrected from the author's review: each item in one tab only, Deviants counting as their base
  monster, Seltas Queens as their Seltas, no account or pass items.
- Great Jaggi's materials did not unlock after a slay (the author's log): DE and mhgu-sdk patch the same instruction of
  the kill count, so the plugin notes the kills itself (plugin 58).
- Recent and Favorite quests showed our quests' numbers: our quests are now also on a list of the game's own.
- G Rank Nakarkos gave High Rank materials: a quest for a monster the game has no quest of at its rank kept the other
  rank's carve level. The maker writes the quest's own and repairs older quests.
- Campaign quests gave Hyper materials earlier than the game does: they are held back to the game's rank.
- DE's quests on DE's own maps lent their spawn points to the game's maps of the same number.
- Small monsters spawned in F. Slayground: taken out of every arena.
- New quests cost nothing to take, and Hunt all and Hunt-A-Thon pay more.
- A test build crashed on a NEON instruction MHGURecomp's interpreter lacks: the plugin is built without NEON.
- Fatalis, Crimson Fatalis and White Fatalis leave their bodies behind; Frenzy for Red Khezu and Purple Gypceros with
  DE 6.1.
