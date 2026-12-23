# Custom Quest Maker (version 1.4)

A Go program (`maker/`, about 3400 lines and a 570-line page). It reads the game's and DE's quests, offers
what they hold (monsters, maps, stats, rewards), and writes quests for the Custom Quest tab into its own mod folder.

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
- From `resident.arc`: `em_nando_tbl`, the stat rows (8 floats each; the first is the HP multiplier).

Tables taken from the game's code (`tables.go`): monster ID -> registry index (main `0x1597ea4`), registry index ->
icon (`0x162e7f8`), map -> name entry (`0x1634f74`). From DE's `allocations.toml` (`detables.go`): DE's quests that
run on a map other than their stage number says (its stage aliases), and the DE monsters left out.

## 4. What it offers

- Monsters: every large monster of the game's quests with a registry entry and a name, and every DE monster that is
  the target of a DE quest. Left out: DE's Gogmazios, Dalamadur and Shah Dalamadur with their tails, Dah'ren
  Mohran, Rusted Kushala Daora (they need DE's own maps or quests) and Delex (a small monster). 124 monsters with DE.
- Maps: for each monster, the maps where the game's or DE's quests have it (DE's stage-alias quests don't count).
  "Show every map" lists all 31 maps, with a warning that the monster may not work on a map it never appears on.
  Oroshi Kirin and White Monoblos have no map of their own outside DE's Everwood, so they always get the warning.
- Ranks: Low Rank 1-3 stars, High Rank 4-7, G Rank G1-G4 (stars 11-14) and EX (star 116, the Special Permits' EX
  level). Edited quests keep another Special Permit level they already have (the old Deviant quests).
- Objectives: Hunt (one target, up to 4 other monsters) and Hunt all large monsters (2-5 monsters).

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

## 6. Building a quest

**ID.** A new quest takes the first free slot of its rank range: Low / High Rank slots 0-199, G Rank 200-699. Its ID
is the slot's event ID (`Plugin.md` 7). An edited quest keeps its ID unless it moves between Low / High and G Rank.
A slot counts as taken when one of our quests uses it or its archive exists.

**The base.** An edited quest starts from its own questData, so everything the maker doesn't manage stays. A new
quest starts from a game quest of the same kind: a Hub quest (board 10) with flags 0x300 or 0x308 and no arena gear,
of the same target, rank and nearest star first. Its small-monster conditions, appear conditions, intruders and
extra reward settings are cleared, its flags set to 0x300 (not urgent, not a key quest), and the usual supply
deliveries set.

**Fields written** (`Quest_Files.md` 3 has the full layout): ID, quest type, board 10, star, rank tier, map, start
(camp or random), time, faints, no arena gear, requirements, objective, fee, reward, Wycademy points, HR points,
the 5 boss records, small monsters' rows, spawn order, icons, the 7 text references.

**Objective and quest type.** Hunt writes objective 1 (hunt 1 of the target). The quest type, which the game shows
on the board, is Slay (1) when the game's own quests only ever slay that monster (it can't be captured: Kirin,
Kushala Daora, Teostra, Chameleos, the Fatalis family, Lao-Shan Lung, Ahtal-Ka, Nakarkos and others), else Hunt (0).
Hunt all large monsters writes type 5, objective 3. The game plays Hunt and Slay the same way (`History.md` 9).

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
Hunt all quest, the target alone otherwise.

**Spawn order** (Hunt all, questData `+0xb2`). The game's table at main `0x162a680` gives group sizes per type:
0 = 1,1,1,1,1; 1 = 1,1,1,2; 2 = 1,1,2,1; 3 = 1,2,1,1; 4 = 1,2,2; 5 = 2,1,1,1; 6 = 2,1,2; 7 = 2,2,1. A group comes in
when no monster of the last one is left (main `0x3a08e8`). Type 8 keeps two on the map: the next comes in when one
falls. The window offers the orders that fit the number of monsters, in words ("One at a time", "Two at a time",
"In groups of 2, then 1").

**Resources** (named by the questLink, copied into the archive):

| Slot | What the maker picks |
|---|---|
| Boss spawn sets (5) | the edited quest's own when the map and monster are the same, else the set the game's quests (DE's, for a DE monster) use most for that monster on that map, else for the GU monster a DE monster stands in for, else any of the map's (noted). A set isn't used twice in one quest when another exists |
| Small monsters (3) | the list the game's quests use most on that map at that rank (any rank if none); or none |
| Rewards (5) | those of a quest with the same target at the rank: the Hub's and the nearest star first, then Special Permits, villages and DE. You can name the quest. The second slot takes the second monster's in a Hunt all quest |
| Supplies | that quest's, unless it is of another rank: then the base quest's |
| questPlus | the map's most common |

**Text.** Seven GMD files, one per language: title, client and description as typed (in every language; unchanged
text of an edited quest keeps its translations), and the game's own lines for the other monsters, objective,
failure and subquest. The objective line comes from a game quest with the same objective and target ("Slay a
Kushala Daora"), else another monster's with the name changed, never from a quest that also clears on a repel
("...or repel it"). A description line over 40 characters is broken at spaces into lines of 36 at most; the window
counts lines (the game shows 7) and warns about titles over 30 characters and clients over 26.

**Files.** The archive `loc\arc\quest\q<ID>.arc`, the loose copies DE also writes (`loc\quest\questData`,
`loc\quest\questLink`, 7 GMDs), and the serial file `q<ID>.cqid` with a new random serial on every save
(`Plugin.md` 6). When the packed archive is too big to share online the maker says how many bytes over it is.

## 7. Editing and deleting

Opening a quest fills the window from its files; "Balance" is off for it. Saving rewrites all its files with a new
serial, so it shows uncleared and NEW in game. Spawn sets, small monsters and rewards stay when map and monsters do.
Deleting removes all its files. Changes show in game after a restart.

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

Fields: title, client, description; rank and star; objective; monsters with their stats (HP, attack and other rows
with the multipliers they mean, size and size table, stamina table, difficulty, restore, Hyper where the game has the
monster Hyper); map and start; small monsters on or off; time, faints, two requirements; fee, reward, HR points
(with the faint rounding shown); the quest whose reward items to give; small monsters' rows. The list on the left
holds the quests of the folder by rank.

API (all under `/api/`, the token in the `X-Token` header or the `t` parameter): `init` (everything the page
needs), `events` (the stream that keeps the program alive), `auto` (balance for star, objective, monsters, faints),
`quest?id=` (open), `rewards?em=` (reward quest choices), `save`, `delete`.

## 11. Building

In `maker/`: `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "-H windowsgui -s -w" -o "Custom Quest Maker.exe" .`
(Go 1.24.7; the module asks for 1.22 or later). No dependencies outside Go's standard library.
