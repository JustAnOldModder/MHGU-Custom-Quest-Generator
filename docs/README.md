# Custom Quest: documentation

Custom Quest is a mod for Monster Hunter Generations Ultimate on MHGURecomp. It adds a "Custom Quest" tab to the
Hub's quest counter (Low Rank, High Rank and G Rank, in the starter Hub and in the Hunters' Pub) and comes with
Custom Quest Maker, a desktop program that makes the quests for that tab.

These files say how the mod works, which problems came up while it was made, how each was fixed, and what the
final files are. The builds were tested in game by the author, JustAnOldHunter, with a friend for the online tests (the Linux and
macOS makers not yet). All work was done in December 2026: 1.4 on the 23rd, 1.5 on the 24th, 1.6 on the
26th, 1.7 from the 26th to the 28th, 1.8 on the 28th and 29th.

## The setup

| Part | Version |
|---|---|
| Game | Monster Hunter Generations Ultimate 1.4.0 |
| Runner | MHGURecomp 0.23.5 (Windows), with Forge 2.0.0 |
| Tested with | MHGU Definitive Edition 6.0 and 6.1, 0-mhgu-sdk v8, and the rest of the author's mods (30 in the last test) |
| Online tests | two players on MHGURecomp's hub server: a friend with no mods, then the same friend with DE |

Addresses: "main `0x...`" is an offset from the start of the game's code (main sits at `0x00200000` in
MHGURecomp's logs). The plugin's hooks are given as these offsets.

## The release files: Custom Quest 1.8

GitHub builds them when the version lands on `main` (`.github/workflows/build.yml`), with their checksums in
`MD5SUMS.txt`, into a draft release: `Custom_Quest_1.8.zip` (Windows), `_Linux.zip`, `_Linux_ARM64.zip` and `_macOS.zip`. Only the maker
differs between them; `cq.nro` (plugin build 61) is the same.

## The files of Custom Quest 1.6

| File | MD5 |
|---|---|
| `Custom_Quest_1.6.zip` | `c927821b6f7bb2c44984d1471675d65b` |
| `Custom Quest/romfs/nativeNX/plugins/cq.nro` (plugin build 32) | `84446be17b9923ae371797d0e5b6be2f` |
| `Custom Quest/Custom Quest Maker.exe` | `e0aaae13aaa146aa01753494c2473b1e` |

## The files of Custom Quest 1.5

| File | MD5 | What |
|---|---|---|
| `Custom_Quest_1.5.zip` | `e80146aa583312ea10bfccf9a9f1c2bb` | the release, as published |
| `Custom Quest/romfs/nativeNX/plugins/cq.nro` | `0b25e25ebd5d2dd2d74e7251797d22f6` | the plugin, build 31 |
| `Custom Quest/Custom Quest Maker.exe` | `f27dc7198a5cfb6d1ee0ed99d3a62610` | the maker, version 1.5 |
| `Custom Quest/README.txt` | `63d19df5831272d1fc93e0b6d5cc462c` | install and use |
| `Custom Quest/LICENSE.txt` | `2aa98ceea44a9b9d843f080794dd259c` | the MIT license |
| `Custom Quest/THIRD_PARTY_NOTICES.txt` | `3d175def9ac61ef69ea0a4f1187bcbc7` | the licenses of the code from other projects in the two programs |

The release holds no quests, so that copying it over 1.4 keeps everyone's own (the author's request). The 18 EX
hunts that came with 1.4 are in `mod/romfs` (`Quest_Files.md` 9); `package.sh --with-quests` puts them in.

The plugin is build 30 (test 16's) with its version line changed ("1.5" for "1.5 test"); the maker is test 16 with
"Usual" taken out of the start area list (the usual area is shown selected instead) and its version set to 1.5. The
last builds tested in game were plugin build 29 and maker test 15; test 16's changes (Ahtal-Ka in Hunt all large
monsters, Always Swimming taken out) were released without an in-game test, at the author's word. Both programs
were built from this repository's source (`package.sh`): the same plugin and maker, byte for byte.

