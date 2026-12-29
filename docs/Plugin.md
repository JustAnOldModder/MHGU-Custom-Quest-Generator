# The plugin (`plugins/cq.nro`, build 31)

A Forge plugin (Rust, `no_std`, 32-bit ARM). It has 27 hooks on the game's code and keeps no state in the save
except its own file. Source: `plugin/src/lib.rs`. Its log name is "Custom Quests"; it writes
"Custom Quest 1.5 (build 31): Custom Quest tabs in the Hub, Arena quests, Surprise quests, Always Enraged" when it
loads. Sections 12-14 tell what 1.5 added: Arena quests, Surprise quests and Always Enraged.

## 1. What it does

- Adds a "Custom Quest" tab after Event in the Hub's Low Rank, High Rank and G Rank tab rows, in the starter Hub and
  in the Hunters' Pub, when that rank has at least one custom quest.
- Puts every installed quest of ours on it, by the star in its questData: 1-3 Low Rank, 4-10 High Rank, 11 and up G
  Rank (G1-G4 are 11-14, the EX tier and the maker's Musou tier are 116). An Arena quest goes on its star's tab too.
- Lets those quests open, post and play as the game's own quests do.
- Keeps their clear check marks and NEW marks per hunter, in a file of its own.
- Hands their data to the game as event quests, so the game sends them to the other players online: only the host
  needs the mod.
- Gives the game the loadouts of our Arena quests and their grade at the end (section 12).
- Sends the other players the hidden version of a Surprise quest (section 13).
- Keeps an Always Enraged monster enraged (section 14).

## 2. The counter: ranks, tabs and boards

The quest counter shows a row of tabs per rank. The rank tab list builder (main `0x783b48`) writes the screen's
rank kind at screen `+0x59` (1 Hub Low Rank, 3 Hub High Rank, 4 G Rank), the number of entries at `+0x60` and the
entry codes from `+0x61` (8 at most). An entry code 0..13 is a star (its tab ID is code + 1); 0xe-0x10 are the other
tabs, from the rank's row of a table at main `0x162cdc5` (0x10 is Event, shown when there are event quests).

A tab's quests come from its board. The getter main `0x3bc96c(boards, tab)` returns a list of u32 quest IDs, the
count comes from main `0x3bc9f8(boards, tab)`. The board of a tab depends on a row of the table at main
`0x1753ff4`, chosen by the town: villages use row 0, where tabs 8-10 are the Village's 8-10 stars; the starter Hub
(town 0) and the Hunters' Pub (town 7) use rows without a board for tabs 8, 9 and 10. Those three tabs are ours:
code 7 / tab 8 for Low Rank, code 8 / tab 9 for High Rank, code 9 / tab 10 for G Rank.

The town is the byte at `[[main+0x1838bb4]] + 0x4c`. Every hook that changes the counter first checks it is 0 or 7
(`hub()`); the villages keep their own 8-10 star tabs.

## 3. The tab

| Hook | What it does |
|---|---|
| `rank_tabs` (`0x783b48`) | after the game's builder, in a Hub, appends code 7 / 8 / 9 for rank kind 1 / 3 / 4 when our board for it has quests. Writes the tab's badge byte (screen `+0x115c + n`: 2 when every quest on the board is cleared, as the game's post pass `0x783e4c` does), then sets the tab cursor (counter `+0x1370`) again for the new count with main `0x54edec`, because the builder set it for the old count, and puts it back on the selected tab |
| `tab_row` (`0x616574`) | the tab row draw takes the stars as one range, first..last. With our code at the end the game would draw stars up to 8, 9 or 10. The hook passes the real last star, then draws our button after the game's last tab the way the game draws the button of code 0xf (main `0x616a18`): frame 0x1635138[k], button 0x1635118[k], text "Custom Quest", animation 0xf4247 |
| `msg` (`0xb84114`) | the message getter: in a Hub, QuestCounter entries 33-35 ("8★", "9★", "10★") read "Custom Quest" |
| `list_header` (`0x616cb0`) | the quest list's header: in a Hub, headers 7-9 get the Event header's look (header 14) and the text "Custom Quest" |
| `qlist` / `qcount` (`0x3bc96c` / `0x3bc9f8`) | in a Hub, tabs 8-10 return our three boards (up to 255 quests each) and their counts |

## 4. Our quests in the game's quest list

The game knows a quest only if it is in its quest list (`quest_group`, parsed by main `0x39bb30`): entries of 12
bytes {vtable, u32 ID, u8 group, u8, u8 name colour row}. A quest's place in that list is the index of its bits in
the save's cleared and failed maps.

`qg_parse` lets the parser run (DE appends its own block inside it), then rebuilds the list with 800 more entries
(700 until 1.4) at 2048 + slot, made the parser's way (main `0x37a5ec` new[], `0x37a654` entry constructor,
`0x37a684` destructor, `0x37a628` delete[]). An installed quest gets its ID there, group 0, colour row 0 (Low / High
Rank) or 1 (G Rank; an Arena quest by the rank tier in its loose questData).
A slot with no quest gets a placeholder: ID 1111010, group 127. Fixed places mean a quest's place never moves
when other quests are added or removed. If the game's list already holds more than 2048 entries, nothing is added.

Then:

| Hook | Why |
|---|---|
| `load_filter` (`0x3b8090`) | the loader decides which quests' loose questData files to load from the star in the ID's digits (10S NN). Our IDs have no such star: ours always load |
| `board_build` (`0x3ba8fc`) | each pass of the board builder starts our three boards empty, as the game's boards are |
| `board_put` (`0x3bb318`) | the builder puts each loaded quest on the board of its star. Ours go on our boards instead, by the star the builder passes (questData `+0x12`): below 4 Low, below 11 High, else G |
| `quest_open` (`0x54af8c`) | "may this quest be shown and picked": for a quest that isn't an event quest the game asks its quest-open script, which knows no custom quest and says no. The tab then can't open (the counter needs one quest of the tab to pass). Ours: always yes |
| `quest_open_script` (`0x3b2174`) | the script's answer itself: the quest list builder (`0x54b994`) asks it directly and leaves out every quest it says no to. Ours: always yes |

## 5. Which quests are installed

At start the plugin looks for `romfs:/nativeNX/loc/arc/quest/q%07d.arc` for each of the 800 slot IDs (700 until
1.4; slots 700-799 are the Arena quests, 1020100-1020199) and reads `q%07d.cqid` next to it when there is one, and
`q%07d.sur` (a Surprise quest). It logs the number found and the first 60 IDs. A quest file added while the game runs
is seen at the next start.

Since build 20 only the event IDs are ours (`Numbers the mod uses` in `README.md`). Earlier builds also took the old
Hub IDs 10800-10999 and 11500-11999; the maker moves quests with those IDs to the new ones.

## 6. Clears and NEW marks

The game keeps them as bit maps over quest list places: the cleared map at save `+0x42c` (0x100 bytes: 2048 places)
and the seen map (the NEW mark) at `+0x52c`, read and written by main `0x523da4` / `0x523f30` (cleared) and
`0x523d00` / `0x523e44` (seen). Our places, 2048 and up, lie past both maps, so the game's functions would read and
write the wrong bits. The four hooks keep them for our IDs instead, in `savedata:/custom_quest_flags.bin`
(format: `Quest_Files.md` 8).

- One record per hunter, keyed by the hunter's name: the guild card at `[[main+0x1838dac]] + 0x3834c`, name at
  card `+0x20`, UTF-16, at most 15 characters. Other places tried first (the user data, an ASCII name) hold no name
  (`History.md` 1).
- The file is read at the first check of a flag, written after every change, through the game's own nn::fs
  functions (their GOT entries: CreateFile `0x183827c`, OpenFile `0x1838280`, SetFileSize `0x1838284`, WriteFile
  `0x1838260`, FlushFile `0x1838264`, CloseFile `0x1838268`, CommitSaveData `0x1838580`).
- Serials: each slot's flags belong to the quest with the serial kept for it in the file. When an installed quest's
  serial (its `.cqid`) differs, it is another quest: its cleared and NEW bits are removed for every hunter and the
  new serial is kept. The maker gives a quest a new serial each time it is saved, so a new or edited quest starts
  uncleared and NEW.
- A record of builds 7-14 (keyed by bytes `48 af 96 01`, a vtable address those builds took for a key) goes to the
  first hunter seen without a record.

## 7. Why these quest IDs

The game treats a quest ID by its digits:

| Digit | Main | Meaning |
|---|---|---|
| millions (`(id / 1000000) % 10`) = 1 | `0x3b9870` | an event quest: the game loads it from an image and sends that image to the other players online |
| hundred-thousands = 1 | `0x3b5ac0` | a Prowler quest (the game's 111xxxx are Prowler event quests) |
| ten-thousands | `0x3bce2c`, `0x3b5af0`, `0x3b5b28`, `0x3b5bb4` | the kind of event: 1 Hub events, 2 challenge quests, 3 (not identified), 4 Special Permits. The game's event quests have 1 or 2 |
| `(id / 100) % 100` | `0x38e84c`, `0x616ed8` | which guild card counter a clear of an event quest adds to (0, 1 and 10 each pick one, other values none); 2 gives the quest another icon in the event list |

So ours are hunter event quests, `10D 0 0|1 NN` with D 6-9: 1090000 + slot for Low and High Rank, and for G Rank
(g = slot - 200) 1080000 - (g / 200) x 10000 + g % 200, which gives 1080000-1080199, 1070000-1070199 and
1060000-1060099. MHGURecomp's HP setting treats a quest as a Village one when `(id % 1000000) / 10000` is 0 or 10,
so ours count as Hub quests there.

Up to test 21 our quests had Hub IDs (10800 + slot, 11500 + slot - 200). Hub quests aren't shared online, so a friend
without the mod couldn't play them. Test 21's G Rank event IDs (1190000 + slot - 200) were Prowler quests by their
hundred-thousands digit (`History.md` 6, 7).

## 8. Online

When a player picks an event quest at the counter (main `0x784e94` -> `0x3ba078`), the game asks main
`0x3aae8(store, id)` for the quest's image and copies it into a buffer at `[main+0x1839468]` (0x1C00 bytes), with a
picture buffer of 0x800 bytes at `[main+0x183946c]`. It builds the quest's archive from that buffer (main `0x3ae90`,
under `nativeNX\arc\fixed\`). Online it sends the buffer to everyone (main `0x3be7e4` -> `0x21fa6c`,
`nFestaNetwork::netDLCQuestImage`, 0x1C08 bytes). The other players keep it per player slot (main `0x22490c` ->
`0x3ca94`, at store `+0x1f44 + slot x 0x1c00`) and build the quest from it when they join and depart. In the test
logs a joining friend sent the image back once.

`event_image` (`0x3aae8`) answers for our installed quests: it reads the quest's archive from the romfs, packs it
(the archive's table, then each compressed entry right after it, offsets fixed: an archive on disk starts its data at
0x8000), and writes {u32 ID, u32 size, the packed archive} into the buffer, zeroing the picture buffer (an Arena
quest's loadouts go there: section 12). When the
image would pass 0x1C00 bytes it logs a warning and lets the game's own function answer, which has nothing for our
IDs (the maker warns about this when saving, `Maker.md` 6). A packed quest is usually 3-5 KB.

So a friend without the mod plays our quest from the host's image. Monsters, maps and resources still have to exist
on the friend's machine: a quest with a DE monster needs DE there, the same release as the host's (`History.md` 8).

In 1.4 `image_send` (`0x21fa6c`), `image_received` (`0x3ca94`) and `online_quest` (`0x3be7e4`) only logged; since
1.5 they also handle Surprise quests (section 13).

## 9. Every hook

| Main | Game function | Hook | For our quests |
|---|---|---|---|
| `0x39bb30` | quest list parser | `qg_parse` | 800 entries at 2048 + slot (section 4) |
| `0x3b8090` | quest loader filter (?, id, mode) | `load_filter` | always load |
| `0x3ba8fc` | board builder pass (boards) | `board_build` | our boards start empty |
| `0x3bb318` | put a quest on its board (boards, id, star, record) | `board_put` | on our board for its star |
| `0x3bc96c` | a tab's quest list (boards, tab) | `qlist` | tabs 8-10 in a Hub: our boards |
| `0x3bc9f8` | a tab's quest count (boards, tab) | `qcount` | tabs 8-10 in a Hub: our counts |
| `0x783b48` | rank tab list builder (counter, screen, flag) | `rank_tabs` | append our tab, badge, cursor |
| `0x616574` | tab row draw (gui, selected, flag, first, last + 1, badges, has Event) | `tab_row` | real star range, then our button |
| `0x616cb0` | quest list header (gui, ?, header, ...) | `list_header` | Event look, "Custom Quest" |
| `0xb84114` | message getter (gmd, index) | `msg` | QuestCounter 33-35 in a Hub: "Custom Quest" |
| `0x54af8c` | quest may be shown / picked (id, tab, screen) | `quest_open` | yes |
| `0x3b2174` | quest-open script's answer (mgr, id) | `quest_open_script` | yes |
| `0x523da4` | cleared? (map, id) | `cleared_get` | from the flags file |
| `0x523d00` | seen? (map, id) | `seen_get` | from the flags file |
| `0x523f30` | set cleared (map, id, v) | `cleared_set` | into the flags file |
| `0x523e44` | set seen (map, id, v) | `seen_set` | into the flags file |
| `0x3aae8` | an event quest's image (store, id) | `event_image` | the packed archive |
| `0x21fa6c` | send an image (net, image, to) | `image_send` | a Surprise quest: its hidden image |
| `0x3ca94` | keep a received image (store, image, from) | `image_received` | a Surprise quest that comes back hidden: the real one kept |
| `0x3be7e4` | online quest start (sQuest, info, ...) | `online_quest` | a Surprise quest: the ? icons and hidden texts in its data message |
| `0x3cf1c` | compare two quests' data (a, x, y) | `quest_data_same` | a Surprise quest: the icons don't count |
| `0x3cb0c` | build a member's quest from its image and check it (store, k) | `image_check` | log |
| `0x3a998` | an Arena quest's loadouts (store, out, id) | `ace_lookup` | from `q<ID>.ace` |
| `0x3b123c` | the Arena result at the quest's end (mgr) | `arena_result` | time, grade, points |
| `0x6fb14` | a monster's spawn copy (this, em, ?, spawn record, ...) | `spawn_copy` | the game's own byte 3 for a test 11-13 code |
| `0xc9818` | a monster's rage countdown, every frame (this) | `rage_tick` | Always Enraged |
| `0xbcfc0` | a monster's tired gauge gain (this, amount) | `tired_gain` | none for Always Enraged |

Main functions the plugin calls: `0x54edec` (tab cursor init), `0x56e528` / `0x56e530` / `0x56e538` / `0x56ea08`
(GUI: visible, property, animation, text), `0x523da4` (cleared, for the badge), the four quest list functions above,
`0x8385e8` / `0x8260d4` / `0x346544` / `0x826130` / `0x838634` (a memory stream and the game's reader of an Arena
loadout entry), the resource manager's load (`[main+0x2126a64]`, vtable `+0x30`: the hidden texts), `0xbce6c` (a
monster's rage state), and the game's nn::fs through its GOT.

## 10. Log lines

All under `[forge] [INFO]` in MHGURecomp's `log.txt`. The quest list, loader, board and "tab added" lines share one
budget of 200 lines per session; the others are written every time:

| Line | Meaning |
|---|---|
| `custom quests installed: N: ...` | the quests found at start |
| `quest list: N entries, ours at 2048..2847` | the list was extended |
| `loader: quest NNNNNNN loaded (mode M)` | the loader filter let one of ours through |
| `quest NNNNNNN (star S) on the custom board B` | a quest put on board 0 (Low), 1 (High) or 2 (G) |
| `board pass: ours low L high H G G` | counts after a board pass |
| `rank kind K: Custom Quest tab added (entry N)` | the tab was added to a row |
| `tab row: kind K stars A..B (game said C), Custom Quest button N (selected S)` | the tab row was drawn |
| `flags file read: N hunter(s)` / `flags: hunter 'NAME' (record found / new record)` | clears loaded |
| `quest NNNNNNN: cleared true` / `seen true` | a flag changed |
| `quest NNNNNNN: a new quest (serial ..., flags kept for ...): its clear and NEW flags start over` | a serial changed |
| `quest NNNNNNN: image ready (N bytes of 7168)` | the quest's image was built |
| `online: quest image sent: quest NNNNNNN (N bytes) to 0x80` | sent to everyone (0x80) |
| `online: quest image received from player P: quest NNNNNNN (N bytes)` | another player's image |
| `surprise quests (hidden online): ...` | the Surprise quests found at start |
| `online: surprise quest NNNNNNN: the others get its hidden version (N bytes)` | the hidden image went out |
| `online: surprise quest NNNNNNN: its quest data went out with the ? icon (...) and N hidden texts` | the data message was hidden |
| `online: surprise quest NNNNNNN came back hidden from player P: the real one kept` | section 13 |
| `online: the image of player P (quest NNNNNNN) matches the quest's data` | a member's quest was built and checked |
| `Arena quest NNNNNNN: loadouts read (N bytes, from quest S)` / `loadouts given to the game` | section 12 |
| `Arena quest NNNNNNN: loadouts ready to share (N bytes)` | its loadouts went beside its image |
| `Arena quest NNNNNNN: cleared in F frames (R a second), grade G of 0..2 (times ...), P points` | the grade |
| `quest NNNNNNN: monster K (0x...) has Always Enraged (option field ..., byte 3 ...)` | once per quest |
| `monster 0x... (em 0x...) Always Enraged: its record's byte 3 ..., stage S, rage R, this game runs it: true` | once per monster |
| `monster 0x... (Always Enraged): enraged, HP H/M` | it was enraged by the plugin |
| `Bloodbath Diablos 0x...: put in its last stage (all red, rage locked)` | section 14 |

## 11. Building

The target has NEON off (`-neon` in `armv7a-none-eabi.json`): MHGURecomp runs plugin code in its own interpreter,
which lacks some NEON instructions, and one 1.8 test build crashed on one.

In `plugin/`: `RUSTC_BOOTSTRAP=1 cargo forge build --release`. The project is set up as Forge plugins are:
target `armv7a-none-eabi.json`, the linker script `link/switch32.ld` (set by `build.rs`), `build-std` for `core` and
`alloc`.
The output `custom_quests.nro` is renamed `cq.nro` in the release.

## 12. Arena quests (1.5)

An ID whose ten-thousands digit is 2 is a challenge (Arena) quest to the game (main `0x3b5af0`): the hunters pick one
of 5 fixed loadouts at the counter and get a grade at the end. Ours are 1020100-1020199, `10 2 01 NN`: a hunter
event quest as the others, `(id / 100) % 100` = 1 as for 10901NN. The game's own challenge quests are
1020001-1020030.

**The loadouts.** At the counter the game builds each loadout with main `0x3c1568`. For an event ID it looks in the
quests received from other players (`0x3c07a4`), else in the event store: main `0x3a998(store, out, id)` finds the
quest's entry among 45 slots of 0x800 bytes at store `+0xfb0`, {u32 ID, u32 size, the quest's `cAcPlayerEquip` as
`ac_pl_equip` holds it}, and reads it with `0x346544`. `ace_lookup` answers for ours from `q<ID>.ace`
(`Quest_Files.md` 11), parsed the game's way (a memory stream `0x8385e8`, a reader `0x8260d4`, the entry's reader
`0x346544`), and caches it (the counter asks once per loadout). `event_image` also fills the 0x800-byte copy beside
the quest's image (`[main+0x183946c]`) with it, so the other players get the loadouts with the quest.

