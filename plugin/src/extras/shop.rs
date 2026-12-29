//! The item shop of a named character (see extras/mod.rs): its buy list (village market and the Hub's Guild Store)
//! sells everything at twice what it sells for, and has tabs, switched with L and R:
//! - Basic: every consumable, ammo, coating, combining material and armor sphere;
//! - LR, HR, GR: the materials the character's hunts have unlocked, each in one tab only (unlocks.rs), and in HR and
//!   GR also the Hyper materials of each rank the campaign has reached (HR6 and HR7; G2, G3 and G4: shop/campaign.rs,
//!   shop/hyper.rs).
//! A tab with nothing in it yet is left out. The help box at the bottom names the tabs and the open one (where the game
//! has nothing to warn about for the chosen row).
//! What the hunter has unlocked shows as NEW until the cursor goes over it (news.rs).
//!
//! The game's list holds 256 entries. This keeps the whole list itself and, each time the rows are drawn, puts only
//! the page on screen into the game's list.
//! Only the open shop screen is changed: the game's stock tables and the Sell tab stay as they are, and an item's
//! buying price is changed only while the game reads it for this shop.

use super::{card_name, is_named, news, unlocks};
use crate::{ld8, ld16, ld32, main_, restricted, st16, st32};
use alloc::string::String;
use alloc::vec::Vec;
use forge::log::prelude::*;

mod campaign;
mod hyper;
mod items;
use items::ITEMS;

/// main: the pointer to the pointer to sItem, which holds the item data
const ITEM_MGR: u32 = 0x183_8bd0;
/// item record (from the item data): what the item sells for, and what a shop charges for it
const SELL: u32 = 0x1c;
const BUY: u32 = 0x20;
/// main: the pointer to the pad manager's pointer; its +0x6bfc holds the newly pressed buttons
const PAD: u32 = 0x183_931c;
const L: u32 = 0x100;
const R: u32 = 0x200;

/// shop screen: the buy list's step (1: the list is up), the list's item IDs and each item's entry number in the
/// shop's stock table (256 of each), the loaded stock table, and the list's cursor
const STEP: u32 = 5;
const LISTING: u8 = 1;
/// shop screen: the rows on the page, 12 bytes each, the row's status at +2; the cursor's row on the page
const ROW_STATUS: u32 = 0x4b2;
const C_ROW: u32 = CURSOR + 0xd;
/// shop screen: the item being bought
const CHOSEN: u32 = 0xa6;
const LIST: u32 = 0xae;
const ENTRY: u32 = 0x2ae;
const TABLE: u32 = 0x98;
const CURSOR: u32 = 0x3c;
/// shop screen: the item of each row on the page, 12 bytes each
const ROW_ITEM: u32 = 0x4b4;
/// the list's cursor: rows on a page, page, number of entries
const C_ROWS: u32 = CURSOR + 0xe;
const C_PAGE: u32 = CURSOR + 0x10;
const C_COUNT: u32 = CURSOR + 0x14;
const ROWS_PER_PAGE: u32 = 8;
/// entry numbers no stock table reaches, for our rows: the game keeps NEW marks by entry number, and is told which of
/// ours are NEW (shop_new); what it then clears under the cursor is a bit nothing sets
const NO_ENTRY: u16 = 255;
const NEW_ENTRY: u16 = 254;

const TABS: [&str; 4] = ["Basic", "LR", "HR", "GR"];
/// the message number our help box text has (the campaign screens use 0x7f00 and 0x7f02)
const HELP_TABS: u32 = 0x7f10;

/// whether the open shop belongs to a named character; set each time its list is built
static mut OURS: bool = false;
/// the open tab's whole list, and the shop screen showing it (0: none)
static mut SHELF: Vec<u16> = Vec::new();
static mut SCREEN: u32 = 0;
/// the open tab (kept until another is chosen), the tabs that hold anything (bit n: TABS[n])
static mut TAB: usize = 0;
static mut OPEN: u8 = 1;
/// the help box's text
static mut HELP: [u8; 64] = [0; 64];
/// set while the game draws our rows
static mut DRAWING: bool = false;

