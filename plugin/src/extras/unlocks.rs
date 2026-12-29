//! What a named character's hunts have unlocked in the item shop (its LR, HR and GR tabs, shop.rs):
//! - from the start: the Low Rank material set (small monsters, tickets, ores, bugs and the other materials no large
//!   monster gives);
//! - when a quest is cleared: the material set of its rank and the ranks below, and every material, for the quest's
//!   rank and the ranks below, of each large monster slain or captured in it (the Definitive Edition's monsters too).
//! No Hyper materials, Hyper tickets or Hyper Palico scraps: those come by campaign rank (shop/hyper.rs). A failed or
//! abandoned quest unlocks nothing. Nothing is put in the item box.
//!
//! The game's monsters are read from the quest's hunt tally. The Definitive Edition's are noted as the game counts
//! them (kill_tally): their own tally entries can't be relied on beside mhgu-sdk, which patches the same instruction.
//!
//! Each item is in one tab only, that of the lowest rank anything gives it at: an item that both Low and High Rank
//! monsters give is in LR, whichever of them unlocked it.
//!
//! An unlocked item is marked as had once ("obtained"), as if it had been in the box, so the Smithy lists what is made
//! from it.
//!
//! The hunts are kept in the save data: savedata:/shop_unlocks.bin, 'SHP1', u32 hunters, then per hunter {name 32
//! bytes (UTF-16LE, as the quest flags), highest quest rank cleared u8, 3 zero bytes, per rank Low / High / G: the
//! game's monsters 32 bytes (bit n = hunt tally entry n), the Definitive Edition's 256 bytes (bit n = monster ID n)}.

use super::{card_name, is_named, news, shop};
use crate::{hunter_key, ld8, ld16, ld32, main_, save_bytes};
use alloc::boxed::Box;
use alloc::vec::Vec;
use forge::log::prelude::*;

mod order;
mod tables;
use order::ORDER;
use tables::{DE, DROPS, SET};

/// main: the pointer to the loaded character's player data (sPlayer); the name at +0x590, 32 bytes of UTF-8, read
/// from the save with the rest
const PLAYER: u32 = 0x188_5b58;
const NAME: u32 = 0x590;
/// main: the pointer to the quest manager
const QUEST: u32 = 0x188_ad90;
/// main: the pointer to the pointer to sItem, whose bits say which items were ever had
const ITEM_MGR: u32 = 0x183_8bd0;

/// quest manager: the quest's state. Once it is over: 4 cleared, 5 failed, 6 abandoned
const STATE: u32 = 0x50;
const CLEARED: u8 = 4;
/// quest manager: the hunt tally, 137 entries of {u16 largest, u16 smallest, u16 hunts, u16 captures}, cleared by
/// the game for each quest
const TALLY: u32 = 0x110;
/// quest manager: the running quest's ID, and the byte that makes the tally count nothing when set
const RUNNING: u32 = 0xe0;
const NO_TALLY: u32 = 0x1777;
/// the game's monsters have tally entries 0..136; the Definitive Edition's monsters are numbered after them
const GAME_MONSTERS: u32 = 137;

const KEYLEN: usize = 32;
const GAME: usize = 32;
const DEX: usize = 256;
const RECLEN: usize = KEYLEN + 4 + 3 * (GAME + DEX);
const HEAD: &[u8; 4] = b"SHP1";

#[derive(Clone, PartialEq)]
struct Hunter { key: [u8; KEYLEN], rank: u8, game: [[u8; GAME]; 3], de: [[u8; DEX]; 3] }

/// the IDs the tally has been asked to count in the running quest (bit n: monster ID n), and that quest's ID
static mut KILLED: [u8; DEX] = [0; DEX];
static mut KILLED_IN: u32 = 0;

/// every hunter's hunts, read from the save data at first use
static mut HUNTERS: Vec<Box<Hunter>> = Vec::new();
static mut READ: bool = false;

fn path() -> alloc::string::String { alloc::format!("{}:/shop_unlocks.bin", forge::fs::savedata::mount_point()) }

fn hunters() -> &'static mut Vec<Box<Hunter>> {
    unsafe {
        let all = &mut *core::ptr::addr_of_mut!(HUNTERS);
        if !READ {
            READ = true;
            let mounted = forge::fs::savedata::mount();
            if let Some(b) = forge::fs::read(&path()) {
                if b.len() >= 8 && &b[0..4] == HEAD {
                    let n = u32::from_le_bytes([b[4], b[5], b[6], b[7]]) as usize;
                    for r in b[8..].chunks_exact(RECLEN).take(n) {
                        let mut h = blank(&[0; KEYLEN]);
                        h.key.copy_from_slice(&r[..KEYLEN]);
                        h.rank = r[KEYLEN].min(2);
                        let mut at = KEYLEN + 4;
                        for k in 0..3 {
                            h.game[k].copy_from_slice(&r[at..at + GAME]); at += GAME;
                            h.de[k].copy_from_slice(&r[at..at + DEX]); at += DEX;
                        }
                        all.push(h);
                    }
                }
                info!("shop unlocks read: {} hunter(s)", all.len());
            }
            if mounted { forge::fs::savedata::unmount(); }
        }
        all
    }
}