**The grade.** At the quest's end (`0x6a1320`, before the rewards) main `0x3b123c(mgr)` takes the clear time
(minutes x frame rate x 60 - the frames left), the grade from the grade times the loadout entry gave at departure
(sQuest `+0xd3c..0xd44`, x 60: 0 best, 3 none) and its points (`+0xd48..`), and keeps the best times in the save. It
does all of it only for the 60 quests of its own Arena list (`0x166ad0` -> 0xff for any other ID): ours got no grade
(`History.md` 11). `arena_result` runs the original, then for a cleared Arena quest of ours (mgr `+0x50` == 4,
`+0xba` bit 2) writes the time, grade and points (mgr `+0x1748`, `+0x1742`, `+0x1744`), which the rewards (`0x38236c`)
and the result screen read. No best times are kept for ours.

**Clears.** The flags file keeps the Arena slots after build 20's part (`Quest_Files.md` 8), so build 20 still reads
the file.

## 13. Surprise quests (1.5)

`q<ID>.sur` is the quest's archive as the other hunters get it online: its questData's icons are the game's question
mark (42, as the game's Fatalis and Alatreon quests have it), its objective has no monster name. The maker also
writes the hidden texts as loose files, `<lang>/quest/questData/questData_<ID>_<lang>_hidden.gmd`.

Online the host's game sends a quest in two parts at its start (main `0x3be7e4`): its image (`0x21fa6c`: the
archive, whose resources the others build the quest from) and a message (`0x1e2308`, 0x2808 bytes: the questData
first, the link's resources, the Arena loadout, and the quest's 7 texts, which `0x37a384` takes from the cQuestData's
GMD pointers at `+0xec..0x104`). The others make their copy of the quest's data from the message (`0x3c3800` ->
`0x3c3990`, into sQuest's `mpQuestDataDL[k]` at `+0xd7e4 + 4 k`, k the sender's member index), and their quest list
reads its icons (cQuestData `+0xe0..0xe4`) and texts from it.