/// whether the loaded character gets this shop; logged when the answer changes
fn named() -> bool {
    static mut LAST: Option<Vec<u16>> = None;
    let Some(hunter) = card_name() else { return false; };
    let on = is_named(&hunter);
    unsafe {
        if LAST.as_ref() != Some(&hunter) {
            error!("item shop: character '{}': {}", String::from_utf16_lossy(&hunter),
                   if on { "tabbed shop" } else { "normal shop" });
            LAST = Some(hunter);
        }
    }
    on
}

/// start the cursor over our list and draw its first page, as the list builder does with its own
fn show_list(screen: u32) {
    unsafe {
        let start: extern "C" fn(u32, u32, u32, u32) = core::mem::transmute((main_() + 0x54edec) as usize);
        let count: extern "C" fn(u32, u32, u32) = core::mem::transmute((main_() + 0x54ee34) as usize);
        let rows: extern "C" fn(u32) = core::mem::transmute((main_() + 0x72f67c) as usize);
        start(screen + CURSOR, ROWS_PER_PAGE, 1, 0);
        count(screen + CURSOR, (*core::ptr::addr_of!(SHELF)).len() as u32, 3);
        rows(screen);
    }
}

/// what a tab holds for the loaded character now
fn contents(key: Option<&[u8; 32]>, tab: usize) -> Vec<u16> {
    if tab == 0 { return ITEMS.to_vec(); }
    let mut list = key.map_or_else(Vec::new, |k| unlocks::items(k, tab - 1));
    list.retain(|id| !ITEMS.contains(id));
    for &(rank, items) in hyper::TIERS.iter() {
        // (the campaign's HR ranks are 0..6, its G ranks from 7 on)
        if tab == (if rank < 7 { 2 } else { 3 }) && campaign::reached(rank) {
            for &id in items { if !list.contains(&id) { list.push(id); } }
        }
    }
    list
}

/// what the rank tabs (LR, HR, GR) hold for a hunter now
pub fn ranked(key: &[u8; 32]) -> [Vec<u16>; 3] { core::array::from_fn(|tab| contents(Some(key), tab + 1)) }

/// fill the shelf with the open tab, and see which tabs hold anything
fn stock() {
    static mut LAST: [usize; 4] = [usize::MAX; 4];
    let key = unlocks::key();
    let lists: [Vec<u16>; 4] = core::array::from_fn(|tab| contents(key.as_ref(), tab));
    let sizes: [usize; 4] = core::array::from_fn(|tab| lists[tab].len());
    // what the rank tabs sell counts as had, so the Smithy lists what is made from it
    for list in &lists[1..] { unlocks::mark(list); }
    if let Some(key) = &key {
        news::offer(key, &lists[1..], unlocks::starters());
        news::store();
    }
    unsafe {
        OPEN = (0..4).fold(0, |open, tab| open | ((sizes[tab] > 0) as u8) << tab);
        if OPEN >> TAB & 1 == 0 { TAB = 0; }
        let shelf = &mut *core::ptr::addr_of_mut!(SHELF);
        shelf.clear();
        shelf.extend_from_slice(&lists[TAB]);
        if LAST != sizes {
            LAST = sizes;
            error!("item shop: Basic {}, LR {}, HR {}, GR {} items, {} NEW{}", sizes[0], sizes[1], sizes[2], sizes[3],
                   key.map_or(0, |k| news::count(&k)),
                   if campaign::found() { "" } else { " (no campaign found: no Hyper materials)" });
        }
    }
}