fn blank(key: &[u8; KEYLEN]) -> Box<Hunter> {
    Box::new(Hunter { key: *key, rank: 0, game: [[0; GAME]; 3], de: [[0; DEX]; 3] })
}

fn write() {
    let all = hunters();
    let mut buf = Vec::with_capacity(8 + all.len() * RECLEN);
    buf.extend_from_slice(HEAD);
    buf.extend_from_slice(&(all.len() as u32).to_le_bytes());
    for h in all.iter() {
        buf.extend_from_slice(&h.key);
        buf.extend_from_slice(&[h.rank, 0, 0, 0]);
        for k in 0..3 { buf.extend_from_slice(&h.game[k]); buf.extend_from_slice(&h.de[k]); }
    }
    unsafe { save_bytes(&path(), &buf); }
}

fn bit(set: &[u8], n: usize) -> bool { set.get(n / 8).is_some_and(|b| b >> (n % 8) & 1 != 0) }
fn set_bit(set: &mut [u8], n: usize) { if let Some(b) = set.get_mut(n / 8) { *b |= 1 << (n % 8); } }

/// the loaded character's key: the guild card's name, as the quest flags are kept
pub fn key() -> Option<[u8; KEYLEN]> {
    let mut key = [0u8; KEYLEN];
    if unsafe { hunter_key(&mut key) } { Some(key) } else { None }
}

/// a set of item IDs, one bit each
type Items = [u32; 128];
fn add(set: &mut Items, list: &[u16]) { for &id in list { if let Some(w) = set.get_mut(id as usize >> 5) { *w |= 1 << (id & 31); } } }
fn has(set: &Items, id: u16) -> bool { set.get(id as usize >> 5).is_some_and(|w| w >> (id & 31) & 1 != 0) }

/// add every item that anything gives at a rank
fn listed(set: &mut Items, rank: usize) {
    add(set, SET[rank]);
    for lists in DROPS.iter() { add(set, lists[rank]); }
    for (_, lists) in DE.iter() { add(set, lists[rank]); }
}

/// the items a rank's tab holds for a hunter (rank 0 Low, 1 High, 2 G), in the item box's order. Each item has one
/// tab, that of the lowest rank anything gives it at, and is there once anything that gives it has been done
pub fn items(key: &[u8; KEYLEN], tab: usize) -> Vec<u16> {
    let h = hunters().iter().find(|h| &h.key == key);
    let mut have = [0u32; 128];
    for rank in 0..3 {
        if rank == 0 || h.is_some_and(|h| rank <= h.rank as usize) { add(&mut have, SET[rank]); }
        if let Some(h) = h {
            // a monster hunted at a rank counts for the ranks below it too
            for (k, lists) in DROPS.iter().enumerate() { if (rank..3).any(|r| bit(&h.game[r], k)) { add(&mut have, lists[rank]); } }
            for (id, lists) in DE.iter() { if (rank..3).any(|r| bit(&h.de[r], *id as usize)) { add(&mut have, lists[rank]); } }
        }
    }
    let (mut below, mut here) = ([0u32; 128], [0u32; 128]);
    for rank in 0..tab { listed(&mut below, rank); }
    listed(&mut here, tab);
    ORDER.iter().copied().filter(|&id| has(&have, id) && has(&here, id) && !has(&below, id)).collect()
}

/// what the shop's rank tabs hold from the start
pub fn starters() -> &'static [u16] { SET[0] }

/// mark items as had (the game's own routine, which the Definitive Edition extends to its items)
pub fn mark(items: &[u16]) {
    unsafe {
        let pp = ld32(main_() + ITEM_MGR); if pp == 0 { return; }
        let mgr = ld32(pp); if mgr == 0 { return; }
        let had: extern "C" fn(u32, u32) = core::mem::transmute((main_() + 0x1943d4) as usize);
        for &id in items { had(mgr, id as u32); }
    }
}

fn mark_all(key: &[u8; KEYLEN]) {
    for rank in 0..3 { mark(&items(key, rank)); }
}