| Hook | For a Surprise quest of ours |
|---|---|
| `image_send` | the image sent is the hidden one |
| `online_quest` | while `0x3be7e4` writes the message, the cQuestData has the ? icons and the hidden texts (loaded once through sResource `[main+0x2126a64]`, vtable `+0x30`, as rGUIMessage), then its own again |
| `image_received` | an image of ours that comes back hidden (the host's own broadcast, a joiner's copy) is not kept: the real one stays, which the host's departure builds its quest from |
| `quest_data_same` | the host's departure ends with `0x3cb0c(store, k)`, which builds the quest from the member's image and compares it with the quest's data field by field (`0x3cf1c`, icons included): the icons of a Surprise quest don't count there, or the hidden and real data differ and the game says "Quest initiation failed" (`History.md` 11) |
| `image_check` | logs `0x3cb0c`'s result for our IDs (failures always, a success once) |

The host's own hub board shows the posted quest as the others see it.

## 14. Always Enraged (1.5)

The maker keeps the option in a field none of the game's quests use (`Quest_Files.md` 3: questData `+0x45`, bit
2 k for boss k), which the game sends to the other players with the quest's data. The plugin reads it in the
running quest's data (`[main+0x188ad90]` the quest object, `+0xa4` its cQuestData, `+0xe0` its ID), for our IDs
only, and finds a monster's boss record by its ID (`this + 0xb5f0`).

