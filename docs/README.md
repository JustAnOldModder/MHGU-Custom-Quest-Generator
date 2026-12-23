# Custom Quest: documentation

Custom Quest is a mod for Monster Hunter Generations Ultimate on MHGURecomp. It adds a "Custom Quest" tab to the
Hub's quest counter (Low Rank, High Rank and G Rank, in the starter Hub and in the Hunters' Pub) and comes with
Custom Quest Maker, a desktop program that makes the quests for that tab.

These files say how the mod works, which problems came up while it was made, how each was fixed, and what the
final files are. Every build was tested in game by the author, JustAnOldHunter, with a friend for the online tests.
All work was done in December 2026.

## The setup

| Part | Version |
|---|---|
| Game | Monster Hunter Generations Ultimate 1.4.0 |
| Runner | MHGURecomp 0.23.5 (Windows), with Forge 2.0.0 |
| Tested with | MHGU Definitive Edition 6.0, 0-mhgu-sdk v8, and the rest of the author's mods (30 in the last test) |
| Online tests | two players on MHGURecomp's hub server: a friend with no mods, then the same friend with DE |

Addresses: "main `0x...`" is an offset from the start of the game's code (main sits at `0x00200000` in
MHGURecomp's logs). The plugin's hooks are given as these offsets.

## The final files: Custom Quest 1.4

| File | MD5 | What |
|---|---|---|
| `Custom_Quest_1.4.zip` | `9bafc9a2a04aa1c27344f284a2ffdef7` | the release, as published |
| `Custom Quest/romfs/nativeNX/plugins/cq.nro` | `37ee73357b5e0df0890bc864e40cb12e` | the plugin, build 20 |
| `Custom Quest/Custom Quest Maker.exe` | `f92e5ceaa1c802125246bb70a5e5740f` | the maker, version 1.4 |
| `Custom Quest/README.txt` | `ef6ab289915b2733fb9b57a8e004f969` | install and use |
| `Custom Quest/LICENSE.txt` | `2aa98ceea44a9b9d843f080794dd259c` | the MIT license |
| `Custom Quest/THIRD_PARTY_NOTICES.txt` | `3d175def9ac61ef69ea0a4f1187bcbc7` | the licenses of the code from other projects in the two programs |
| `Custom Quest/romfs/nativeNX/...` (180 files) | `Quest_Files.md` 9 | 18 EX hunts, one per Deviant |

The release is test 23, the last build tested in game, with three differences: the README names the project and its
license, `LICENSE.txt` and `THIRD_PARTY_NOTICES.txt` were added, and the maker was rebuilt after comment-only edits to
its source, so that the published source builds it byte for byte. The maker's code is the same as test 23's
(`37c9f566...`); only Go's build ID at the start of the file differs. The plugin is test 23's, byte for byte.

Install: put the `Custom Quest` folder in `MHGURecomp\mods\`. Nothing else is needed: the plugin loads from the
mod's romfs, and the quests are files next to it.

## The documents

| File | What |
|---|---|
| `Plugin.md` | the plugin: the tab, the quest list, clears and NEW marks, online play, every hook |
| `Maker.md` | Custom Quest Maker: where it finds things, how it balances, how it builds a quest, its start-up fixes |
| `Quest_Files.md` | the files of a quest: archive, questData fields, questLink, texts, serial, the flags file, the online image |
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

## Numbers the mod uses

| What | Values |
|---|---|
| Quest IDs, Low and High Rank | 1090000-1090199 (slots 0-199) |
| Quest IDs, G Rank | 1080000-1080199, 1070000-1070199, 1060000-1060099 (slots 200-699) |
| The bundled EX hunts | 1080000-1080017 |
| Old IDs (moved to the new ones by the maker) | 10800-10999, 11500-11999 (Hub IDs, up to test 21), 1190000-1190499 (test 21) |
| Quest list places | 2048 + slot (2048-2747) |
| Counter tabs | the Hub's 8, 9 and 10 (star codes 7, 8, 9), which have no board in either Hub |
| Save file | `custom_quest_flags.bin` in the save folder |
| Online image | 0x1C00 bytes (7168): 8 bytes of header and the packed quest archive |

The game, DE and the SDK use none of these quest IDs: the game's event quests are 101xxxx, 102xxxx, 111xxxx and
112xxxx, DE's quests have 4 or 5 digits. Why these digits: `Plugin.md` 7.

## Limits and things left open

- At most 200 Low / High Rank quests and 500 G Rank quests.
- To be shared online a quest's packed archive must fit in 7160 bytes. Text is most of it; the maker warns.
- Clears and NEW marks are kept per hunter name: two hunters with the same name share them. The file keeps 16
  hunters; a 17th replaces the first one in it.
- The title, client and description you type go into all 7 languages as written. The objective, failure, monster
  and subquest lines are the game's own, in each language.
- Requirements are the game's own (`Quest_Files.md` 6). A "Low / High / G Rank gear only" rule was not added: the
  game has none, and a rule only the mod checks would not apply to players without it.
- DE monsters are placed by their own ID. They play on the maps where DE's own quests have them, or on any map
  with a warning. DE's quest-bound features (its stage aliases, stand-in swaps) belong to DE's own quests only.
- Online, every player needs the same DE release for a quest with a DE monster.
- The bundled EX hunts have no serial file (`Quest_Files.md` 7): their clears are kept since before serials.
- Snowbaron EX's text files count a trailing NUL in their internal name's length (18 for 17 characters). It came
  with the old pack and is harmless.

## The repository

| Folder | What |
|---|---|
| `plugin/` | the Rust project of `cq.nro` |
| `maker/` | the Go source of `Custom Quest Maker.exe` |
| `mod/` | the release's fixed files: `README.txt` and the bundled quests (`romfs/nativeNX`) |
| `tools/quest/` | `qd.py` (questData reader), `verify.py` (checks quest archives and their loose copies), `fixplus.py` (adds a missing `questPlus_0000`) |
| `tools/research/` | the static analysis scripts used on the game's code: `armdis.py`, `xref.py` (callers), `ann.py` (disassembly with literals), `dataref.py` (code that takes a data address) |
| `tools/history/` | one-time scripts: `clonequest.py` (the test quests of builds 1-15), `migrate_old.py` (the old pack's Deviant quests to 11500-11517) |
| `package.sh` | builds both programs and puts the release zip together in `dist/` |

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
  texts, and the loose copies against the archive.
- In game: the author's tests, and the lines the plugin writes to MHGURecomp's `log.txt` (`Plugin.md` 10).
