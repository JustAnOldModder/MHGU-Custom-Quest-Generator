# Custom Quest Maker (version 1.5)

A Go program (`maker/`, about 5800 lines and a 1050-line page). It reads the game's and DE's quests, offers
what they hold (monsters, maps, stats, rewards), and writes quests for the Custom Quest tab into its own mod folder.
Section 12 tells each of 1.5's additions in full; the sections before it name them where they fit.

## 1. The program

- `Custom Quest Maker.exe` sits in the mod folder (`MHGURecomp\mods\Custom Quest\`). It serves a page on
  `127.0.0.1` at a random port and opens it in Microsoft Edge's app mode (a window without tabs), else in the default
  browser. Every request carries a random token made at start. The program ends 5 seconds after the page's event
  stream closes, so closing the window ends it.
- Errors that stop it before the window (game files not found, names unreadable) show in a message box.
- Command line: `-mod <folder>` works on another mod folder, `-build <spec.json>` writes one quest without a window
  (prints its ID and notes), `-print-url` prints the window's address instead of opening it. The last two were made
  for testing.

## 2. Where it finds things

| What | Where |
|---|---|
| Its mod folder | the exe's folder; quests are written to its `romfs\nativeNX` |
| MHGURecomp's folder | the parent of `mods` |
| The game's files | the first of `data\nativeNX`, `data\romfs\nativeNX`, `data`, `romfs\nativeNX`, `game\nativeNX`, `game\romfs\nativeNX` under MHGURecomp's folder that holds `loc\arc\quest\q0010101.arc`, else a search of `data` (4 levels) |
| DE | the mod folder whose `romfs\nativeNX` (also one or two folders deeper) holds `mhgu_de` |
| Names | `resident.arc` and `resident_<language>.arc` in the game's `arc` folders, else found by a search |

`Custom Quest Maker settings.json` in the mod folder overrides the game's folder and DE's (`{"gameDir": "...",
"deDir": "..."}`). Single backslashes in a Windows path are accepted.

## 3. What it reads at start

- Every quest archive (`loc\arc\quest\q*.arc`) of the game and of DE: its questData, questLink, English title, and
  which archive holds each resource (spawn sets, small monster lists, rewards, supplies, questPlus). 8 archives at a
  time. The game's placeholder quests are skipped: IDs 90000-99999 and titles empty, "@" or starting with "dummy".
- The quests of its own folder whose IDs are ours.
- From `resident_<language>.arc`: `monsterName` and `questMessage` in each of the 7 languages (monster, map and
  requirement names). From DE: each monster's data file (`mhgu_de\<name>.bin`) for its ID and names.
- From `resident.arc`: `em_nando_tbl`, the stat rows (8 floats each; the first is the HP multiplier), and
  `em_size_scale_data`, each monster's crown sizes (Musou's gold crown size: section 12).
- The spawn files the game's and DE's quests use (`quest\boss\setEmMain\...`, 547 with DE): each one's area,
  start state and point, for the start areas (section 12).
- For the Arena loadout editor: the game's Arena quests on the Hub (20001-20011, the templates of ours) and the
  game's gear tables in `resident.arc` (`table\...`: weapons, armor, decorations, talisman tables, kinsects, Hunter
  Arts, items) with their English names. Without them the maker still works, without Arena quests.

Tables taken from the game's code (`tables.go`): monster ID -> registry index (main `0x1597ea4`), registry index ->
icon (`0x162e7f8`), map -> name entry (`0x1634f74`). From DE's `allocations.toml` (`detables.go`): DE's quests that
run on a map other than their stage number says (its stage aliases), and the DE monsters left out.

## 4. What it offers

- Monsters: every large monster of the game's quests with a registry entry and a name, and every DE monster that is
  the target of a DE quest. Left out: DE's Dalamadur and Shah Dalamadur with their tails, Dah'ren Mohran, Rusted
  Kushala Daora (they need DE's own maps or quests), Delex (a small monster) and Ahtal-Neset (the maker adds it to
  Ahtal-Ka's quests). 125 monsters with DE; Gogmazios joined in 1.5.
- Maps: for each monster, the maps where the game's or DE's quests have it (DE's stage-alias quests don't count).
  "Show every map" lists all 31 maps, with a warning that the monster may not work on a map it never appears on.
  Oroshi Kirin and White Monoblos have no map of their own outside DE's Everwood, so they always get the warning.
- Ranks: Low Rank 1-3 stars, High Rank 4-7, G Rank G1-G4 (stars 11-14), EX (star 116, the Special Permits' EX
  level) and Musou (saved as star 116 too: section 12). Edited quests keep another Special Permit level they
  already have (the old Deviant quests).
- Objectives: Hunt (one target, up to 4 other monsters), Capture, Hunt all large monsters (2-5 monsters),
  Hunt-A-Thon (one monster, 1-99 times) and Arena (a Hunt with 5 fixed loadouts, any rank). Capture, Hunt-A-Thon and
  Arena came in 1.5 (section 12).
- Per monster: Hyper where the game has the monster Hyper, Always Enraged, the start area, the size, and for a
  Deviant its AI tier (section 12).

## 5. Balance

With "Balance from the game's own quests" on, the maker fills stats, zenny and points; off, you type them.

- Reference quests: the Hub quests (IDs 10101-11499, board 10) of the game and of DE with one target, by star; the
  game's Hub multi-monster quests; for EX, the game's Special Permit EX quests (star 116, board 11).
- A monster with quests of its own at the star: the most common boss record of those (HP, attack and other rows,
  difficulty, size table, stamina, subtype) and their median size.
- Else the most common record of the star (or the nearest star of the rank), with the subtype the game gives that
  monster most. At EX: the EX Deviant quests' rows; the size table is the monster's G4 one.
- Deviants (ID variant 4) without a quest of their own at the star get the AI tier (the boss subtype) the Special
  Permits give at that level: 0 up to 5 stars and G2, 1 at 6-7 stars and G3-G4, 2 at EX.
- Multi-monster quests: each monster's HP multiplier, the fee, reward and HR points are scaled by the median ratio
  of the game's multi-monster quests with that many monsters to the one-monster quests of their star (HP through the
  `em_nando_tbl` multipliers, then back to the nearest row). When fewer than 3 game quests have that many monsters:
  for HP the median over all multi-monster quests (x0.75 if there are none), for money and points 0.45 + 0.4 x the
  number of monsters.
- Fee, reward and HR points: the medians of the star; the fee rounded to 50 z, the reward to 100 z per faint
  (section 6), HR points to 10.
- Requirement and start: the most common of the star. Small monsters' rows: the most common of the star.
- Wycademy points: the reward x the median ratio of the star's quests, rounded down to 10.
- Musou: EX's balance with every monster's HP and attack rows at 140 and a gold crown size. Arena quests are
  balanced as any quest of their star (the game's own Arena quests give their monsters far lower rows). With the
  balance off, the HP and attack rows, size, restore and AI tier are typed; the other rows, difficulty, size table
  and stamina always follow the balance.

## 6. Building a quest

**ID.** A new quest takes the first free slot of its range: Low / High Rank slots 0-199, G Rank 200-699, Arena
quests 700-799 (any rank). Its ID is the slot's event ID (`Plugin.md` 7, 12). An edited quest keeps its ID unless it
moves to another range (Low / High, G, Arena). A slot counts as taken when one of our quests uses it or its archive
exists.

**The base.** An edited quest starts from its own questData, so everything the maker doesn't manage stays. A new
quest starts from a game quest of the same kind: a Hub quest (board 10) with flags 0x300 or 0x308 and no arena gear,
of the same target, rank and nearest star first (a Capture quest: one of the game's capture quests; a Hunt-A-Thon:
a Hunt quest of the star; an Arena quest: the game's Arena quest nearest in rank). Its small-monster conditions,
appear conditions, intruders and extra reward settings are cleared, its flags set to 0x300 (not urgent, not a key
quest), and the usual supply deliveries set.

**Fields written** (`Quest_Files.md` 3 has the full layout): ID, quest type, board 10, star, rank tier, map, start
(camp or random), time, faints, no arena gear, requirements, clear rule, objectives 1 and 2, fee, reward, Wycademy
points, the monster options field, HR points, supply deliveries (a Hunt-A-Thon's ticket), the 5 boss records, small
monsters' rows, spawn order, icons, the 7 text references.

**Objective and quest type.** Hunt writes objective 1 (hunt 1 of the target). The quest type, which the game shows
on the board, is Slay (1) when the game's own quests only ever slay that monster (it can't be captured: Kirin,
Kushala Daora, Teostra, Chameleos, the Fatalis family, Lao-Shan Lung, Ahtal-Ka, Nakarkos and others), else Hunt (0).
Capture writes type 2, objective 2. Hunt all large monsters writes type 5, objective 3, and with Ahtal-Ka a second
objective, hunt Ahtal-Ka, with clear rule 2 (either). Hunt-A-Thon writes type 4, clear rule 2, objective 1 deliver a
Paw Pass Ticket and objective 2 hunt the monster as many times as it appears. An Arena quest is a Hunt or Slay
quest; its loadouts make it an Arena quest (section 12). The game plays Hunt and Slay the same way (`History.md` 9).

**Requirements.** Two, from the game's own table (`Quest_Files.md` 6): every player's game checks both when taking
or joining the quest, with or without the mod. "Prowlers only" isn't offered (custom quests are hunter quests). The
maker refuses two rules that can't both be met: two Hunter Ranks, two styles, two player limits, the same rule twice,
or two weapon rules no weapon meets (Bows only and Blademasters only).

**Faints and reward.** The game sets a quest's faint limit from its reward: the penalty is reward / faints, and the
limit is how many penalties the reward holds, one more when the division leaves a remainder (main `0x3abc00`). The
maker rounds the reward to a multiple of 100 z x faints, so the limit is the faint count chosen, and says so when it
rounds. All 1537 game quests with a reward are such multiples.

**Icons.** The board icons are those the game's single-monster quests of that monster show (by Hyper or not), else
the game's icon table + 1; DE monsters use DE's icon numbers (200 and up). Up to 5, one per different monster in a
Hunt all quest, the target alone otherwise. The monster the maker adds (Ahtal-Neset) gets none; Ahtal-Ka's is the
game's ? (42), as the game's Ahtal-Ka quests have it. A Surprise quest's hidden copy has 42 for every icon.

**Spawn order** (Hunt all, questData `+0xb2`). The game's table at main `0x162a680` gives group sizes per type:
0 = 1,1,1,1,1; 1 = 1,1,1,2; 2 = 1,1,2,1; 3 = 1,2,1,1; 4 = 1,2,2; 5 = 2,1,1,1; 6 = 2,1,2; 7 = 2,2,1. A group comes in
when no monster of the last one is left (main `0x3a08e8`). Type 8 keeps two on the map: the next comes in when one
falls. The window offers the orders that fit the number of monsters, in words ("One at a time", "Two at a time",
"In groups of 2, then 1"). With Ahtal-Ka, only the orders whose last group is two: it and Ahtal-Neset (section 12).

**Resources** (named by the questLink, copied into the archive):

| Slot | What the maker picks |
|---|---|
| Boss spawn sets (5) | the edited quest's own when the map, monster and start area are the same, else the set the game's quests (DE's, for a DE monster) use most for that monster on that map, else for the GU monster a DE monster stands in for, else any of the map's (noted). A set isn't used twice in one quest when another exists. A chosen start area: the monster's own set there, else another monster's point there (noted), as the quest's own file when its start state isn't 0 (section 12) |
| Small monsters (3) | the list the game's quests use most on that map at that rank (any rank if none); or none |
| Rewards (5) | those of a quest with the same target at the rank: the Hub's and the nearest star first, then Special Permits, villages and DE. You can name the quest. The second slot takes the second monster's in a Hunt all quest |
| Supplies | that quest's, unless it is of another rank: then the base quest's. Capture quests and Hunt-A-Thons get a table of their own, `supp_<ID>`, with the capture items or the Paw Pass Ticket added (section 12) |
| questPlus | the map's most common |

**Text.** Seven GMD files, one per language: title, client and description as typed (in every language; unchanged
text of an edited quest keeps its translations), and the game's own lines for the other monsters, objective,
failure and subquest. The objective line comes from a game quest with the same objective and target ("Slay a
Kushala Daora"), else another monster's with the name changed, never from a quest that also clears on a repel
("...or repel it"). A Hunt-A-Thon's objective and failure lines are the game's own Hunt-a-thon's, with the monster
and count changed. A description line over 40 characters is broken at spaces into lines of 36 at most; the window
counts lines (the game shows 7) and warns about titles over 30 characters and clients over 26.

**Files.** The archive `loc\arc\quest\q<ID>.arc`, the loose copies DE also writes (`loc\quest\questData`,
`loc\quest\questLink`, 7 GMDs), and the serial file `q<ID>.cqid` with a new random serial on every save
(`Plugin.md` 6) and the Musou tier. An Arena quest adds `q<ID>.ace`, a Surprise quest `q<ID>.sur` and 7
`..._hidden.gmd` texts (`Quest_Files.md` 1). When the packed archive (or its hidden copy) is too big to share online
the maker says how many bytes over it is.

## 7. Editing and deleting

Opening a quest fills the window from its files; "Balance" is off for it. The monster options, start areas, Arena
loadouts, Surprise and the Musou tier are read back too; the monster the maker added (Ahtal-Neset) is left out of the
list. Saving rewrites all its files with a new serial, so it shows uncleared and NEW in game. Spawn sets, small
monsters and rewards stay when map and monsters do. Deleting removes all its files. Changes show in game after a
restart.

## 8. At start: fixes to quests of earlier versions

- **Old IDs.** Quests under the Hub IDs of tests up to 21 (10800 + slot, 11500 + slot - 200) or test 21's G Rank IDs
  (1190000 + slot - 200) move to their slot's event ID: the paths of their questData, questLink and texts, the ID in
  the questData and its text references, and the texts' internal names change; resources keep their names (a supply
  box can carry the old number, as the questLink says). The serial file moves too, so clears stay. When the new ID
  already exists, the old files are removed.
- **Rewards** (1.4). A quest whose reward gives one faint more than it has gets its reward rounded (section 6), in
  the archive and the loose questData. The serial stays.

The window lists what was moved or fixed.

## 9. DE monsters

A DE monster goes into the boss record under its own ID (for example 0x139 Stygian Zinogre). The game spawns it with
DE's files and code, which serve that ID in any quest; tests D and H in `History.md` 3 were the proof. Its spawn sets
come from DE's quests on that map (or those of the GU monster it stands in for); maps come from DE's quests whose map
is the real one. The window marks DE monsters and says the quest needs DE installed. Online, every player needs the
same DE release (`History.md` 8).

## 10. The window

Fields: the Balance switch; title, client, description; rank (1-7 stars, G1-G4, EX, Musou); objective (Hunt,
Capture, Hunt-A-Thon, Hunt all large monsters, Arena) and Surprise; the monsters, each with Hyper (where the game has
the monster Hyper), Always Enraged, its start area (on maps with more than one), and its stats (HP and attack rows
with the multipliers they mean, size, a Deviant's AI tier; a Hunt-A-Thon's restore and kills); in Hunt all, more
monsters and the spawn order; for an Arena quest, the five loadouts and the grades; map and start; small monsters on
or off; time, faints, two requirements; fee, reward, HR points (with the faint rounding shown); the quest whose
reward items to give. The notes under a monster say what an option means for it (Always Enraged online, Ahtal-Ka,
a DE monster, a size outside 50-200 %). The list on the left holds the quests of the folder by rank, Arena and
Hunt-A-Thon quests marked.

API (all under `/api/`, the token in the `X-Token` header or the `t` parameter): `init` (everything the page
needs), `events` (the stream that keeps the program alive), `auto` (balance for star, objective, monsters, faints),
`gear` (the loadout editor's tables), `quest?id=` (open), `rewards?em=` (reward quest choices), `save`, `delete`.

## 11. Building

In `maker/`: `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "-H windowsgui -s -w" -o "Custom Quest Maker.exe" .`
(Go 1.24.7; the module asks for 1.22 or later). No dependencies outside Go's standard library.

## 12. What 1.5 added

**Capture.** Quest type 2, objective 2 (capture 1 of the target), the objective line from the game's capture quests.
The supply box is a table of the quest's own, `quest\supp\supp_<ID>` in its archive: the chosen table with an EZ
Shock Trap, 3 Tranq Bombs and 4 Tranq S added to the box at the start, as the game's capture quests have them (when
the table is full, a capture quest's table of the rank). A monster the game never captures gets a warning.

**Hunt-A-Thon.** The game's format (407 Gendrome, 11349 Gravios, the Deviant VI quests): type 4, clear rule 2
(either objective), objective 1 deliver a Paw Pass Ticket, objective 2 hunt the target as many times as it can
appear (its restore, 1-99). The ticket comes in supply delivery 2 after the number of kills chosen; time running out
after that many kills clears the quest too. The texts are the game's Hunt-a-thon lines with the name and count
changed. One monster; no one-map monster, no Ahtal-Ka.

**Arena quests.** IDs 1020100-1020199 (`Plugin.md` 12). The quest data starts from the game's Arena quest nearest
in rank (20001-20011); rewards are chosen as for any quest, the monsters balanced as any (the game's own Arena rows
are far lower). Five loadouts are made from scratch in a gear editor that reads the game's gear tables
(`resident.arc` `table\...` and their English names): weapon and level, decorations, the bowgun's attachments or the
kinsect, style and Hunter Arts, five armor pieces and their levels, a talisman (its skills, points and slots checked
against the game's own talisman rules, so only one the game could give), 24 pouch slots and 8 ammo or coating slots,
with the grade times and points. Every value is checked against the game's tables; items the game can't put in an
Arena pouch are left out. They go to `q<ID>.ace` (`Quest_Files.md` 11).

**Surprise.** A second archive, `q<ID>.sur`, with the ? icon and an objective without the monster's name (the verb
alone: "Hunt", the German one with its full stop, the Chinese first two characters), and the hidden texts as loose
`..._hidden.gmd` files (`Plugin.md` 13). Ticking Surprise off removes them.

**Musou.** A tier above EX (code 117, saved as the game's EX star 116): every monster's HP and attack rows 140, the
top of `em_nando_tbl`, the rest EX's balance, and a gold crown size by default (`em_size_scale_data`'s quest maximum
x 100; 100 for monsters without crowns). The tier is kept in the quest's `.cqid` (`Quest_Files.md` 7).

**Sizes and numbers.** A size other than 100 % is that exact size (size table 0, as every game quest with another
size has); at 100 % the size is random, crowns included. Below 50 % or above 200 % the window warns. Every number past
its range takes the range's end (minutes 1-99, faints 1-255, rows 0-140, size 1-65535, restore 1-99...).

**Monster options** (`special.go`). Hyper, where the game has the monster Hyper (byte 3 of the boss record = 1),
and Always Enraged, for any monster, alone or together. Always Enraged is kept in questData `+0x45` (bit 2 k for
boss k; `Quest_Files.md` 3) and run by the plugin (`Plugin.md` 14); for Bloodbath Diablos byte 3 is also 6, the
game's own value for its last, all-red stage. Always Swimming (Plesioth) was tried in tests 11-15 and taken out; a
quest saved with it loses it when saved again.

**Start areas** (`areas.go`). Each monster has a "Start area" list on maps with more than one area: the areas where
the game's quests start some large monster on that map, by the game's area numbers, * for those where they start
this one. The usual area is shown selected and saved as 0, the usual spawn as before. Another area takes the
monster's own spawn there, else another monster's spawn point there; points another monster of the quest starts at
are left for last (most areas have one point: then they share it, as in many of the game's quests). A spawn file
with a start state other than 0 (33 of the game's, nearly all the second monster of a two-monster quest: probably
asleep) is written as the quest's own file with state 0 (`Quest_Files.md` 12). Reopening a quest reads the area back
from its spawn file.

**Ahtal-Ka** (`detables.go`). It needs Ahtal-Neset, boss 2 of both of the game's Ahtal-Ka quests: the maker adds it
(Ahtal-Ka's rows, size 100, size table 0, no options, Ahtal-Ka's start area) and leaves it out of the list when a
quest is opened. So a quest with Ahtal-Ka has at most 4 monsters of yours and one Ahtal-Ka. In a Hunt quest
Ahtal-Ka is the target. In Hunt all large monsters, Ahtal-Neset never falls, so the game's hunt-all objective never
ends and no spawn group comes after it (`Quest_Files.md` 3): Ahtal-Ka and Ahtal-Neset are the last group, of two
(only spawn orders whose last group is two are offered), and the quest gets a second objective, hunt Ahtal-Ka, with
clear rule 2: the quest ends when Ahtal-Ka falls, by then the last monster. Its board icon is the game's ? (42), as
the game's Ahtal-Ka quests have it.

**DE monsters.** Gogmazios is offered (no map of its own: any map, with the warning). Dalamadur, Shah Dalamadur and
Dah'ren Mohran were tried in test 5 and taken out again in test 8. GU's Lao-Shan Lung stays on the Fortress only.

## 13. What 1.6 added

- **Mod monsters** (`mods.go`): read from the other switched-on mods' quests; their rules are in `checkMod`.
- **Restore** (`restore.go`): writes back a quest's missing loose files from its archive.
- **HP** (`hpbase.go`): each monster's base HP from its `em<nnn>_<vv>.arc`, shown with the HP row's multiplier.
- **SP art** (`loadout.go`): the last 3 bytes of a `.ace` entry, one bit per loadout for each art place.
- **Supply box** (`supply.go`): an edited box goes into the quest's own `supp_<ID>` table; `q<ID>.supply` keeps your
  list and the table it was made from.
- **Subquests and deliveries** (`sub.go`): the choices, wording and reward tables are those of the game's quests.

## 14. What 1.7 added

- **Campaigns** (`campaign.go`, `campgen.go`, `campshare.go`). They are kept in the mod's `campaigns` folder, their
  quests under IDs of their own. The one being played is copied into `romfs` at the IDs kept for campaigns
  (`deploy.go`), with `loc/arc/quest/campaigns.txt` for the plugin: each entry is `ID@place`, place = rank x 20 + n.
  The IDs depend only on the places, so players with the same campaign have the same ones.
- **Random campaigns** draw each rank's monsters from a bag (each once before any comes again, unless repeats are
  allowed), by the mode, the options and the bans.
- **Rules** from play: Nakarkos from High Rank; Gogmazios' HP capped in Low and High Rank; no random size for
  one-size monsters; no random HP; Seltas with their Queen; separate start areas in Hunt All (`rules.go`,
  `seltas.go`, `rewards.go`).
- **Other systems.** `platform_windows.go`, `platform_darwin.go` and `platform_other.go` (Linux) open the window and
  show errors; `package.sh` cross-compiles each.

## 15. What 1.8 added

- **Restricted Mode** (`restricted.go`, `restrictedserver.go`): makes a character in a save slot from `restricted.bin`
  (a new character with the kit, without names or the game's own content) plus the event quests, item packs, gift
  Palicoes and default lines copied from a character already in the save. The game must be closed. What it changes is
  first copied to `custom-quest-backups` in the save folder, and the name goes in `restricted_characters.txt` for the
  plugin.
- **Campaign rewards** (`hyperloot.go`): no Hyper material or ticket before the star of the Hub's first Hyper quest
  that gives it; older campaigns are changed at start (`campaigns/before-hyper`).
- **Carve ranks** (`levels.go`): `questData` +0x2E to +0x30 are those of the quest's own rank; older quests are repaired
  at start (`campaigns/before-levels`).
- **No small monsters** in the arenas and F. Slayground (`nosmall.go`, `campaigns/before-small`).
- **Fees and money:** new quests cost nothing; a Hunt all pays one Hunt's reward x 1.5 to 3, a Hunt-A-Thon x 1.5.
- **Bans** of the random campaign are kept for next time.
- **Bodies that stay** (`mods.go`): Fatalis, Crimson Fatalis (the game's and 4U's) and White Fatalis, with the same
  limits as the mods' big monsters.
- **Frenzy** for Red Khezu and Purple Gypceros only with Definitive Edition 6.1 or newer, read from DE's `mod.json`.