- `rage_tick` (`0xc9818`, every frame of every monster, from the update `0xadb3c` via `0xc8ddc`): on the machine
  that runs the monster (`this + 0x7420`), a calm monster in combat (record `+0x2c0` != 0) is enraged with
  `0xbce6c(this, 1)`, the rage state setter without the roar, as the game's own classes use it, and an enraged one
  never has less than 600 frames of rage left (record `+0x514`, state `+0x518`).
- `tired_gain` (`0xbcfc0`): the tired gauge's gain does nothing for it, so the rage never turns into tiredness.
- Bloodbath Diablos (0x407): the game puts it in its last stage when byte 3 of its boss record is 6 (`0xd34dcc`,
  thresholds `0xd3522c`): stage 4 (record `+0x1bb`), its stage parameters at `[this+0xcac0]` `+0x6c` 101 and
  `+0x6d` 100 (never leaves it), `+0x6e..0x70` 1 (the stages reached and the last roar done: the all-red look),
  record `+0x1a8` bit 0x80000; its stage update `0xd35b78` then locks its rage. The maker writes 6 there; the plugin
  does the same writes itself if the game didn't.
- `spawn_copy` (`0x6fb14`) gives the game its own byte 3 for the codes maker tests 11-13 wrote there.

Since only the machine that runs a monster changes its rage, online the option holds for everyone only when every
player has the plugin.