Install: put the `Custom Quest` folder in `MHGURecomp\mods\`. Nothing else is needed: the plugin loads from the
mod's romfs, and the quests are files next to it.

### Custom Quest 1.4

| File | MD5 | What |
|---|---|---|
| `Custom_Quest_1.4.zip` | `9bafc9a2a04aa1c27344f284a2ffdef7` | the release, as published |
| `Custom Quest/romfs/nativeNX/plugins/cq.nro` | `37ee73357b5e0df0890bc864e40cb12e` | the plugin, build 20 |
| `Custom Quest/Custom Quest Maker.exe` | `f92e5ceaa1c802125246bb70a5e5740f` | the maker, version 1.4 |
| `Custom Quest/romfs/nativeNX/...` (180 files) | `Quest_Files.md` 9 | 18 EX hunts, one per Deviant |

## The documents

| File | What |
|---|---|
| `Plugin.md` | the plugin: the tab, the quest list, clears and NEW marks, online play, Arena and Surprise quests, Always Enraged, every hook |
| `Maker.md` | Custom Quest Maker: where it finds things, how it balances, how it builds a quest, its start-up fixes, the 1.5 additions |
| `Quest_Files.md` | the files of a quest: archive, questData fields, questLink, spawn files, texts, serial, Arena loadouts, the Surprise copy, the flags file, the online image |
| `History.md` | every test build, what was found, why, and how it was fixed |

## Every problem, and where it was fixed

| Problem | Fixed in |
|---|---|
| Our quests never loaded: the game's loader reads a quest's star from its ID's digits | build 2, `History.md` 1 |
| A star code for our tab made the tab row draw extra stars, then crash | build 3, `History.md` 1 |
| The tab cursor skipped our tab | build 4, `History.md` 1 |
| Our tab would not open, then opened empty: the game's quest-open script knows no custom quest | builds 5 and 6, `History.md` 1 |
| No clear check mark, NEW never went away: our list places lie past the game's flag maps | build 7, `History.md` 1 |
| Our tab also replaced the Village's 8-10 star tabs | build 10, `History.md` 1 |
| Clears shared by every hunter on the save | builds 12 to 15, `History.md` 1 |
| Some Deviant EX quests had 50 minutes, not 10 | test 17, `History.md` 2 |
| The third monster of a 3-monster quest came only after the other two fell | test 19 (clearer choices), `History.md` 3 |
| A new quest at a deleted quest's ID started cleared; edited quests kept their check mark | tests 20 and 21, `History.md` 5 |
| Friends could not play our quests online without the mod | test 21, `History.md` 6 |
| A G Rank quest shared online was a Prowler-only quest | test 22, `History.md` 7 |
| A friend saw no monster and a Rathian icon in a DE quest | not the mod: his game ran without DE, `History.md` 8 |
| No multiplayer HP bonus in a friend's hub | not the mod: MHGURecomp uses the hub host's setting, `History.md` 9 |
| Hunt and Slay quests played the same | maker 1.4, `History.md` 9 |
| A quest with 9 faints gave 10 | maker 1.4, `History.md` 9 |
| Arena quests: no grade at the end | plugin build 22, `History.md` 11 |
| Arena quests: the monsters too weak (the game's Arena rows) | maker 1.5 test 3, `History.md` 11 |
| A Surprise quest failed to start online ("Quest initiation failed") | plugin build 24, `History.md` 11 |
| A Surprise quest showed the monster's name to the others | plugin build 25, maker test 10, `History.md` 11 |
| Always Enraged did nothing on Bloodbath Diablos and Soulseer Mizutsune | plugin build 28, `History.md` 11 |
| Hyper could not go with Always Enraged | plugin build 29, maker test 14, `History.md` 11 |
| Ahtal-Ka did not work, on its own map either | maker test 13 (Ahtal-Neset added), `History.md` 11 |
| A Hunt all quest with Ahtal-Ka could never end | maker test 16, `History.md` 11 |

## Numbers the mod uses

| What | Values |
|---|---|
| Quest IDs, Low and High Rank | 1090000-1090059 your own (slots 0-59), 1090060-1090199 the campaign's |
| Quest IDs, G Rank | 1080000-1080199, 1070000-1070199 your own (slots 200-599), 1060000-1060099 the campaign's |
| Quest IDs, Arena (any rank) | 1020100-1020149 your own (slots 700-749), 1020150-1020199 the campaign's |
| The EX hunts of 1.4 | 1080000-1080017 |
| Old IDs (moved to the new ones by the maker) | 10800-10999, 11500-11999 (Hub IDs, up to test 21), 1190000-1190499 (test 21) |
| Quest list places | 2048 + slot (2048-2847) |
| Counter tabs | the Hub's 8, 9 and 10 (star codes 7, 8, 9), which have no board in either Hub |
| Save files | `custom_quest_flags.bin` (custom quests), `campaign_flags.bin` (campaigns), `shop_unlocks.bin` and `shop_new.bin` (the item shop) in the save folder |
| Online image | 0x1C00 bytes (7168): 8 bytes of header and the packed quest archive |

The game, DE and the SDK use none of these quest IDs: the game's event quests are 101xxxx, 102xxxx, 111xxxx and
112xxxx, DE's quests have 4 or 5 digits. Why these digits: `Plugin.md` 7.

## Limits and things left open

- At most 60 Low / High Rank quests, 400 G Rank quests and 50 Arena quests of your own (quests made before 1.7
  beyond these keep working); 10 campaigns, each with up to 20 quests a rank and 50 Arena quests.
- To be shared online a quest's packed archive (and a Surprise quest's hidden copy) must fit in 7160 bytes. Text is
  most of it; the maker warns.
- Clears and NEW marks are kept per hunter name: two hunters with the same name share them. The file keeps 16
  hunters; a 17th replaces the first one in it.
- Restricted characters are told apart by name too, so a normal character with the same name is restricted as well.
- The title, client and description you type go into all 7 languages as written. The objective, failure, monster
  and subquest lines are the game's own, in each language.
- Requirements are the game's own (`Quest_Files.md` 6). A "Low / High / G Rank gear only" rule was not added: the
  game has none, and a rule only the mod checks would not apply to players without it.
- DE monsters are placed by their own ID. They play on the maps where DE's own quests have them, or on any map
  with a warning. DE's quest-bound features (its stage aliases, stand-in swaps) belong to DE's own quests only.
- Online, every player needs the same DE release for a quest with a DE monster.
- Always Enraged is the plugin's: each game runs it for the monsters it runs, so online it holds for everyone only
  when everyone has the mod. Hyper and the start area are the game's own and need nothing.
- A start area without a * is another monster's spawn point in that area: a big monster may start in a tight spot.
  Only areas where the game's quests start some large monster are offered.
- In a Hunt all quest, Ahtal-Ka and Ahtal-Neset come in last, together, and the quest ends when Ahtal-Ka falls.
- The plugin knows the Arena results of its own quests only: no best times are kept for them.
- The EX hunts of 1.4 have no serial file (`Quest_Files.md` 7): their clears are kept since before serials.
- Snowbaron EX's text files count a trailing NUL in their internal name's length (18 for 17 characters). It came
  with the old pack and is harmless.

## The repository

| Folder | What |
|---|---|
| `plugin/` | the Rust project of `cq.nro` |
| `maker/` | the Go source of `Custom Quest Maker` |
| `.github/` | the GitHub build of every system's release |
| `mod/` | the release's `README.txt`, and the 18 EX hunts that came with 1.4 (`romfs/nativeNX`; not in the 1.5 zip) |
| `tools/quest/` | `qd.py` (questData reader), `verify.py` (checks quest archives and their loose copies), `fixplus.py` (adds a missing `questPlus_0000`) |
| `tools/research/` | the static analysis scripts used on the game's code: `armdis.py`, `xref.py` (callers), `ann.py` (disassembly with literals), `dataref.py` (code that takes a data address) |
| `tools/history/` | one-time scripts: `clonequest.py` (the test quests of builds 1-15), `migrate_old.py` (the old pack's Deviant quests to 11500-11517) |
| `package.sh` | builds the plugin and every system's maker and puts the release zips together in `dist/` (`--with-quests` adds the EX hunts) |

Building:

- Everything: `./package.sh` (Rust with `cargo-mhgu-forge`, Go, `zip`).
- Plugin: in `plugin/`, `RUSTC_BOOTSTRAP=1 cargo forge build --release` gives `custom_quests.nro`, shipped as
  `plugins/cq.nro`. Used: rustc 1.97.0, `cargo forge` from `cargo install cargo-mhgu-forge` (2.0.0), the
  `mhgu-forge` 2.0.0 library. `RUSTC_BOOTSTRAP=1` is needed because `.cargo/config.toml` uses `build-std`.
- Maker: in `maker/`, `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "-H windowsgui -s -w" -o "Custom Quest Maker.exe" .`
  Used: Go 1.24.7. `-buildvcs=false` keeps git's details out of the file, so a git checkout builds the same file.
  Without `GOOS=windows` it builds for the machine it runs on (no window of its own: run it with
  `-print-url` and open the address).

Both were checked: built from a clean copy of the repository they give exactly the plugin and maker of the release
(same MD5). The zip's own MD5 changes with every build (file dates).

The research scripts read the game's 1.4.0 main from `$MHGU_MAIN` (else `./main.bin`): uncompressed, each segment at
its offset from main's start. The game's files are not part of this repository. The history scripts need MHGU
Definitive Edition's `tools/arcpack.py` and `tools/gulib` (its source repository), found through `$DE_TOOLS`.

## How things were checked

- The game's code: static analysis of main 1.4.0 with capstone (the scripts in `tools/research`).
- The maker, without the game: on Linux, against a copy of the game's and DE's quest files laid out as an
  MHGURecomp folder. Quests were made through `-build` and through the window's API, the window was driven with
  Playwright in Chrome, and `verify.py` checked every archive: entry order, resources named by the questLink, sizes,
  texts, and the loose copies against the archive. For 1.5, Go tests (not in the repository: they need the game's
  files) built quests of every objective and option and read them back: Hunt-A-Thon tables and texts, capture
  supplies, Musou rows and sizes, monster options in every combination, every start area of a map, Ahtal-Ka in
  Hunt and in Hunt all with 2-4 monsters, and the talisman rules against the game's model for all 4.1 million
  combinations; and a browser test for each window change.
- In game: the author's tests, and the lines the plugin writes to MHGURecomp's `log.txt` (`Plugin.md` 10).
