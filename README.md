# MHGU Custom Quest Generator

By JustAnOldHunter.

Make your own quests for Monster Hunter Generations Ultimate on [MHGURecomp](https://github.com/morerokk/MHGURecomp).
A plugin adds a **Custom Quest** tab and a **Campaign** button to the Hub's quest counter, and **Custom Quest
Maker**, a desktop program, builds the quests for them: pick the rank, the monsters and the map, and it balances the
reward, HR points and the monsters' stats from the game's own quests.

**[Download the latest release](../../releases/latest)**

![Custom Quest Maker](docs/images/maker.png)

## Features

- A Custom Quest tab after Event in the Hub's Low Rank, High Rank and G Rank quests, in the starter Hub and in the
  Hunters' Pub, with up to 60 Low / High Rank, 400 G Rank and 50 Arena quests of your own.
- Campaigns: quest chains over the ranks HR1 to HR7, G1 to G4 and EX, made by hand or at random (see below).
- Restricted Mode: a campaign with a new character of its own and a shop that grows as it hunts (see below).
- A Randomize button in the quest editor.
- Clear check marks and NEW marks for each hunter on the save.
- Ranks 1-3 stars (Low), 4-7 stars (High), G1-G4, EX and Musou. EX is above G4 and is balanced like the game's EX
  Deviant quests; Musou is EX with every monster's HP and attack at the top of the game's table and gold crown sizes.
- Objectives:
  - Hunt a target (a Slay quest for a monster that can't be captured, as in the game);
  - Capture a target, with capture supplies in the box;
  - Hunt all large monsters: 2 to 5, with the game's spawn orders;
  - Hunt-A-Thon: one monster up to 99 times, a Paw Pass Ticket after the kills you choose.
- Arena quests: five fixed loadouts made from scratch in a gear editor (weapon, armor, decorations, talisman, style,
  Hunter Arts, pouch, ammo, kinsect), with grade times and points.
- Per monster: Hyper (where the game has it), Always Enraged (Bloodbath Diablos starts in its last, all-red stage,
  Molten Tigrex in his second enrage), Frenzy (MHGU Definitive Edition), the area where it starts, and its size.
- Surprise quests: online, the other hunters see a ? icon and the objective without the monster's name.
- Monsters and maps of the base game and of [MHGU Definitive Edition](https://github.com/Scrimas/MHGU-Definitive-Edition)
  when it is installed. Ahtal-Ka works on any map: the maker adds Ahtal-Neset, as the game's own quests have it.
- Up to two requirements from the game's own list: Hunter Rank, a weapon type, Blademasters or Gunners only, a
  Hunting Style, No armor/talismans, On-site items only, No Prowlers, a player limit and more.
- Online: only the host needs the mod for a custom quest (some options excepted, see below).

## New in 1.8

- Restricted Mode: a campaign can bring a character of its own, with an item shop that grows as it hunts (see below).
- New quests cost nothing to take. A Hunt all pays one Hunt's reward × 1.5, 2, 2.5 or 3, a Hunt-A-Thon × 1.5.
- Frenzy for Red Khezu and Purple Gypceros with MHGU Definitive Edition 6.1 or newer. Compatible with 6.1.
- Fatalis, Crimson Fatalis (the game's and 4U's) and White Fatalis leave their bodies behind: no Hunt-A-Thon and no
  Ahtal-Ka for them, and in a Hunt all they come in last (two at most, together). A quest made before with one of them
  anywhere else needs opening and saving again.
- A quest for a monster the game has no quest of at its rank now carves and gathers at the quest's own rank (G Rank
  Nakarkos gave High Rank materials before). The maker repairs existing quests when it opens and keeps the old files in
  `campaigns/before-levels`.
- Campaign quests only reward Hyper materials from the rank where the game first gives them.
- The maker remembers your ban lists. Custom and campaign quests show by name in the Favorites & Recents mod's lists.
- No small monsters in the arenas, F. Slayground included.

## New in 1.7

### Campaigns (at the Hub quest counter)

- Ranks HR1-HR7, G1-G4 and EX, up to 20 quests each. Clear the Key Quests to get the Urgent, which opens the next
  rank.
- Build your own or generate one, with Balanced or Chaotic randomness, Hard Urgents, Always Enraged, Hyper, Frenzy,
  repeated monsters and bans.
- Optional hidden Key Quests and Surprise quests.
- Keep up to 10 campaigns, and share them as .zip files. One is in the game at a time; your progress is saved even if
  you swap campaigns.
- To play together, everyone needs this version and the same campaign turned on.

### Also new

- 4U Crimson Fatalis can't be in a Hunt-A-Thon, since his body stays.
- Always Enraged Molten Tigrex uses his second enrage.
- Frenzy, from the start or during the hunt, and DE's Apex monsters now appear as Apex. Both need MHGU Definitive
  Edition, and every player needs the plugin.
- Deviants use their Special Permit attack: I in Low Rank, VI in High Rank, G3 in G Rank.
- Nakarkos is High Rank and up only.
- Gogmazios' recommended HP is capped at 6,000 (Low) and 12,000 (High).
- Single-size monsters no longer get random sizes, and random Hunt-A-Thons include 3 Farcasters.
- A Linux and a macOS version of the maker (so far only the Windows one has been used with the game).

## Mod monsters

Each needs its own monster mod, and those mods may not be fully compatible with each other. They all get along for me locally because I edited the mods to be compatible. I can't upload the compatibility fixes, but you can do it locally with Claude too.

- Estrellian, Doom Estrellian and Arbiter Estrellian: https://gamebanana.com/mods/759266
- Elzelion: https://github.com/Ghostyy115/Elzelion-MHGU
- Howling Zinogre, Supremacy Doragyurosu, Voljang and Varusaburosu: https://github.com/super-wzk/mhgu-mods
- Dreadfire Rathalos, Fiercewater Nargacuga, Blastpeak Duramboros, Landconquest Lagiacrus, Immortal Zinogre, Iceblast Brachydios and Morudomunto
- Lightenna and Scarlet Lightenna: https://gamebanana.com/mods/762786

### Rules for those monsters

- None can be Hyper or Always Enraged.
- The 3 Estrellians, Elzelion, the four Frontier monsters and the 2 Lightennas leave their bodies behind, so they can't be in a Hunt-A-Thon. In Hunt All, they have limits on their position.
- Elzelion, Howling Zinogre, Doragyurosu and Voljang must be there from the start, so a Hunt All with one has two monsters.
- Any Estrellian has to come last and its butterflies take a large monster slot. You can only have one Estrellian per quest.

## Requirements

- Monster Hunter Generations Ultimate 1.4.0 on MHGURecomp (tested on MHGURecomp 0.23.5).
- The maker runs on Windows, where it opens in a Microsoft Edge window or in the default browser, and on Linux
  (the Steam Deck in Desktop Mode too). Builds for the community forks of MHGURecomp (macOS, Linux ARM64) are
  included. Only the Windows maker has been used with the game so far.
- Optional: MHGU Definitive Edition (tested with 6.0 and 6.1) for its monsters and maps. Works alongside the MHGU SDK
  (tested with v8).

## Install

1. Download your system's zip from the [releases](../../releases/latest):

   | System | File |
   |---|---|
   | Windows | `Custom_Quest_1.8.zip` |
   | Linux, Steam Deck | `Custom_Quest_1.8_Linux.zip` |
   | Linux ARM64 | `Custom_Quest_1.8_Linux_ARM64.zip` |
   | macOS | `Custom_Quest_1.8_macOS.zip` |

2. Put its `Custom Quest` folder in MHGURecomp's `mods` folder.

Updating: copy the new folder over the old one, then run the maker once. Your quests stay: the zips hold no quests.
The 18 EX Deviant hunts that came with 1.4 stay as they are; to get them on a new install, take them from
[1.4's zip](../../releases/tag/v1.4).

## Making quests

1. Run `Custom Quest Maker` in the `Custom Quest` folder. It finds the game and DE by itself (if it can't, or if it
   doesn't start on Linux or macOS, see the release's `README.txt`).
2. Choose the rank, the objective, the monsters and the map. The reward, HR points and stats are balanced from the
   game's own quests; untick "Balance from the game's own quests" to set them yourself. Quests cost nothing to take.
   A Hunt all pays one Hunt's reward of its rank × 1.5, 2, 2.5 or 3 (2 to 5 monsters), a Hunt-A-Thon × 1.5.
3. Add up to two requirements if you like.
4. Save, then restart the game.

Your quests are saved in the mod folder (`romfs\nativeNX`). To share them, share the whole folder. The `README.txt`
in the release has more notes.

## Campaigns

In the maker, **+ New campaign** makes one (your own quests or a random one) and **Import a campaign** takes a shared
.zip. **Play this campaign** puts it in the game, under **Campaign** at the Hub quest counter; **Turn off** takes it
out. Campaigns are kept in the mod folder's `campaigns` folder.

Campaign quests only reward Hyper materials from the rank the game's own Hub quests first give them (HR6, HR7, G2, G3
or G4). Campaigns made by 1.7 or earlier are changed when the maker starts; the quests as they were go to
`campaigns/before-hyper`.

## Restricted Mode

A new campaign (your own quests or a random one) can bring a character of its own: tick **Make a new restricted
character**, type a name and choose a save slot, with the game closed. A slot in use is replaced (the maker asks first).
That character starts at HR 13 (no cap) with Bulldrome and Jaggi armor, Lv4 Petrified weapons and 10 of every
decoration, and sees campaign quests only: none of the game's, no Event Quests and no Custom Quests. It starts with
5,000z and gets every Hunter Art and canteen food. Its item shop sells at twice each item's selling value and has tabs
(L and R): basic supplies, plus LR, HR and GR tabs that fill with the materials of what it hunts, each listed once in
the lowest tab it belongs to. A monster the game doesn't have at a quest's rank (Valstrax in Low Rank, Fatalis in Low
or High Rank) carves only First-aid Med+ for it, and its part breaks and capture give nothing. The other slots are not
changed, and what the maker changes in the save folder is first copied to its `custom-quest-backups` folder.

The shop and the Hunter Art and canteen unlocks can also be given to one normal character each, by name: see the
release's `README.txt`.

## Online

- Custom quests: only the host needs this mod. Friends without it can join and play, Arena and Surprise quests
  included.
- Campaigns: everyone needs this version and the same campaign turned on.
- Frenzy and Apex monsters: every player needs the plugin.
- Always Enraged: all players need the mod to ensure it works properly. The quest can still be played online, but
  the monster may not stay enraged for everyone.
- For a quest with a mod monster, expect every player to need that monster mod (not tested online without it).
- A quest with a DE monster needs MHGU Definitive Edition for the host and for every friend who joins, all on the
  same DE release.
- MHGURecomp's multiplayer HP setting is the hub host's.

## Quest IDs

If you make other quest mods, these are the IDs this one uses:

| Rank | Your quests | The campaign in the game |
|---|---|---|
| Low and High Rank | 1090000-1090059 | 1090060-1090199 |
| G Rank | 1080000-1080199, 1070000-1070199 | 1060000-1060099 |
| Arena (any rank) | 1020100-1020149 | 1020150-1020199 |

The EX hunts that came with 1.4 are 1080000-1080017.

## Building

`./package.sh` builds the plugin and the maker for every system and puts the releases together in `dist/` (Linux or
WSL; needs Rust with [cargo-mhgu-forge](https://github.com/Fexty12573/forge-rs), Go 1.22 or later, and `zip`). GitHub
Actions runs it on every push to `main` ([.github/workflows/build.yml](.github/workflows/build.yml)) and drafts the
release of the newest `docs/releases/<version>.md`; publishing the draft makes the version's tag.

| Folder | What |
|---|---|
| `plugin/` | the Forge plugin `cq.nro` (Rust) |
| `maker/` | Custom Quest Maker (Go) |
| `mod/` | the release's `README.txt`, and the 18 EX hunts that came with 1.4 (`./package.sh --with-quests` adds them) |
| `.github/` | the GitHub build |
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