## 15. Campaigns (1.7)

`campaign.rs` draws the Hub counter's **Campaign** entry and its ranks on the counter's own rank screen (eight rows,
scrolling when more ranks are open), and lists a rank's quests in the game's quest list. A rank opens once the ranks
before it are passed; its Urgent Quest once its Key Quests are cleared.

`cquest.rs` loads a campaign quest only when the game asks for it, and keeps clear and NEW flags per hunter and per
campaign (number 0-9 and place) in `campaign_flags.bin`, apart from the custom quests'. It reads the maker's
`loc/arc/quest/campaigns.txt` (`ID@place` entries), and still reads earlier test versions' own campaign IDs.

A Surprise campaign's quest shows from its `q%07d.secret` files until the hunter has played it.

## 16. Restricted Mode, the item shop and the unlocks (1.8)

`restricted.rs` reads the names the maker lists in `nativeNX/restricted_characters.txt`. For those characters no quest
of the game's answers as open, the counters get empty quest lists (event quests are never asked for), there is no
Event or Custom Quest tab, and a monster below the game's rank for it gives First-aid Med+ carves (`carve_load`,
`0x39ad9c`) and no break or capture rewards (`break_rewards`, `0x3a3874`).

`extras/` holds the rest, which began as three separate test mods. A character gets the shop or the unlocks either by
being restricted or by being named in the mod's `free_shop_character.txt` or `unlock_character.txt`.

