//! Recent and Favorite quests. The Favorites & Recents mod only lets a quest be picked (and only then shows its name)
//! when the quest is on one of the game's quest tabs. Ours are served by hooks on the list getters, which that mod's
//! own, earlier hooks go round. So ours are also written into a list of the game's own: one more list after the
//! game's 18, shown on tab 0 in the Hubs, a tab no screen asks for.
//!
//! Each board pass allocates the lists anew, without room for one more, so right after it they move to a bigger block
//! from the same allocator (which the game frees as its own at the next pass). No game code is patched: without
//! Definitive Edition, MHGURecomp ignores a code patch in that pass.
use forge::log::prelude::*;
use forge::patch::Patch;

use crate::{campaign, ld32, ld8, main_, restricted, st16, st32, BOARD, COUNT};

/// the board pass 0x3ba8fc allocates the lists with `movw r1, #size` (18 lists: of 99 IDs in the game, of 255 with
/// Definitive Edition)
const SIZE_AT: u32 = 0x3ba988;
/// its allocator: [[main + HEAP] + 0x7c], with alloc at vtable + 0x20 and free at vtable + 0x34
const HEAP: u32 = 0x183_944c;
/// which list each tab shows: 24 signed bytes (-1: none) per kind of town; rows 1 and 2 are the starter Hub and the Pub
const TABS: u32 = 0x175_3ff4;
const HUB_ROWS: [u32; 2] = [1, 2];
/// our list's number, after the game's 0..17, and how many quests it holds
const LIST: u8 = 18;
const ROOM: u32 = 512;

static mut STRIDE: u32 = 0;
/// the size of the list block (ours included)
static mut SIZE: u32 = 0x47b8;
/// the board manager whose lists have our room (0: none)
static mut MGR: u32 = 0;
/// tab 0 of the two Hubs showing our list: on only while the lists have the room for it
static mut TAB0: [Option<Patch>; 2] = [None, None];

fn movw_r1(word: u32) -> Option<u32> {
    (word & 0xfff0_f000 == 0xe300_1000).then_some(((word >> 4) & 0xf000) | (word & 0xfff))
}

pub fn install() {
    unsafe {
        let m = main_();
        let size = movw_r1(ld32(m + SIZE_AT)).unwrap_or(0);
        let rows = HUB_ROWS.map(|r| m + TABS + 24 * r);
        if size == 0 || size % (18 * 4) != 0 || rows.iter().any(|&r| ld8(r) != 0xff) {
            error!("recent quests: the game's quest lists are not as expected, so ours stay unpickable there");
            return;
        }
        TAB0 = rows.map(|r| Some(Patch::new(r, &[LIST], false)));
        STRIDE = size / 18;
        SIZE = size + ROOM * 4;
    }
}

unsafe fn show(on: bool) {
    unsafe {
        for tab in (*core::ptr::addr_of_mut!(TAB0)).iter_mut().flatten() {
            if on { tab.enable() } else { tab.disable() }
        }
    }
}

/// whether this list is one of the board manager's own (not one another mod put in its place)
pub unsafe fn games_list(mgr: u32, list: u32) -> bool {
    unsafe {
        if list == 0 || mgr == 0 { return false; }
        let lists = ld32(mgr + 0x34);
        lists != 0 && list.wrapping_sub(lists) < SIZE
    }
}

/// before a board pass: the tabs as the game has them (the pass files its quests by tab)
pub unsafe fn before_pass() {
    unsafe {
        MGR = 0;
        show(false);
    }
}

/// after a board pass: its new lists moved to a block with our room, then ours in it
pub unsafe fn board_pass(mgr: u32) {
    unsafe {
        if STRIDE == 0 || !grow(mgr) { return; }
        MGR = mgr;
        show(true);
        fill();
    }
}

unsafe fn grow(mgr: u32) -> bool {
    unsafe {
        let old = ld32(mgr + 0x34);
        if old == 0 { return false; }
        let heap = ld32(ld32(main_() + HEAP) + 0x7c);
        let calls = ld32(heap);
        let alloc: extern "C" fn(u32, u32, u32, u32) -> u32 = core::mem::transmute(ld32(calls + 0x20) as usize);
        let free: extern "C" fn(u32, u32) = core::mem::transmute(ld32(calls + 0x34) as usize);
        // (the pass names its block after the manager's class: its vtable + 0x14 says which)
        let class: extern "C" fn(u32) -> u32 = core::mem::transmute(ld32(ld32(mgr) + 0x14) as usize);
        let new = alloc(heap, SIZE, 0x10, ld32(class(mgr) + 0x1c));
        if new == 0 { return false; }
        let used = 18 * STRIDE;
        core::ptr::copy_nonoverlapping(old as usize as *const u8, new as usize as *mut u8, used as usize);
        core::ptr::write_bytes((new + used) as usize as *mut u8, 0, (SIZE - used) as usize);
        st32(mgr + 0x34, new);
        free(heap, old);
        true
    }
}

/// write our list again: the quests on our boards and the campaign quests the hunter may choose now
pub unsafe fn fill() {
    unsafe {
        if STRIDE == 0 || MGR == 0 { return; }
        let lists = ld32(MGR + 0x34);
        if lists == 0 { return; }
        let list = lists + LIST as u32 * STRIDE;
        let mut n = 0u32;
        let mut put = |id: u32| {
            if n < ROOM {
                st32(list + 4 * n, id);
                n += 1;
            }
        };
        if !restricted::on() {
            for b in 0..3 {
                for k in 0..COUNT[b] as usize { put(BOARD[b][k]); }
            }
        }
        campaign::each_open(&mut put);
        st16(MGR + 0x38, n as u16); // tab 0's count
    }
}