/// note a cleared quest's rank and its monsters for the hunter
fn cleared(quest: u32, key: &[u8; KEYLEN]) {
    let rank = unsafe {
        let f: extern "C" fn(u32) -> u32 = core::mem::transmute((main_() + 0x3a8d68) as usize);
        match f(quest) { 5 => 2usize, 3 => 1, _ => 0 }
    };
    // (a hunter the shop's NEW marks don't know yet: what they have before this clear is not NEW)
    if !news::met(key) { news::offer(key, &shop::ranked(key), starters()); news::store(); }
    let all = hunters();
    let at = match all.iter().position(|h| &h.key == key) {
        Some(at) => at,
        None => { all.push(blank(key)); all.len() - 1 }
    };
    let before = all[at].clone();
    let h = &mut all[at];
    h.rank = h.rank.max(rank as u8);
    for k in 0..GAME_MONSTERS {
        let e = quest + TALLY + 8 * k;
        if unsafe { ld16(e + 4) != 0 || ld16(e + 6) != 0 } { set_bit(&mut h.game[rank], k as usize); }
    }
    // (what was noted is this quest's, unless a quest ended without reaching quest_end)
    let (killed, noted_in) = unsafe { (*core::ptr::addr_of!(KILLED), KILLED_IN) };
    let now = unsafe { ld32(quest + RUNNING) };
    let mut theirs = Vec::new();
    for (id, _) in DE.iter() {
        if (now == 0 || now == noted_in) && bit(&killed, *id as usize) {
            set_bit(&mut h.de[rank], *id as usize);
            theirs.push(*id);
        }
    }
    let ours = (0..GAME_MONSTERS as usize).filter(|&k| bit(&h.game[rank], k)).count();
    let changed = *h != before;
    if changed { write(); }
    mark_all(key);
    // (error!, so it shows in the port's log)
    error!("shop unlocks: {} Rank quest cleared, {}; Definitive Edition monsters in it {:x?}, {} game monsters at this \
            rank so far", ["Low", "High", "G"][rank], if changed { "new materials" } else { "nothing new" }, theirs, ours);
}

/// 0x3e77b0(_, stream): one save slot read into the live character (item box, obtained marks, name and the rest)
#[forge::hook(offset = 0x3e77b0)]
fn character_load(a: u32, stream: u32) -> u32 {
    let r = original!(a, stream);
    let player = unsafe { ld32(main_() + PLAYER) };
    if player != 0 {
        let name: Vec<u8> = (0..32).map(|i| unsafe { ld8(player + NAME + i) }).take_while(|&c| c != 0).collect();
        let name: Vec<u16> = alloc::string::String::from_utf8_lossy(&name).encode_utf16().collect();
        if !name.is_empty() && is_named(&name) {
            // (the guild card may not be read yet: key the hunter by this name, the same one)
            let mut key = [0u8; KEYLEN];
            for (k, c) in name.iter().take(KEYLEN / 2).enumerate() { key[2 * k..2 * k + 2].copy_from_slice(&c.to_le_bytes()); }
            mark_all(&key);
        }
    }
    r
}

/// 0x3a75c8(quest, id, kind, r3, flag): the game counts a monster slain (kind 0) or captured (1) in the quest. The
/// Definitive Edition patches an instruction inside it to count its own monsters and mhgu-sdk, loading later, patches
/// the same one, so with both installed the Definitive Edition never counts them: the IDs are noted here instead.
#[forge::hook(offset = 0x3a75c8)]
fn kill_tally(quest: u32, id: u32, kind: u32, r3: u32, flag: u32) -> u32 {
    if quest != 0 && unsafe { ld8(quest + NO_TALLY) } == 0 {
        unsafe {
            let running = ld32(quest + RUNNING);
            let killed = &mut *core::ptr::addr_of_mut!(KILLED);
            if running != KILLED_IN { *killed = [0; DEX]; KILLED_IN = running; }
            set_bit(killed, (id & 0xffff) as usize);
        }
    }
    original!(quest, id, kind, r3, flag)
}

/// 0x3c6180: called once when a quest has ended, to put the quest's own items away
#[forge::hook(offset = 0x3c6180)]
fn quest_end(obj: u32) -> u32 {
    let r = original!(obj);
    let quest = unsafe { ld32(main_() + QUEST) };
    if quest != 0 && unsafe { ld8(quest + STATE) } == CLEARED && card_name().is_some_and(|n| is_named(&n)) {
        if let Some(key) = key() { cleared(quest, &key); }
    }
    // (the next quest's kills are its own)
    unsafe { KILLED = [0; DEX]; KILLED_IN = 0; }
    r
}

pub fn install(m: u32) {
    forge::install_hook!(m, character_load);
    forge::install_hook!(m, kill_tally);
    forge::install_hook!(m, quest_end);
}