| Main | Hook | What |
|---|---|---|
| `0x72e294`, `0x72ef60`, `0x72f67c`, `0x72fa18`, `0x72fb04`, `0x72f888` | `shop.rs` | the item shop with Basic, LR, HR and GR tabs (L and R), at twice the selling value |
| `0x5247c8` | `shop_new` | NEW on what was unlocked, until the cursor has been over it (`shop_new.bin`) |
| `0x3e77b0` | `character_load` | what was unlocked counts as had once, so the Smithy lists what it makes |
| `0x3a75c8` | `kill_tally` | the monsters slain or captured: Definitive Edition and mhgu-sdk patch the same instruction, so they are noted here |
| `0x3c6180` | `quest_end` | a cleared quest unlocks (`shop_unlocks.bin`); a failed or abandoned one doesn't |
| `0x524040` ... `0x1a68b4` | `arts.rs` | every Hunter Art and canteen dish, only while those menus and picks run, so the save gets no unlock |

## 17. Recent and Favorite quests (1.8)

The Favorites & Recents mod only lets a quest be picked, and only shows its name, when the quest is on one of the
game's quest tabs. `recents.rs` moves the game's quest lists, right after each board pass, to a bigger block from the
game's own allocator, with one more list (18) holding our quests, shown on tab 0 in the Hubs, which no screen asks for.
No game code is patched: without Definitive Edition, MHGURecomp ignores a code patch in that pass.
