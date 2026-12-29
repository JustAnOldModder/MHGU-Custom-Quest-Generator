//! Which unlocked items the shop still shows as NEW. An item is NEW from when it first joins a hunter's LR, HR or GR
//! tab until the cursor goes over it, as with the game's own new stock. What the shop has from the start never is.
//!
//! Kept in the save data beside the unlocks: savedata:/shop_new.bin, 'SHN1', u32 hunters, then per hunter {name 32
//! bytes (as in shop_unlocks.bin), the items offered so far 512 bytes, the items still NEW 512 bytes} (bit n: item n).
//! A hunter with no entry yet starts with all they have then as seen: progress from before this is not NEW.

use crate::save_bytes;
use alloc::boxed::Box;
use alloc::vec::Vec;
use forge::log::prelude::*;

const KEYLEN: usize = 32;
const SET: usize = 512;
const RECLEN: usize = KEYLEN + 2 * SET;
const HEAD: &[u8; 4] = b"SHN1";

struct Seen { key: [u8; KEYLEN], known: [u8; SET], new: [u8; SET] }

static mut ALL: Vec<Box<Seen>> = Vec::new();
static mut READ: bool = false;
static mut CHANGED: bool = false;

fn path() -> alloc::string::String { alloc::format!("{}:/shop_new.bin", forge::fs::savedata::mount_point()) }

fn all() -> &'static mut Vec<Box<Seen>> {
    unsafe {
        let all = &mut *core::ptr::addr_of_mut!(ALL);
        if !READ {
            READ = true;
            let mounted = forge::fs::savedata::mount();
            if let Some(b) = forge::fs::read(&path()) {
                if b.len() >= 8 && &b[0..4] == HEAD {
                    let n = u32::from_le_bytes([b[4], b[5], b[6], b[7]]) as usize;
                    for r in b[8..].chunks_exact(RECLEN).take(n) {
                        let mut s = Box::new(Seen { key: [0; KEYLEN], known: [0; SET], new: [0; SET] });
                        s.key.copy_from_slice(&r[..KEYLEN]);
                        s.known.copy_from_slice(&r[KEYLEN..KEYLEN + SET]);
                        s.new.copy_from_slice(&r[KEYLEN + SET..]);
                        all.push(s);
                    }
                }
            }
            if mounted { forge::fs::savedata::unmount(); }
        }
        all
    }
}

fn get(set: &[u8; SET], id: u16) -> bool { set.get(id as usize / 8).is_some_and(|b| b >> (id % 8) & 1 != 0) }
fn put(set: &mut [u8; SET], id: u16, on: bool) {
    if let Some(b) = set.get_mut(id as usize / 8) { if on { *b |= 1 << (id % 8); } else { *b &= !(1 << (id % 8)); } }
}

/// the items the hunter's rank tabs hold now: those not offered before are NEW, unless the shop had them from the
/// start (`starters`). For a hunter seen for the first time nothing is
pub fn offer(key: &[u8; KEYLEN], tabs: &[Vec<u16>], starters: &[u16]) {
    let all = all();
    let (at, first) = match all.iter().position(|s| &s.key == key) {
        Some(at) => (at, false),
        None => { all.push(Box::new(Seen { key: *key, known: [0; SET], new: [0; SET] })); (all.len() - 1, true) }
    };
    let s = &mut all[at];
    let mut changed = first;
    for &id in tabs.iter().flatten() {
        if get(&s.known, id) { continue; }
        put(&mut s.known, id, true);
        if !first && !starters.contains(&id) { put(&mut s.new, id, true); }
        changed = true;
    }
    if changed { unsafe { CHANGED = true; } }
}

/// whether the hunter has an entry yet (before it gets more unlocks, what it already has is offered as seen)
pub fn met(key: &[u8; KEYLEN]) -> bool { all().iter().any(|s| &s.key == key) }

/// whether an item still shows as NEW
pub fn is_new(key: &[u8; KEYLEN], id: u16) -> bool { all().iter().any(|s| &s.key == key && get(&s.new, id)) }

/// the cursor is on the item: it is no longer NEW
pub fn looked(key: &[u8; KEYLEN], id: u16) {
    if let Some(s) = all().iter_mut().find(|s| &s.key == key) {
        if get(&s.new, id) {
            put(&mut s.new, id, false);
            unsafe { CHANGED = true; }
        }
    }
}

/// how many items are still NEW
pub fn count(key: &[u8; KEYLEN]) -> u32 {
    all().iter().find(|s| &s.key == key).map_or(0, |s| s.new.iter().map(|b| b.count_ones()).sum())
}

/// write what changed (not while the cursor moves: when the shop's list is left, rebuilt or its tab changed)
pub fn store() {
    if !unsafe { CHANGED } { return; }
    unsafe { CHANGED = false; }
    let all = all();
    let mut buf = Vec::with_capacity(8 + all.len() * RECLEN);
    buf.extend_from_slice(HEAD);
    buf.extend_from_slice(&(all.len() as u32).to_le_bytes());
    for s in all.iter() {
        buf.extend_from_slice(&s.key);
        buf.extend_from_slice(&s.known);
        buf.extend_from_slice(&s.new);
    }
    unsafe { save_bytes(&path(), &buf); }
    info!("shop: NEW marks saved for {} hunter(s)", all.len());
}
