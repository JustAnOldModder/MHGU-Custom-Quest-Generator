//! Every hunter art and canteen dish. For its characters (see extras/mod.rs; the file is
//! nativeNX/unlock_character.txt) the Hunter Arts menu lists every art and the canteen lists every dish, and the
//! canteen's random drinks and skills include the entries behind its special unlock.
//!
//! The game's unlock checks are changed only while those menus and picks run. Elsewhere (unlock conditions, quest
//! results, online, the chef's new dishes) the game sees the real save, so no unlock is written to it.

use super::{card_name, is_for, wanted_name};
use crate::{ld8, ld32, main_, restricted, st8, st32};
use forge::log::prelude::*;

/// the file with the character's name, in romfs
pub const NAME_FILE: &str = "unlock_character.txt";
/// art IDs are 1..190, dishes 0..98
const ART_END: u32 = 0xbf;
const DISHES: u32 = 99;

/// main: the pointer to the loaded character's save data (sUserInfo)
const USER_INFO: u32 = 0x189_7f78;
/// save data: unlocked arts, seen arts, seen arts of the second art screen (6 words each)
const ARTS_OWNED: u32 = 0xd24;
const ARTS_SEEN: [u32; 2] = [0xd3c, 0xd54];
/// save data: the byte whose bit 4 lets the canteen pick its special drinks and skills (read by 0x5232cc)
const SPECIAL_BYTE: u32 = 0x95a;
const SPECIAL_BIT: u8 = 0x10;

/// how many menu functions of the named character we are inside
static mut ARTS: u32 = 0;
static mut CANTEEN: u32 = 0;

fn save_data() -> u32 { unsafe { ld32(main_() + USER_INFO) } }

/// whether the loaded character is the one named in the file or in the Restricted Mode list; logged when the answer changes
fn named() -> bool {
    static mut LAST: Option<(alloc::vec::Vec<u16>, alloc::vec::Vec<u16>)> = None;
    let Some(hunter) = card_name() else { return false; };
    let wanted = wanted_name(NAME_FILE);
    let on = is_for(&hunter, &wanted);
    unsafe {
        if LAST.as_ref().is_none_or(|(h, w)| *h != hunter || *w != wanted) {
            info!("unlock all: character '{}', name file '{}': {}", alloc::string::String::from_utf16_lossy(&hunter),
                  alloc::string::String::from_utf16_lossy(&wanted), if on { "unlocked" } else { "as saved" });
            LAST = Some((hunter, wanted));
        }
    }
    on
}

// --- Hunter arts ---------------------------------------------------------------------------------------------

/// is the art unlocked? 0x524040(save, art)
#[forge::hook(offset = 0x524040)]
fn art_unlocked(save: u32, art: u32) -> u32 {
    if unsafe { ARTS } > 0 && art >= 1 && art < ART_END { return 1; }
    original!(save, art)
}

/// the art menu's list builder 0x54aae4(list, own weapon only)
#[forge::hook(offset = 0x54aae4)]
fn art_list(list: u32, weapon_only: u32) -> u32 {
    let on = named() as u32;
    unsafe { ARTS += on; }
    let r = original!(list, weapon_only);
    unsafe { ARTS -= on; }
    r
}

/// the art menu's tab switch 0x54a57c(menu): counts the arts for its scroll bar
#[forge::hook(offset = 0x54a57c)]
fn art_tab(menu: u32) -> u32 {
    let on = named() as u32;
    unsafe { ARTS += on; }
    let r = original!(menu);
    unsafe { ARTS -= on; }
    r
}

/// the art menu's setup 0x548b7c(menu, a1, a2, a3): counts the arts too
#[forge::hook(offset = 0x548b7c)]
fn art_setup(menu: u32, a1: u32, a2: u32, a3: u32) -> u32 {
    let on = named() as u32;
    unsafe { ARTS += on; }
    let r = original!(menu, a1, a2, a3);
    unsafe { ARTS -= on; }
    r
}