/// put the tabs' names in the help box, the open one in brackets
fn show_help() {
    unsafe {
        let mut text = String::from("L / R: change tab\r\n");
        for (tab, name) in TABS.iter().enumerate() {
            if OPEN >> tab & 1 == 0 { continue; }
            if tab == TAB { text.push('['); text.push_str(name); text.push(']'); } else { text.push_str(name); }
            text.push_str("    ");
        }
        // (the game keeps the pointer: the text is written in place)
        let help = &mut *core::ptr::addr_of_mut!(HELP);
        let text = text.trim_end().as_bytes();
        let n = text.len().min(help.len() - 1);
        help[..n].copy_from_slice(&text[..n]);
        help[n..].fill(0);
        let show: extern "C" fn(u32, u32, u32, u32, u32, u32) -> u32 = core::mem::transmute((main_() + 0x65e5bc) as usize);
        show(4, 1, 0xf, HELP_TABS, 0, 0);
    }
}

pub fn help_text(index: u32) -> Option<&'static [u8]> {
    if index != HELP_TABS { return None; }
    let help = unsafe { &*core::ptr::addr_of!(HELP) };
    if help[0] != 0 { Some(&help[..]) } else { None }
}

/// L or R: open the next tab that holds anything; false when there is no other
fn switch(screen: u32, forward: bool) -> bool {
    let (open, now) = unsafe { (OPEN, TAB) };
    let mut tab = now;
    loop {
        tab = (tab + if forward { 1 } else { 3 }) % 4;
        if tab == now { return false; }
        if open >> tab & 1 != 0 { break; }
    }
    unsafe {
        TAB = tab;
        stock();
        show_list(screen);
        let details: extern "C" fn(u32) = core::mem::transmute((main_() + 0x72f13c) as usize);
        details(screen);
        // (whatever the new tab's first row would have the game say: the tab just opened is named)
        show_help();
        let sound: extern "C" fn(u32, u32) -> u32 = core::mem::transmute((main_() + 0x54f260) as usize);
        sound(0, 6);
    }
    true
}

/// whether a stock entry is NEW, 0x5247c8(save, shop, entry): asked by the row drawer alone
#[forge::hook(offset = 0x5247c8)]
fn shop_new(save: u32, shop: u32, entry: u32) -> u32 {
    if unsafe { DRAWING } { return (entry == NEW_ENTRY as u32) as u32; }
    original!(save, shop, entry)
}

/// the item under the cursor is no longer NEW
fn look(screen: u32) {
    let (row, item) = unsafe {
        let row = ld8(screen + C_ROW) as u32;
        if row >= ROWS_PER_PAGE { return; }
        (row, ld16(screen + ROW_ITEM + 12 * row))
    };
    if item == 0 || unsafe { ld16(screen + LIST + 2 * row) } != item { return; }
    if let Some(key) = unlocks::key() { news::looked(&key, item); }
}

/// the buy screen's frame 0x72e294(screen): L and R change the tab while the list is up
#[forge::hook(offset = 0x72e294)]
fn shop_update(screen: u32) -> u32 {
    if unsafe { SCREEN == screen && OURS && ld8(screen + STEP) == LISTING } {
        let keys = unsafe {
            let pp = ld32(main_() + PAD);
            let pad = if pp == 0 { 0 } else { ld32(pp) };
            if pad == 0 { 0 } else { ld32(pad + 0x6bfc) }
        };
        if keys & (L | R) != 0 && switch(screen, keys & R != 0) { return 0; }
    }
    let r = original!(screen);
    if unsafe { SCREEN == screen && OURS } {
        if unsafe { ld8(screen + STEP) } == LISTING { look(screen); }
        // (2: the player left the list)
        if r == 2 { news::store(); }
    }
    r
}

/// the buy list's builder 0x72ef60(screen): run when the list opens and again after each purchase
#[forge::hook(offset = 0x72ef60)]
fn shop_list(screen: u32) -> u32 {
    let ours = named();
    unsafe { OURS = ours; SCREEN = 0; }
    let r = original!(screen);
    if !ours || unsafe { ld32(screen + TABLE) } == 0 { return r; }
    stock();
    for i in 0..256u32 {
        unsafe { st16(screen + LIST + 2 * i, 0); st16(screen + ENTRY + 2 * i, 0); }
    }
    unsafe { SCREEN = screen; }
    show_list(screen);
    1
}

