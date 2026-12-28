Custom Quest 1.7
================

Part of MHGU Custom Quest Generator, by JustAnOldHunter. Free to use,
change and share under the MIT license (LICENSE.txt), keeping the credit.

Adds a "Custom Quest" tab after Event in the Hub's Low Rank, High Rank and
G Rank quests (in the starter Hub and in the Pub), a "Campaign" button at the
Hub's quest counter, and a quest maker to fill both. Clears and NEW marks are
kept per hunter.

Needs MHGURecomp with Forge (tested on MHGURecomp 0.23.5, Forge 2.0.0).
Works with MHGU Definitive Edition and the SDK.

Install: put the "Custom Quest" folder in MHGURecomp's "mods" folder.
Updating: copy this folder over the old one. Your quests stay: this zip
holds no quests (the 18 EX Deviant hunts came with 1.4). Run the maker once
after updating, then start the game.

New in 1.7
----------
Campaigns (at the Hub's quest counter)
- Ranks HR1-HR7, G1-G4 and EX, up to 20 quests each. Clear the Key Quests to
  get the Urgent, which opens the next rank.
- Build your own or generate one, with Balanced or Chaotic randomness, Hard
  Urgents, Always Enraged, Hyper, Frenzy, repeated monsters and bans.
- Optional hidden Key Quests and Surprise quests.
- Keep up to 10 campaigns and share them as .zip files. One is in the game at
  a time; your progress in each is kept when you swap.
- To play together, everyone needs this version and the same campaign on.

Also new
- A Randomize button in the quest editor.
- Frenzy, from the start or during the hunt; DE's Apex monsters appear as
  Apex. Both need MHGU Definitive Edition, and every player needs the plugin.
- Always Enraged Molten Tigrex goes into his second enrage.
- 4U Crimson Fatalis leaves his body behind, so he can't be in a Hunt-A-Thon.
- Your own quests now have 60 Low / High Rank, 400 G Rank and 50 Arena places
  (the other quest IDs are kept for campaigns).

Rules the maker now follows
- Deviants use their Special Permit attack: I in Low Rank, VI in High Rank,
  G3 in G Rank.
- Nakarkos is High Rank and up only.
- Gogmazios' recommended HP is capped at 6,000 (Low) and 12,000 (High).
- Monsters with one size no longer get a random one.
- Random Hunt-A-Thons come with 3 Farcasters.

Mod monsters
------------
Each needs its own monster mod, and those mods may not be fully compatible with each other. They all get along for me locally because I edited the mods to be compatible. I can't upload the compatibility fixes, but you can do it locally with Claude too.

- Estrellian, Doom Estrellian and Arbiter Estrellian: https://gamebanana.com/mods/759266
- Elzelion: https://github.com/Ghostyy115/Elzelion-MHGU
- Howling Zinogre, Supremacy Doragyurosu, Voljang and Varusaburosu: https://github.com/super-wzk/mhgu-mods
- Dreadfire Rathalos, Fiercewater Nargacuga, Blastpeak Duramboros, Landconquest Lagiacrus, Immortal Zinogre, Iceblast Brachydios and Morudomunto
- Lightenna and Scarlet Lightenna: https://gamebanana.com/mods/762786

Rules for those monsters

- None can be Hyper or Always Enraged.
- The 3 Estrellians, Elzelion, the four Frontier monsters and the 2 Lightennas leave their bodies behind, so they can't be in a Hunt-A-Thon. In Hunt All, they have limits on their position.
- Elzelion, Howling Zinogre, Doragyurosu and Voljang must be there from the start, so a Hunt All with one has two monsters.
- Any Estrellian has to come last and its butterflies take a large monster slot. You can only have one Estrellian per quest.

Starting the maker
------------------
Windows: run "Custom Quest Maker.exe" in this folder. It opens in an Edge
window, or in the default browser.
Linux (the Steam Deck too, in Desktop Mode): use the Linux zip, and run
"Custom Quest Maker". If a double click does nothing, open a terminal in this
folder and run:
  chmod +x "Custom Quest Maker"; ./"Custom Quest Maker"
macOS: use the macOS zip ("Custom Quest Maker" on Apple silicon, the
"(Intel)" one on Intel). macOS blocks it the first time: in a terminal, in
this folder:
  xattr -dr com.apple.quarantine . ; chmod +x "Custom Quest Maker"*
So far only the Windows maker has been used with the game.

Making quests
-------------
1. Start the maker.
2. Choose the rank, the objective, the monsters and the map. Zenny, HR points
   and the monsters' stats are balanced from the game's own quests; untick
   "Balance from the game's own quests" to set them yourself.
   Ranks: 1-3 stars Low Rank, 4-7 stars High Rank, G1-G4, EX and Musou in
   G Rank. EX is above G4 and is balanced like the game's EX Deviant quests;
   Musou is EX with every monster's HP and attack rows at the top of the
   game's table and gold crown sizes.
   Objectives: Hunt (a Slay quest for a monster that can't be captured, as
   in the game), Capture (capture supplies in the box), Hunt all large
   monsters (2 to 5, in the game's spawn orders) and Hunt-A-Thon (one
   monster up to 99 times; a Paw Pass Ticket after the kills you choose).
3. For each monster: Hyper (where the game has it), Always Enraged, its
   start area and its size. Always Enraged Bloodbath Diablos starts in its
   last, all-red stage. Ahtal-Ka gets Ahtal-Neset, as in the game's own
   quests; in Hunt all large monsters they come in last, together.
4. Arena: choose the Arena objective and make the five loadouts the hunters
   choose from, with the grade times and points.
5. Surprise: online, the other hunters see a ? icon and the objective
   without the monster's name.
6. Up to two requirements, from the game's own list: Hunter Rank, one weapon
   type, Blademasters or Gunners only, one Hunting Style, RARE 1 weapons only,
   No armor/talismans, On-site items only, No Prowlers, or a player limit.
   Every hunter's game checks them when taking or joining the quest, with or
   without this mod.
7. Save, then restart the game.
The Randomize button picks what you tick: monsters, map and so on.

Quests are saved in this folder (romfs\nativeNX). To share your quests, share
the whole folder.

Campaigns
---------
1. In the maker: "+ New campaign", then make your own quests or a random
   campaign. "Import a campaign" takes a .zip someone exported.
2. "Play this campaign" puts it in the game; "Turn off" takes it out. They are
   kept in this folder's "campaigns" folder.
3. In the game: Hub quest counter, Campaign.

Online
------
- Only the host needs this mod for a Custom Quest (see below for the
  exceptions).
- Campaigns: everyone needs this version and the same campaign turned on.
- Frenzy and Apex monsters: every player needs the plugin.
- For a quest with a mod monster, expect every player to need that monster
  mod (not tested online without it).
- Always Enraged: all players need the mod to ensure it works properly. It
  can still be used online, but the enraged state may not be consistent.
- A quest with a DE monster needs MHGU Definitive Edition, for the host and
  for every friend who joins (the same DE release for everyone).

Notes
-----
- Quest IDs of your own quests: 1090000-1090059 (Low and High Rank),
  1080000-1080199 and 1070000-1070199 (G Rank), 1020100-1020149 (Arena).
  The campaign in the game uses 1090060-1090199, 1060000-1060099 and
  1020150-1020199. If one of your quests from an earlier version sits on one
  of these, the maker moves it to a free place (its clear mark starts over).
- Quests of older test versions move to these IDs when the maker starts.
- The reward is a multiple of 100 z per faint: the game gives one more faint
  than the quest has when the reward isn't a multiple of the faint count.
  The maker rounds it, and fixes quests of earlier versions when it starts.
- A start area without a * is another monster's spawn point there: a big
  monster may start in a tight spot.
- Keep each quest's files together. A new or edited quest starts uncleared
  (its .cqid file changes each time it is saved).
- Clears and NEW marks are stored in custom_quest_flags.bin in your save
  folder.
- If the maker can't find the game, make a file named
  "Custom Quest Maker settings.json" in this folder containing
  {"gameDir": "D:/MHGURecomp/data/nativeNX"} (your game's nativeNX folder;
  on Linux or macOS, its path there).