/// The art menu marks the arts it showed as seen (it decides the NEW mark). Arts the character has not unlocked
/// keep no mark, so they still show as NEW when unlocked for real.
fn unmark_locked_arts() {
    let save = save_data();
    if save == 0 || !named() { return; }
    for i in 0..6u32 {
        unsafe {
            let owned = ld32(save + ARTS_OWNED + 4 * i);
            for seen in ARTS_SEEN {
                let a = save + seen + 4 * i;
                st32(a, ld32(a) & owned);
            }
        }
    }
}

/// the art menu's two destructors, 0x548a08 and 0x548ab0 (deleting)
#[forge::hook(offset = 0x548a08)]
fn art_close(menu: u32) -> u32 {
    let r = original!(menu);
    unmark_locked_arts();
    r
}

#[forge::hook(offset = 0x548ab0)]
fn art_delete(menu: u32) -> u32 {
    let r = original!(menu);
    unmark_locked_arts();
    r
}

// --- Canteen -------------------------------------------------------------------------------------------------

/// is the dish on the menu? 0x1a6340(kitchen, dish)
#[forge::hook(offset = 0x1a6340)]
fn dish_open(kitchen: u32, dish: u32) -> u32 {
    if unsafe { CANTEEN } > 0 && dish < DISHES { return 1; }
    original!(kitchen, dish)
}

/// the canteen's menu 0x730e04(screen): builds the dish list
#[forge::hook(offset = 0x730e04)]
fn canteen_menu(screen: u32) -> u32 {
    let on = named() as u32;
    unsafe { CANTEEN += on; }
    let r = original!(screen);
    unsafe { CANTEEN -= on; }
    r
}

/// the canteen's skill tabs 0x735e6c(screen): builds the list again for a tab
#[forge::hook(offset = 0x735e6c)]
fn canteen_tab(screen: u32) -> u32 {
    let on = named() as u32;
    unsafe { CANTEEN += on; }
    let r = original!(screen);
    unsafe { CANTEEN -= on; }
    r
}

/// set the special bit for one random pick; returns what was there
fn special_on() -> Option<(u32, u8)> {
    let save = save_data();
    if save == 0 || !named() { return None; }
    unsafe {
        let a = save + SPECIAL_BYTE;
        let old = ld8(a);
        st8(a, old | SPECIAL_BIT);
        Some((a, old))
    }
}

fn special_off(was: Option<(u32, u8)>) {
    if let Some((a, old)) = was { unsafe { st8(a, ld8(a) & !SPECIAL_BIT | old & SPECIAL_BIT) } }
}

/// the canteen's random skill pick 0x1a680c(kitchen)
#[forge::hook(offset = 0x1a680c)]
fn skill_pick(kitchen: u32) -> u32 {
    let was = special_on();
    let r = original!(kitchen);
    special_off(was);
    r
}

/// the canteen's random drink pick 0x1a68b4(kitchen)
#[forge::hook(offset = 0x1a68b4)]
fn drink_pick(kitchen: u32) -> u32 {
    let was = special_on();
    let r = original!(kitchen);
    special_off(was);
    r
}

pub fn install(m: u32) {
    forge::install_hook!(m, art_unlocked);
    forge::install_hook!(m, art_list);
    forge::install_hook!(m, art_tab);
    forge::install_hook!(m, art_setup);
    forge::install_hook!(m, art_close);
    forge::install_hook!(m, art_delete);
    forge::install_hook!(m, dish_open);
    forge::install_hook!(m, canteen_menu);
    forge::install_hook!(m, canteen_tab);
    forge::install_hook!(m, skill_pick);
    forge::install_hook!(m, drink_pick);
    info!("unlock all: hunter arts and canteen for '{}' and {} restricted character(s)",
          alloc::string::String::from_utf16_lossy(&wanted_name(NAME_FILE)), restricted::count());
}