/// the row drawer 0x72f67c(screen) reads the list from the cursor's page on: for our list, give it the eight entries of
/// that page as page 1 of a list of its own, then put the cursor's page and count back
#[forge::hook(offset = 0x72f67c)]
fn shop_rows(screen: u32) -> u32 {
    if unsafe { SCREEN } != screen { return original!(screen); }
    let shelf = unsafe { &*core::ptr::addr_of!(SHELF) };
    unsafe {
        let (page, count, rows) = (ld16(screen + C_PAGE), ld16(screen + C_COUNT), ld8(screen + C_ROWS) as u32);
        let first = page as u32 * rows;
        let key = unlocks::key();
        for k in 0..ROWS_PER_PAGE {
            let item = shelf.get((first + k) as usize).copied().unwrap_or(0);
            let new = item != 0 && key.is_some_and(|key| news::is_new(&key, item));
            st16(screen + LIST + 2 * k, item);
            st16(screen + ENTRY + 2 * k, if new { NEW_ENTRY } else { NO_ENTRY });
        }
        st16(screen + C_PAGE, 0);
        st16(screen + C_COUNT, (shelf.len() as u32).saturating_sub(first).min(ROWS_PER_PAGE) as u16);
        DRAWING = true;
        let r = original!(screen);
        DRAWING = false;
        st16(screen + C_PAGE, page);
        st16(screen + C_COUNT, count);
        // the row drawer ends by putting its guidance for the chosen row in the help box: name the tabs there instead,
        // unless that row has something to say (no room in the box) or another step of the screen is talking
        let row = ld8(screen + C_ROW) as u32;
        if ld8(screen + STEP) <= LISTING && ld16(screen + ROW_STATUS + 12 * row) == 0 { show_help(); }
        r
    }
}

/// run one of the game's shop routines with an item priced at twice what it sells for: its record holds that as the
/// buying price for the length of the call, so the game itself shows, checks and charges it (halved when it has a sale
/// on, and never under 1z, which is what items that sell for nothing cost)
fn at_our_price<T>(item: u32, call: impl FnOnce() -> T) -> T {
    if !unsafe { OURS } { return call(); }
    unsafe {
        let pp = ld32(main_() + ITEM_MGR);
        let mgr = if pp == 0 { 0 } else { ld32(pp) };
        if mgr == 0 { return call(); }
        let find: extern "C" fn(u32, u32) -> u32 = core::mem::transmute((main_() + 0x194228) as usize);
        let record = find(mgr, item);
        if record == 0 { return call(); }
        let buy = ld32(record + BUY);
        st32(record + BUY, ld32(record + SELL).saturating_mul(2));
        let r = call();
        st32(record + BUY, buy);
        r
    }
}

/// the price of a row: 0x72fa18(screen, item, surcharge, marks)
#[forge::hook(offset = 0x72fa18)]
fn shop_price(screen: u32, item: u32, surcharge: u32, marks: u32) -> u32 {
    at_our_price(item, || original!(screen, item, surcharge, marks))
}

/// the status of a row for a quantity, 0x72fb04(screen, item, quantity): whether the hunter can pay is part of it
#[forge::hook(offset = 0x72fb04)]
fn shop_status(screen: u32, item: u32, quantity: u32) -> u32 {
    at_our_price(item, || original!(screen, item, quantity))
}

/// the purchase 0x72f888(screen) of the item at screen+0xa6
#[forge::hook(offset = 0x72f888)]
fn shop_buy(screen: u32) -> u32 {
    let item = unsafe { ld16(screen + CHOSEN) } as u32;
    at_our_price(item, || original!(screen))
}

pub fn install(m: u32) {
    forge::install_hook!(m, shop_new);
    forge::install_hook!(m, shop_list);
    forge::install_hook!(m, shop_rows);
    forge::install_hook!(m, shop_price);
    forge::install_hook!(m, shop_status);
    forge::install_hook!(m, shop_buy);
    forge::install_hook!(m, shop_update);
    error!("item shop: Basic, LR, HR and GR tabs for {} restricted character(s) and the name files' characters",
           restricted::count());
}
