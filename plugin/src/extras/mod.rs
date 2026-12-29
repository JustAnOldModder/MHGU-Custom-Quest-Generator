//! The tabbed item shop with its hunt unlocks, and the unlocked hunter arts and canteen (before 1.7.1 three mods of their
//! own: Free Shop, Hunt Drops and Unlock All). Each is for the Restricted Mode characters (restricted.rs) and for the
//! one character its own text file in nativeNX names; the shop and the unlocks go by either of the two files
//! (free_shop_character.txt, hunt_drops_character.txt). A part's hooks go in only when that can be somebody, and not
//! while its old separate plugin is installed: that one keeps the job, as two plugins cannot both hook the same code.

use crate::{ld8, ld32, main_, restricted};
use alloc::vec::Vec;
use forge::log::prelude::*;

mod arts;
mod news;
mod shop;
mod unlocks;

/// the files that name a character for the shop and its unlocks, in romfs
const SHOP_FILES: [&str; 2] = ["free_shop_character.txt", "hunt_drops_character.txt"];

/// main: the pointer to the save manager's pointer; its +0x3834c is the character's guild card, the name at +0x20
const SAVE_MANAGER: u32 = 0x183_8dac;

pub use shop::help_text;

/// capital and small A to Z count as the same letter
fn low(c: u16) -> u16 { if (65..=90).contains(&c) { c + 32 } else { c } }

/// whether a part is for this character: a Restricted Mode one, or the one its file names
fn is_for(hunter: &[u16], wanted: &[u16]) -> bool {
    restricted::listed(hunter)
        || hunter.len() == wanted.len() && hunter.iter().zip(wanted).all(|(&a, &b)| low(a) == low(b))
}

/// whether this character gets the shop and its unlocks
fn is_named(hunter: &[u16]) -> bool {
    SHOP_FILES.iter().any(|file| is_for(hunter, &wanted_name(file)))
}

/// the loaded character's name, UTF-16, from the guild card
fn card_name() -> Option<Vec<u16>> {
    unsafe {
        let pp = ld32(main_() + SAVE_MANAGER); if pp == 0 { return None; }
        let mgr = ld32(pp); if mgr == 0 { return None; }
        let card = ld32(mgr + 0x3834c); if card == 0 { return None; }
        let mut name = Vec::new();
        for i in 0..16u32 {
            let c = u16::from_le_bytes([ld8(card + 0x20 + 2 * i), ld8(card + 0x21 + 2 * i)]);
            if c == 0 { break; }
            name.push(c);
        }
        if name.is_empty() { None } else { Some(name) }
    }
}

/// the name in a text file of nativeNX: its first line that holds anything, without the spaces around it. Reads
/// what Notepad saves: UTF-8, with or without a byte order mark, and UTF-16.
fn wanted_name(file: &str) -> Vec<u16> {
    let path = alloc::format!("{}:/nativeNX/{}", forge::fs::romfs::mount_point(), file);
    let Some(file) = forge::fs::read(&path) else { return Vec::new(); };
    let bytes: &[u8] = &file;
    let text: Vec<u16> = if let Some(rest) = bytes.strip_prefix(&[0xff, 0xfe]) {
        rest.chunks_exact(2).map(|c| u16::from_le_bytes([c[0], c[1]])).collect()
    } else {
        let rest = bytes.strip_prefix(&[0xef, 0xbb, 0xbf]).unwrap_or(bytes);
        alloc::string::String::from_utf8_lossy(rest).encode_utf16().collect()
    };
    let blank = |c: &u16| matches!(*c, 0 | 9 | 13 | 32 | 0x3000);
    for line in text.split(|&c| c == 10) {
        let Some(first) = line.iter().position(|c| !blank(c)) else { continue; };
        let last = line.iter().rposition(|c| !blank(c)).unwrap_or(first);
        return line[first..=last].to_vec();
    }
    Vec::new()
}

/// whether the old separate plugin that does a part's job is installed (logged)
fn old_mod(part: &str, plugin: &str) -> bool {
    let path = alloc::format!("{}:/nativeNX/plugins/{}", forge::fs::romfs::mount_point(), plugin);
    let there = forge::fs::file_exists(&path);
    if there { error!("{}: the separate {} is still installed and does this; remove that mod to use the one in Custom Quest", part, plugin); }
    there
}

/// called once at start, after the Restricted Mode list is read
pub fn install() {
    let m = main_();
    let listed = restricted::count() > 0;
    if listed || SHOP_FILES.iter().any(|file| !wanted_name(file).is_empty()) {
        if !old_mod("item shop", "free_shop.nro") { shop::install(m); }
        if !old_mod("hunt unlocks", "hunt_drops.nro") { unlocks::install(m); }
    }
    if (listed || !wanted_name(arts::NAME_FILE).is_empty()) && !old_mod("unlock all", "unlock_all.nro") {
        arts::install(m);
    }
}
