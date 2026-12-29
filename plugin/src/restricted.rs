//! Restricted Mode: the characters the maker lists in nativeNX/restricted_characters.txt (restricted.go there) see
//! campaign quests only. Every quest of the game's answers "not open" for them (lib.rs, the two quest-open hooks),
//! and the counters get empty quest lists (event quests are never asked), with no Event or Custom Quest tab. They also get the tabbed item shop with its hunt unlocks, and
//! every hunter art and canteen dish (extras/). A monster below the game's rank for it gives them First-aid Med+ carves
//! and no break or capture rewards (lib.rs). Other characters are not touched.

use super::*;
use alloc::vec::Vec;

const LIST: &str = "nativeNX/restricted_characters.txt";
static mut NAMES: Vec<Vec<u16>> = Vec::new();
static mut LAST: Option<bool> = None;

fn names() -> &'static [Vec<u16>] { unsafe { &*core::ptr::addr_of!(NAMES) } }

/// the list: one name a line, UTF-8 (with or without a byte order mark); read once, at start
pub fn load() {
    let Some(b) = forge::fs::read(&alloc::format!("{}:/{}", forge::fs::romfs::mount_point(), LIST)) else { return; };
    let text = core::str::from_utf8(&b).unwrap_or("");
    let read: Vec<Vec<u16>> = text.trim_start_matches('\u{feff}').lines().map(str::trim).filter(|l| !l.is_empty())
        .map(|l| l.encode_utf16().collect()).collect();
    unsafe { *core::ptr::addr_of_mut!(NAMES) = read; }
    info!("restricted mode: {} character(s) listed", names().len());
}

pub fn count() -> usize { names().len() }

/// whether the list holds this name (capital and small A to Z count as the same letter)
pub fn listed(name: &[u16]) -> bool {
    let low = |c: u16| if (65..=90).contains(&c) { c + 32 } else { c };
    names().iter().any(|n| n.len() == name.len() && n.iter().zip(name).all(|(&a, &b)| low(a) == low(b)))
}

/// whether the loaded character is in the list
pub fn on() -> bool {
    if names().is_empty() { return false; }
    let mut key = [0u8; KEYLEN];
    if !unsafe { hunter_key(&mut key) } { return false; }
    let mut name = [0u16; KEYLEN / 2];
    for (c, b) in name.iter_mut().zip(key.chunks_exact(2)) { *c = u16::from_le_bytes([b[0], b[1]]); }
    let is = listed(&name[..name.iter().position(|&c| c == 0).unwrap_or(name.len())]);
    unsafe {
        if LAST != Some(is) {
            LAST = Some(is);
            info!("restricted mode: {}", if is { "on for this character: the game's quests are hidden" } else { "off for this character" });
        }
    }
    is
}
