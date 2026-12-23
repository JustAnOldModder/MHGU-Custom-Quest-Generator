Custom Quest 1.4
================

Part of MHGU Custom Quest Generator, by JustAnOldHunter. Free to use,
change and share under the MIT license (LICENSE.txt), keeping the credit.

Adds a "Custom Quest" tab after Event in the Hub's Low Rank, High Rank and
G Rank quests (in the starter Hub and in the Pub), and a quest maker to fill
it. Clears and NEW marks are kept per hunter.

Comes with 18 EX hunts, one for each Deviant (G Rank, EX).

Needs MHGURecomp with Forge (tested on MHGURecomp 0.23.5, Forge 2.0.0).
Works with MHGU Definitive Edition and the SDK.

Install: put the "Custom Quest" folder in MHGURecomp\mods\.

Making quests
-------------
1. Run "Custom Quest Maker.exe" in this folder. It opens in an Edge window.
2. Choose the rank, the objective, the monsters and the map. Zenny, HR points
   and the monsters' stats are balanced from the game's own quests; untick
   "Balance from the game's own quests" to set them yourself.
   Ranks: 1-3 stars Low Rank, 4-7 stars High Rank, G1-G4 and EX G Rank. EX is
   above G4 and is balanced like the game's EX Deviant quests.
   A monster that can't be captured (an Elder Dragon, Kirin...) gets a Slay
   quest, as the game's own quests do.
3. Up to two requirements, from the game's own list: Hunter Rank, one weapon
   type, Blademasters or Gunners only, one Hunting Style, RARE 1 weapons only,
   No armor/talismans, On-site items only, No Prowlers, or a player limit.
   Every hunter's game checks them when taking or joining the quest, with or
   without this mod.
4. Save, then restart the game.

Quests are saved in this folder (romfs\nativeNX). To share your quests, share
the whole folder.

Online
------
- Only the host needs this mod.
- A quest with a DE monster needs MHGU Definitive Edition, for the host and
  for every friend who joins (the same DE release for everyone).

Notes
-----
- Quest IDs: 1090000-1090199 (Low and High Rank); 1080000-1080199,
  1070000-1070199 and 1060000-1060099 (G Rank). Quests of earlier versions
  move to these when the maker starts.
- The reward is a multiple of 100 z per faint: the game gives one more faint
  than the quest has when the reward isn't a multiple of the faint count.
  The maker rounds it, and fixes quests of earlier versions when it starts.
- Keep each quest's files together. A new or edited quest starts uncleared
  (its .cqid file changes each time it is saved).
- Clears and NEW marks are stored in custom_quest_flags.bin in your save
  folder.
- If the maker can't find the game, make a file named
  "Custom Quest Maker settings.json" in this folder containing
  {"gameDir": "D:/MHGURecomp/data/nativeNX"} (your game's nativeNX folder).
