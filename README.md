# MHGU Custom Quest Generator

By JustAnOldHunter.

Make your own quests for Monster Hunter Generations Ultimate on [MHGURecomp](https://github.com/morerokk/MHGURecomp).
A plugin adds a **Custom Quest** tab to the Hub's quest counter, and **Custom Quest Maker**, a desktop program, builds
the quests for it: pick the rank, the monsters and the map, and it balances the reward, HR points and the monsters'
stats from the game's own quests.

**[Download the latest release](../../releases/latest)**

![Custom Quest Maker](docs/images/maker.png)

## Features

- A Custom Quest tab after Event in the Hub's Low Rank, High Rank and G Rank quests, in the starter Hub and in the
  Hunters' Pub, with up to 200 Low / High Rank and 500 G Rank quests.
- Clear check marks and NEW marks for each hunter on the save.
- Ranks 1-3 stars (Low), 4-7 stars (High), G1-G4 and EX. EX is above G4 and is balanced like the game's EX Deviant
  quests.
- Hunt a target, with up to four other monsters on the map, or hunt all large monsters (2 to 5, arena style, with the
  game's spawn orders). A monster that can't be captured, such as an Elder Dragon, gets a Slay quest, as in the game.
- Monsters and maps of the base game and of [MHGU Definitive Edition](https://github.com/Scrimas/MHGU-Definitive-Edition)
  when it is installed.
- Up to two requirements from the game's own list: Hunter Rank, a weapon type, Blademasters or Gunners only, a
  Hunting Style, No armor/talismans, On-site items only, No Prowlers, a player limit and more.
- Online: only the host needs the mod.
- Comes with 18 EX hunts, one for each Deviant.

## Requirements

- Monster Hunter Generations Ultimate 1.4.0 on MHGURecomp with Forge (tested on MHGURecomp 0.23.5 and Forge 2.0.0).
- Windows for the maker. It opens in a Microsoft Edge window, or in the default browser without Edge.
- Optional: MHGU Definitive Edition (tested with 6.0) for its monsters and maps. Works alongside the MHGU SDK
  (tested with v8).

## Install

1. Download `Custom_Quest_1.4.zip` from the [releases](../../releases/latest).
2. Put its `Custom Quest` folder in `MHGURecomp\mods\`.

## Making quests

1. Run `Custom Quest Maker.exe` in the `Custom Quest` folder. It finds the game and DE by itself (if it can't, see
   the release's `README.txt`).
2. Choose the rank, the objective, the monsters and the map. The reward, HR points and stats are balanced from the
   game's own quests; untick "Balance from the game's own quests" to set them yourself.
3. Add up to two requirements if you like.
4. Save, then restart the game.

Your quests are saved in the mod folder (`romfs\nativeNX`). To share them, share the whole folder. The `README.txt`
in the release has more notes.

## Online

- Only the host needs this mod: friends without it can join and play the quest.
- A quest with a DE monster needs MHGU Definitive Edition for the host and for every friend who joins, all on the
  same DE release.
- MHGURecomp's multiplayer HP setting is the hub host's.

## Quest IDs

If you make other quest mods, these are the IDs this one uses:

| Rank | IDs |
|---|---|
| Low and High Rank | 1090000-1090199 |
| G Rank | 1080000-1080199, 1070000-1070199, 1060000-1060099 |

The bundled EX hunts are 1080000-1080017.

## Building

`./package.sh` builds both programs and puts the release together in `dist/` (Linux or WSL; needs Rust with
[cargo-mhgu-forge](https://github.com/Fexty12573/forge-rs), Go 1.22 or later, and `zip`). With the tool versions
listed in [docs/README.md](docs/README.md#the-repository), the plugin and the maker come out byte for byte those of
the release.

| Folder | What |
|---|---|
| `plugin/` | the Forge plugin `cq.nro` (Rust) |
| `maker/` | Custom Quest Maker (Go) |
| `mod/` | the release's fixed files: its `README.txt` and the bundled quests |
| `tools/` | Python scripts to read and check quest files, and the scripts used to study the game's code |
| `docs/` | how everything works |

## Documentation

- [docs/README.md](docs/README.md): overview, the release files, limits
- [docs/Plugin.md](docs/Plugin.md): the plugin, its hooks, online play
- [docs/Maker.md](docs/Maker.md): how the maker balances and builds a quest
- [docs/Quest_Files.md](docs/Quest_Files.md): the quest file format
- [docs/History.md](docs/History.md): every test build and what it fixed

## License and credits

MIT license, Copyright (c) 2026 JustAnOldHunter ([LICENSE](LICENSE)). You may use, change and share it freely, also
in your own projects, as long as the copyright notice stays with it.

The release includes code from [forge-rs](https://github.com/Fexty12573/forge-rs) by Fexty, the Rust libraries and
the Go runtime ([THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt)).

Thanks to morerokk for MHGURecomp, Fexty for Forge and forge-rs, and Scrimas and contributors for MHGU Definitive
Edition.

This is an unofficial fan project, not affiliated with or endorsed by Capcom. Monster Hunter Generations Ultimate is
© Capcom; you need your own copy of the game.
