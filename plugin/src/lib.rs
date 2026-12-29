//! Custom Quest (plugin build 61, campaign quests of their own): a "Custom Quest" tab after Event in each Hub rank (Low, High, G).
//! Tabs: the Hub's unused star codes 7 / 8 / 9 (tab IDs 8 / 9 / 10, no board in the Hub's row) get boards of our own.
//! Quests: event IDs 1090000..1090199 (Low / High), 1080000..1080199, 1070000..1070199, 1060000..1060099 (G),
//! 1020100..1020199 (Arena quests, any rank), appended to the game's quest list at fixed indexes (2048 + slot) so
//! their cleared bits never move. Campaign quests have IDs of their own (cquest.rs). See Plugin.md.
#![no_std]
#![allow(static_mut_refs)]
extern crate alloc;
use forge::log::prelude::*;

mod campaign;
mod cquest;
mod extras;
mod recents;
mod restricted;
use campaign::{counter_draw, counter_menu, counter_state};
use cquest::quest_lookup;

unsafe fn ld32(a: u32) -> u32 { unsafe { core::ptr::read_volatile(a as usize as *const u32) } }
unsafe fn ld8(a: u32) -> u8 { unsafe { core::ptr::read_volatile(a as usize as *const u8) } }
unsafe fn st16(a: u32, v: u16) { unsafe { core::ptr::write_volatile(a as usize as *mut u16, v) } }
unsafe fn st8(a: u32, v: u8) { unsafe { core::ptr::write_volatile(a as usize as *mut u8, v) } }
unsafe fn st32(a: u32, v: u32) { unsafe { core::ptr::write_volatile(a as usize as *mut u32, v) } }
fn main_() -> u32 { forge::mem::text_addr() }

const QG_BASE: u32 = 2048;
const QG_SLOTS: u32 = 800;
/// slots 700..799: Arena quests (fixed loadouts)
const ARENA_SLOT: u32 = 700;
const QG_PLACEHOLDER: u32 = 1111010;
const BOARD_LEN: usize = 255;

static mut BOARD: [[u32; BOARD_LEN]; 3] = [[0; BOARD_LEN]; 3];
static mut COUNT: [u16; 3] = [0; 3];
static mut LOGS: u32 = 0;
static mut LAST_ROW: u32 = 0xffff_ffff;

/// our IDs: slots 0..199 Low and High Rank, 200..699 G Rank. Event quest IDs ((id / 1000000) % 10 == 1) make the
/// game load the quest from an image (main 0x3aae8 -> 0x3ae90) and send that image to the other players online, so
/// only the host needs the quest. Their other digits matter: 1 1xxxxx is a Prowler event quest, 10 2xxxx a challenge,
/// (id / 100) % 100 picks a guild card counter (and 2 an icon of the event list), so ours are hunter quests of the
/// form 10D 0 0|1 NN with D 6..9: Low / High Rank 1090000 + s, G Rank 1080000.., 1070000.., 1060000... (Earlier
/// versions' Hub IDs, 10800.. and 11500.., are moved to these by the maker; the plugin no longer takes them.)
/// Arena quests: 10 2 01 NN, a hunter challenge (Arena) event quest, (id / 100) % 100 = 1 as for 10901NN; the game's
/// own challenge quests are 1020001..1020030
fn ev_id(s: u32) -> u32 {
    if s >= ARENA_SLOT { return 1_020_100 + s - ARENA_SLOT; }
    if s < 200 { return 1_090_000 + s; }
    let g = s - 200;
    1_080_000 - (g / 200) * 10_000 + g % 200
}
fn ev_slot(id: u32) -> Option<u32> {
    match id {
        1_090_000..=1_090_199 => Some(id - 1_090_000),
        1_080_000..=1_080_199 => Some(200 + id - 1_080_000),
        1_070_000..=1_070_199 => Some(400 + id - 1_070_000),
        1_060_000..=1_060_099 => Some(600 + id - 1_060_000),
        1_020_100..=1_020_199 => Some(ARENA_SLOT + id - 1_020_100),
        _ => None,
    }
}
fn ours(id: u32) -> bool { ev_slot(id).is_some() }
/// a custom quest's ID or a campaign quest's
fn any(id: u32) -> bool { ours(id) || cquest::is(id) }
fn arena(id: u32) -> bool { (1_020_100..=1_020_199).contains(&id) || cquest::arena(id) }
fn event(id: u32) -> bool { id >= 1_000_000 }
fn slot(id: u32) -> u32 { ev_slot(id).unwrap_or(0) }
/// the ID of the quest installed in each slot (0: none)
static mut SLOT_ID: [u32; QG_SLOTS as usize] = [0; QG_SLOTS as usize];
/// the ID in a slot (slot() backwards)
fn slot_id(s: u32) -> u32 { let v = unsafe { SLOT_ID[s as usize] }; if v != 0 { v } else { ev_id(s) } }

/// which of our IDs have a quest file in the romfs (loc/arc/quest/q%07d.arc), found once at start
static mut INSTALLED: [u8; ((QG_SLOTS as usize) + 7) / 8] = [0; ((QG_SLOTS as usize) + 7) / 8];
fn installed(id: u32) -> bool {
    ours(id) && unsafe { let s = slot(id) as usize; INSTALLED[s >> 3] >> (s & 7) & 1 != 0 && SLOT_ID[s] == id }
}
/// a custom quest or a campaign quest whose files are there
fn have(id: u32) -> bool { installed(id) || cquest::installed(id) }

/// each installed quest's serial: the maker gives every new quest a random one (loc/arc/quest/q%07d.cqid, 'CQID' +
/// u32) and keeps it when the quest is edited; quests without one have 0. A slot whose quest has another serial than
/// the one its clear and NEW flags were kept with is a new quest there: its flags start over.
static mut SERIAL: [u32; QG_SLOTS as usize] = [0; QG_SLOTS as usize];
/// G Rank quests (the quest list entry's last byte): slots 200..699, and Arena quests whose questData says G (+0x13 5)
static mut GRANK: [u8; ((QG_SLOTS as usize) + 7) / 8] = [0; ((QG_SLOTS as usize) + 7) / 8];
fn grank(s: u32) -> bool { (200..ARENA_SLOT).contains(&s) || unsafe { GRANK[(s >> 3) as usize] >> (s & 7) & 1 != 0 } }

fn find_installed() {
    let root = forge::fs::romfs::mount_point();
    let mut n = 0; let mut ns = 0; let mut list = alloc::string::String::new();
    for s in 0..QG_SLOTS {
        let id = ev_id(s);
        if cquest::is(id) { continue; } // (a campaign's quest in a slot kept for campaigns: cquest.rs)
        if forge::fs::file_exists(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.arc", root, id)) {
            // the preload asks for each installed quest's loose questData and never finishes on a missing one
            if !forge::fs::file_exists(&alloc::format!("{}:/nativeNX/loc/quest/questData/questData_{:07}.ext", root, id)) {
                error!("quest {} skipped: its loose questData file is missing (open Custom Quest Maker to restore it)", id);
                continue;
            }
            unsafe { INSTALLED[(s >> 3) as usize] |= 1 << (s & 7); SLOT_ID[s as usize] = id; }
            n += 1;
            if n <= 60 { list.push_str(&alloc::format!(" {}", id)); }
            if let Some(b) = forge::fs::read(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.cqid", root, id)) {
                if b.len() >= 8 && &b[0..4] == b"CQID" { unsafe { SERIAL[s as usize] = u32::from_le_bytes([b[4], b[5], b[6], b[7]]); } }
            }
            if forge::fs::file_exists(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.sur", root, id)) {
                unsafe { SURPRISE[(s >> 3) as usize] |= 1 << (s & 7); }
                ns += 1;
            }
            if s >= ARENA_SLOT {
                if let Some(q) = forge::fs::read(&alloc::format!("{}:/nativeNX/loc/quest/questData/questData_{:07}.ext", root, id)) {
                    if q.len() > 0x13 && q[0x13] == 5 { unsafe { GRANK[(s >> 3) as usize] |= 1 << (s & 7); } }
                }
            }
        }
    }
    info!("custom quests installed: {}{}{}", n, if n > 0 { ":" } else { "" }, list);
    if ns > 0 { info!("surprise quests (hidden online): {}", ns); }
}

fn logok() -> bool { unsafe { LOGS += 1; LOGS <= 200 } }

/// the counter mode byte [[main+0x1838bb4]] + 0x4c (= the town): 0 = the starter Hub (tab row 1), 7 = the Pub
/// (G Rank Hub, row 2), 1..6 = the villages (row 0, where tabs 8..10 are the Village ★8-10). In both Hubs tabs 8..10
/// have no board of the game's
unsafe fn hub() -> bool {
    unsafe {
        let p = ld32(main_() + 0x183_8bb4);
        if p == 0 { return false; }
        let q = ld32(p);
        q != 0 && matches!(ld8(q + 0x4c) as i8, 0 | 7)
    }
}

/// board builder pass 0x3ba8fc(boards): our boards start empty, as the game's do
#[forge::hook(offset = 0x3ba8fc)]
fn board_build(boards: u32) -> u32 {
    unsafe { COUNT = [0; 3]; recents::before_pass(); }
    let r = original!(boards);
    unsafe {
        recents::board_pass(boards);
        if logok() { info!("board pass: ours low {} high {} G {}", COUNT[0], COUNT[1], COUNT[2]); }
    }
    r
}

/// board_put 0x3bb318(boards, id, star, record): our quests go on our boards, by their questData star
#[forge::hook(offset = 0x3bb318)]
fn board_put(boards: u32, id: u32, star: u32, record: u32) -> u32 {
    if cquest::is(id) { return 0; }
    if !ours(id) { return original!(boards, id, star, record); }
    // a campaign's quests are listed in the campaign only
    if campaign::has_quest(id) { return 0; }
    let s = star as u16 as i16 as i32;
    let b = if s >= 11 { 2 } else if s >= 4 { 1 } else { 0 };
    unsafe {
        let n = COUNT[b] as usize;
        if !BOARD[b][..n].contains(&id) && n < BOARD_LEN {
            BOARD[b][n] = id;
            COUNT[b] += 1;
            if logok() { info!("quest {} (star {}) on the custom board {}", id, s, b); }
        }
    }
    0
}

/// list getter 0x3bc96c(mgr, tab) -> u32 quest IDs: tabs 8..10 in the Hub are ours
#[forge::hook(offset = 0x3bc96c)]
fn qlist(mgr: u32, tab: u32) -> u32 {
    unsafe {
        if let Some((ids, _)) = campaign::list(tab) { return ids; }
        let restricted = restricted::on();
        if (8..=10).contains(&tab) && hub() {
            let b = (tab - 8) as usize;
            return if COUNT[b] > 0 && !restricted { BOARD[b].as_ptr() as u32 } else { 0 };
        }
        let r = original!(mgr, tab);
        // Restricted Mode: none of the game's lists (event quests are never asked whether they are open). A list
        // another mod puts in a tab's place (Recent Quests) stays.
        if restricted && recents::games_list(mgr, r) { return 0; }
        r
    }
}

/// list count 0x3bc9f8(mgr, tab) -> u16
#[forge::hook(offset = 0x3bc9f8)]
fn qcount(mgr: u32, tab: u32) -> u32 {
    unsafe {
        if let Some((_, n)) = campaign::list(tab) { return n; }
        let restricted = restricted::on();
        if (8..=10).contains(&tab) && hub() { return if restricted { 0 } else { COUNT[(tab - 8) as usize] as u32 }; }
        if restricted {
            // (an emptied list has no entries: see qlist)
            let list: extern "C" fn(u32, u32) -> u32 = core::mem::transmute((main_() + 0x3bc96c) as usize);
            if list(mgr, tab) == 0 { return 0; }
        }
        original!(mgr, tab)
    }
}

/// rank tab list 0x783b48(counter, screen, flag): screen +0x59 rank kind (1 Hub low, 3 Hub high, 4 G),
/// +0x60 entry count, +0x61.. entry codes (max 8): ours after the game's
#[forge::hook(offset = 0x783b48)]
fn rank_tabs(counter: u32, screen: u32, flag: u32) -> u32 {
    let r = original!(counter, screen, flag);
    unsafe {
        if restricted::on() {
            // the star tabs only: the Event and new-event buttons (codes 14 up, after the stars) go
            let n = (ld8(screen + 0x60) as i8).clamp(0, 8) as u32;
            let stars = (0..n).take_while(|&i| ld8(screen + 0x61 + i) < 14).count() as u32;
            if stars != n {
                st8(screen + 0x60, stars as u8);
                tab_cursor(counter, screen, stars);
            }
        } else if hub() {
            let kind = ld8(screen + 0x59) as i8;
            let code: u8 = match kind { 1 => 7, 3 => 8, 4 => 9, _ => 0 };
            if code != 0 && COUNT[(code - 7) as usize] > 0 {
                let n = ld8(screen + 0x60) as i8;
                if (0..8).contains(&n) {
                    st8(screen + 0x61 + n as u32, code);
                    st8(screen + 0x60, (n + 1) as u8);
                    st8(screen + n as u32 + 0x115c, badge((code - 7) as usize));
                    tab_cursor(counter, screen, (n + 1) as u32);
                    if logok() { info!("rank kind {}: Custom Quest tab added (entry {})", kind, n); }
                }
            }
        }
    }
    r
}

/// the builder set the tab cursor (counter + 0x1370) for its own count at its end (0x783f48): set it again for `n`
/// tabs and put it back on the selected one
unsafe fn tab_cursor(counter: u32, screen: u32, n: u32) {
    unsafe {
        let cur = counter + 0x1370;
        let init: extern "C" fn(u32, u32, u32, u32) = core::mem::transmute((main_() + 0x54edec) as usize);
        init(cur, n, 1, 0);
        let cols = ld8(counter + 0x137e) as u32;
        let mut sel = ld8(screen + 0x1178) as u32;
        if sel >= n { sel = 0; }
        if cols != 0 {
            core::ptr::write_unaligned((counter + 0x1380) as *mut u16, (sel / cols) as u16);
            st8(counter + 0x137d, (sel % cols) as u8);
        }
    }
}

static TITLE: &[u8] = b"Custom Quest\0";

/// 0x54af8c(id, tab, screen): may this quest be shown / picked. For a quest that is not an event it asks the game's
/// quest-open script (0x3b2174 -> 0x3d7e90), which knows nothing of ours and says no: the tab then cannot be opened
/// (0x784964 needs one quest that passes) and its list would be empty. Ours are always open.
/// quest list header 0x616cb0(gui, ?, header, ?, a, b, c): header = 0x162d06c[tab code] (0..9 star labels, 14 = the
/// Event header, text instance 0xf param 4). In a Hub our codes 7..9 get the Event look with our title.
#[forge::hook(offset = 0x616cb0)]
fn list_header(gui: u32, a1: u32, header: u32, a3: u32, s0: u32, s1: u32, s2: u32) -> u32 {
    unsafe {
        if let Some(title) = campaign::list_title() {
            let r = original!(gui, a1, 14, a3, s0, s1, s2);
            let text: Text = core::mem::transmute((main_() + 0x56ea08) as usize);
            text(gui, 0xf, 4, title as u32);
            return r;
        }
        if (7..=9).contains(&header) && hub() {
            let r = original!(gui, a1, 14, a3, s0, s1, s2);
            let text: Text = core::mem::transmute((main_() + 0x56ea08) as usize);
            text(gui, 0xf, 4, TITLE.as_ptr() as u32);
            return r;
        }
    }
    original!(gui, a1, header, a3, s0, s1, s2)
}

/// 0x3b2174(mgr, id): the quest-open script's answer itself; the quest list builder (0x54b994) asks it inline, not
/// through 0x54af8c, and leaves out every quest it says no to
#[forge::hook(offset = 0x3b2174)]
fn quest_open_script(mgr: u32, id: u32) -> u32 {
    if any(id) { return 1; }
    if restricted::on() { return 0; }
    original!(mgr, id)
}

#[forge::hook(offset = 0x54af8c)]
fn quest_open(id: u32, tab: u32, screen: u32) -> u32 {
    if any(id) { return 1; }
    if restricted::on() { return 0; }
    original!(id, tab, screen)
}

/// the tab's badge, as the game's post pass (0x783e4c) writes it: 2 = every quest on the board cleared, else 0
unsafe fn badge(b: usize) -> u8 {
    unsafe {
        let m = main_();
        let pp = ld32(m + 0x183_8d88);
        if pp == 0 { return 0; }
        let save = ld32(pp);
        if save == 0 || COUNT[b] == 0 { return 0; }
        let cleared: extern "C" fn(u32, u32) -> u32 = core::mem::transmute((m + 0x523da4) as usize);
        for i in 0..COUNT[b] as usize { if cleared(save + 0x42c, BOARD[b][i]) != 1 { return 0; } }
        2
    }
}

type Vis = extern "C" fn(u32, u32, u32) -> u32;
type Prop = extern "C" fn(u32, u32, u32, u32) -> u32;
type Text = extern "C" fn(u32, u32, u32, u32) -> u32;

/// tab row 0x616574(gui, selected, flag, first star, last star + 1, badges, has 0x10 Event): the game draws the
/// stars first..last as one range, so our star code at the end must not count: it gets the real range, then our
/// button is drawn after the Event buttons, as the Hub's Event button (code 0xf) is (0x616a18..).
#[forge::hook(offset = 0x616574)]
fn tab_row(gui: u32, sel: u32, flag: u32, first: u32, last: u32, badges: u32, has_event: u32) -> u32 {
    unsafe {
        // a campaign screen: the game draws as many buttons as ours (its flag 1 path adds no Event button), we name them
        if let Some((n, crowns)) = campaign::screen_buttons() {
            let r = original!(gui, sel, 1, 0, n, crowns as u32, 0);
            campaign::label_buttons(gui);
            return r;
        }
        let base = badges.wrapping_sub(0x1198);
        if base > 0x1000 && restricted::on() {
            // no new-event button, and the Event button the game draws after the stars hidden again
            let r = original!(gui, sel, flag, first, last, badges, 0);
            let k = ld8(base + 0x9c) as u32;
            if flag == 0 && k < 8 {
                let m = main_();
                let vis: Vis = core::mem::transmute((m + 0x56e528) as usize);
                vis(gui, ld32(m + 0x163_5138 + 4 * k), 0);
                vis(gui, ld32(m + 0x163_5118 + 4 * k), 0);
            }
            return r;
        }
        if hub() && base > 0x1000 {
            let kind = ld8(base + 0x95) as i8;
            let want: u8 = match kind { 1 => 7, 3 => 8, 4 => 9, _ => 0xff };
            let n = ld8(base + 0x9c) as i8 as i32;
            if want != 0xff && (1..=8).contains(&n) && ld8(base + 0x9d + (n - 1) as u32) == want {
                let mut real_last = 0u32;
                for i in 0..(n - 1) as u32 { let c = ld8(base + 0x9d + i); if c <= 0xd { real_last = c as u32 + 1; } }
                let r = original!(gui, sel, flag, first, real_last, badges, has_event);
                let m = main_();
                let k = (n - 1) as u32;
                let frame = ld32(m + 0x163_5138 + 4 * k);
                let btn = ld32(m + 0x163_5118 + 4 * k);
                let vis: Vis = core::mem::transmute((m + 0x56e528) as usize);
                let prop: Prop = core::mem::transmute((m + 0x56e530) as usize);
                let seq: Vis = core::mem::transmute((m + 0x56e538) as usize);
                let text: Text = core::mem::transmute((m + 0x56ea08) as usize);
                vis(gui, frame, (ld8(badges + k) != 0) as u32);
                vis(gui, btn, 1);
                prop(gui, btn, 2, 0);
                text(gui, btn, 4, TITLE.as_ptr() as u32);
                seq(gui, btn, 0xf4247);
                prop(gui, btn, 7, if sel == k { 0 } else { 1 });
                if LAST_ROW != (kind as u32) << 8 | sel { LAST_ROW = (kind as u32) << 8 | sel; info!("tab row: kind {} stars {}..{} (game said {}), Custom Quest button {} (selected {})", kind, first, real_last, last, k, sel); }
                return r;
            }
        }
    }
    original!(gui, sel, flag, first, last, badges, has_event)
}

/// message getter 0xb84114(gmd, index): QuestCounter's "8★" / "9★" / "10★" (33..35) read "Custom Quest" in the Hub
#[forge::hook(offset = 0xb84114)]
fn msg(gmd: u32, index: u32) -> u32 {
    if let Some(t) = campaign::help_text(index) { return t.as_ptr() as u32; }
    if let Some(t) = extras::help_text(index) { return t.as_ptr() as u32; }
    let r = original!(gmd, index);
    if (33..=35).contains(&index) && r != 0 {
        unsafe {
            let (a, b, c) = (ld8(r), ld8(r + 1), ld8(r + 2));
            let star = (a == b'8' || a == b'9') && b == 0xe2 || (a == b'1' && b == b'0' && c == 0xe2);
            if star && hub() { return TITLE.as_ptr() as u32; }
        }
    }
    r
}

/// loader filter 0x3b8090(?, id, mode) -> 1 = load: it reads the star from the ID's digits (10S NN), which has no
/// star for ours; ours always load
#[forge::hook(offset = 0x3b8090)]
fn load_filter(a: u32, id: u32, mode: u32) -> u32 {
    if cquest::is(id) { return 0; } // loaded when asked for (cquest.rs)
    if ours(id) {
        unsafe { if logok() { info!("loader: quest {} loaded (mode {})", id, mode); } }
        return 1;
    }
    original!(a, id, mode)
}

// Event quests (their ID's millions digit is 1) have no archive request of their own: when one is chosen (0x784e94
// -> 0x3ba078), the game copies its image, {u32 id, u32 size, ARC}, 0x1c00 bytes at most, from the DLC store into a
// buffer (0x3aae8), builds the quest's archive from that buffer (0x3ae90, "nativeNX\arc\fixed\") and, online,
// sends the buffer to the other players (0x3be7e4 -> 0x21fa6c, message netDLCQuestImage), who build the quest from
// it (0x22490c -> 0x3ca94). Ours in the event range: their image is their quest archive with the data packed
// after its table.
// ---------------------------------------------------------------------------------------------------------------
const IMAGE_LEN: usize = 0x1c00;

/// a quest archive with its data right after its table (an ARC on disk starts its data at 0x8000)
fn packed_arc(b: &[u8]) -> Option<alloc::vec::Vec<u8>> {
    if b.len() < 12 || &b[0..4] != b"ARC\0" { return None; }
    let n = u16::from_le_bytes([b[6], b[7]]) as usize;
    let table = 12 + 0x50 * n;
    if table > b.len() { return None; }
    let mut out = alloc::vec::Vec::with_capacity(IMAGE_LEN);
    out.extend_from_slice(&b[..table]);
    for i in 0..n {
        let e = 12 + 0x50 * i;
        let cs = u32::from_le_bytes([b[e + 68], b[e + 69], b[e + 70], b[e + 71]]) as usize;
        let off = u32::from_le_bytes([b[e + 76], b[e + 77], b[e + 78], b[e + 79]]) as usize;
        if off + cs > b.len() { return None; }
        let at = out.len() as u32;
        out[e + 76..e + 80].copy_from_slice(&at.to_le_bytes());
        out.extend_from_slice(&b[off..off + cs]);
    }
    Some(out)
}

unsafe fn put_image(id: u32) -> bool {
    unsafe {
        // (a Surprise campaign's quest not yet played: built from its hidden archive)
        let ext = if cquest::secret_now(id) { "secret" } else { "arc" };
        let path = alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.{}", forge::fs::romfs::mount_point(), id, ext);
        let Some(file) = forge::fs::read(&path) else { warn!("quest {}: its archive could not be read", id); return false; };
        let Some(arc) = packed_arc(&file) else { warn!("quest {}: not an archive", id); return false; };
        if 8 + arc.len() > IMAGE_LEN {
            warn!("quest {}: its archive is {} bytes, an image holds {}: too big to share online", id, arc.len(), IMAGE_LEN - 8);
            return false;
        }
        let m = main_();
        let buf = ld32(m + 0x183_9468);
        let pic = ld32(m + 0x183_946c);
        if buf == 0 { return false; }
        core::ptr::write_bytes(buf as usize as *mut u8, 0, IMAGE_LEN);
        st32(buf, id);
        st32(buf + 4, arc.len() as u32);
        core::ptr::copy_nonoverlapping(arc.as_ptr(), (buf + 8) as usize as *mut u8, arc.len());
        if pic != 0 {
            core::ptr::write_bytes(pic as usize as *mut u8, 0, 0x800);
            if arena(id) {
                if let Some(d) = ace(id) {
                    st32(pic, id);
                    st32(pic + 4, d.len() as u32);
                    core::ptr::copy_nonoverlapping(d.as_ptr(), (pic + 8) as usize as *mut u8, d.len());
                    info!("Arena quest {}: loadouts ready to share ({} bytes)", id, d.len());
                }
            }
        }
        info!("quest {}: image ready ({} bytes of {})", id, 8 + arc.len(), IMAGE_LEN);
        true
    }
}

/// 0x3aae8(store, id) -> 1 when the DLC store has the event quest: ours come from their archive
#[forge::hook(offset = 0x3aae8)]
fn event_image(store: u32, id: u32) -> u32 {
    // the host (or solo) builds from the quest installed here
    if cquest::is(id) { cquest::set_foreign(id, false); }
    if event(id) && have(id) && unsafe { put_image(id) } { return 1; }
    original!(store, id)
}

// ---------------------------------------------------------------------------------------------------------------
// Arena quests: an ID whose ten-thousands digit is 2 is a challenge (Arena) quest to the game (main 0x3b5af0); at the
// quest counter it builds the 5 loadouts (0x3c1568 per loadout). For an event-range ID the loadout comes from the
// players' received quests (0x3c07a4), else from the DLC store (0x3a998(store, out, id): 45 slots of 0x800 bytes at
// store + 0xfb0, {u32 id, u32 size, the quest's cAcPlayerEquip as ac_pl_equip holds it}, read by 0x346544). Ours come
// from loc/arc/quest/q%07d.ace: 'CQAE', u32 version 1, u32 source quest, u32 size, then that entry (942 bytes:
// u32 quest ID, the grade times and points, 5 loadouts). Online, the copy of 0x3aae8 (0x800 bytes at [main+0x183946c],
// beside the quest image) is what the other players get.
// ---------------------------------------------------------------------------------------------------------------
const ACE_HEAD: usize = 16;
const ACE_MAX: usize = 0x800 - 8;
static mut ACE: Option<(u32, alloc::boxed::Box<[u8]>)> = None;

/// a quest's loadout entry (cached: the counter asks once per loadout)
unsafe fn ace(id: u32) -> Option<&'static [u8]> {
    unsafe {
        if let Some((i, b)) = &ACE { if *i == id { return Some(&b[ACE_HEAD..]); } }
        let path = alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.ace", forge::fs::romfs::mount_point(), id);
        let Some(b) = forge::fs::read(&path) else { warn!("Arena quest {}: no loadout file", id); return None; };
        let n = if b.len() >= ACE_HEAD { u32::from_le_bytes([b[12], b[13], b[14], b[15]]) as usize } else { 0 };
        if b.len() < ACE_HEAD || &b[0..4] != b"CQAE" || n < 8 || n > ACE_MAX || ACE_HEAD + n > b.len()
            || u32::from_le_bytes([b[16], b[17], b[18], b[19]]) != id {
            warn!("Arena quest {}: its loadout file is not valid", id);
            return None;
        }
        let src = u32::from_le_bytes([b[8], b[9], b[10], b[11]]);
        info!("Arena quest {}: loadouts read ({} bytes, from quest {})", id, n, src);
        let keep: alloc::boxed::Box<[u8]> = b[..ACE_HEAD + n].into();
        ACE = Some((id, keep));
        if let Some((_, b)) = &ACE { Some(&b[ACE_HEAD..]) } else { None }
    }
}

type Ctor4 = extern "C" fn(u32, u32, u32, u32) -> u32;
type Ctor3 = extern "C" fn(u32, u32, u32) -> u32;
type Fn2 = extern "C" fn(u32, u32) -> u32;
type Fn1 = extern "C" fn(u32) -> u32;

/// 0x3a998(store, out, id) -> 1: the quest's cAcPlayerEquip parsed into out, as the game does it (a memory stream
/// 0x8385e8, a reader 0x8260d4, the entry's reader 0x346544)
#[forge::hook(offset = 0x3a998)]
fn ace_lookup(store: u32, out: u32, id: u32) -> u32 {
    if !(arena(id) && have(id)) { return original!(store, out, id); }
    unsafe {
        let Some(d) = ace(id) else { return original!(store, out, id); };
        let m = main_();
        let mut stream = [0u64; 16];
        let mut reader = [0u64; 16];
        let sp = stream.as_mut_ptr() as u32;
        let rp = reader.as_mut_ptr() as u32;
        let ms: Ctor4 = core::mem::transmute((m + 0x8385e8) as usize);
        let rd: Ctor3 = core::mem::transmute((m + 0x8260d4) as usize);
        let parse: Fn2 = core::mem::transmute((m + 0x346544) as usize);
        let rd_end: Fn1 = core::mem::transmute((m + 0x826130) as usize);
        let ms_end: Fn1 = core::mem::transmute((m + 0x838634) as usize);
        ms(sp, d.as_ptr() as u32, d.len() as u32, 1);
        rd(rp, sp, 0x80000);
        parse(out, rp);
        rd_end(rp);
        ms_end(sp);
        static mut SAID: u32 = 0;
        if SAID != id { SAID = id; info!("Arena quest {}: loadouts given to the game", id); }
        1
    }
}

/// 0x3b123c(mgr [main+0x188ad90]) at the quest's end (0x6a1320, before its rewards): the Arena result. For a cleared
/// quest (mgr + 0x50 == 4, + 0xba bit 2) it takes the clear time, minutes x frame rate x 60 - the frames left, then
/// the grade by the grade times the loadout entry gave at departure (sQuest + 0xd3c..0xd44, x 60: 0 best, 3 none) and
/// its points (+ 0xd48..), and keeps the quest's best times in the save. All of it only for the 60 quests of its own
/// Arena list (0x166ad0 -> 0xff for any other ID), which the save's best times are kept by: ours get the time, grade
/// and points here (mgr + 0x1748, 0x1742, 0x1744, which the rewards and the result screen read), without best times.
#[forge::hook(offset = 0x3b123c)]
fn arena_result(mgr: u32) -> u32 {
    let r = original!(mgr);
    unsafe {
        let id = ld32(mgr + 0xe0);
        // every quest's end comes through here: cleared, failed or given up
        if cquest::is(id) { cquest::mark_played(id); }
        if arena(id) && have(id) && ld8(mgr + 0x50) == 4 && ld8(mgr + 0xba) & 4 != 0 {
            let m = main_();
            let fp = ld32(m + 0x183_8d84);
            let fo = if fp != 0 { ld32(fp) } else { 0 };
            let qp = ld32(m + 0x183_8d74);
            let sq = if qp != 0 { ld32(qp) } else { 0 };
            if fo != 0 && sq != 0 {
                let fps = f32::from_bits(ld32(fo + 0x38)) as i32;
                let t = (ld32(mgr + 0xcc) as i32).wrapping_mul(fps).wrapping_mul(60).wrapping_sub(ld32(mgr + 0x1c) as i32);
                if t >= 0 {
                    let t = t as u32;
                    let mut grade = 3u32;
                    for k in 0..3 { if t <= ld32(sq + 0xd3c + 4 * k).wrapping_mul(60) { grade = k; break; } }
                    let points = if grade < 3 { ld32(sq + 0xd48 + 4 * grade) } else { 0 };
                    st32(mgr + 0x1748, t);
                    st8(mgr + 0x1742, grade as u8);
                    st32(mgr + 0x1744, points);
                    info!("Arena quest {}: cleared in {} frames ({} a second), grade {} of 0..2 (times {} / {} / {}), {} points",
                        id, t, fps, grade, ld32(sq + 0xd3c), ld32(sq + 0xd40), ld32(sq + 0xd44), points);
                } else {
                    warn!("Arena quest {}: no clear time ({} minutes, {} frames left)", id, ld32(mgr + 0xcc), ld32(mgr + 0x1c));
                }
            }
        }
    }
    r
}

// ---------------------------------------------------------------------------------------------------------------
// Surprise quests (the maker's Surprise): loc/arc/quest/q%07d.sur is the quest's archive as the other hunters get it
// online: its questData's icons the game's question mark (42, as the game's Fatalis and Alatreon quests have it), its
// objective without the monster's name. Online the host's game sends a quest in two parts at its start (0x3be7e4):
// its image (0x21fa6c: the archive, whose texts the others read) and a message of its resources (0x1e2308, 0x2808
// bytes, the questData first), which the others' games make their copy of the quest's data from (0x3c3800 ->
// 0x3c3990 into sQuest mpQuestDataDL[k], +0xd7e4 + 4 k, k = the sender's member index) and their quest lists read
// (its cQuestData's icons at +0xe0..0xe4, as the board's 0x613170 reads them, and its 7 texts at +0xec..0x104, which
// the message carries too). So: the image sent is the hidden one; while 0x3be7e4 writes the message, the cQuestData
// has the ? icon and the hidden texts (the maker's loose ..._hidden.gmd files), then its own again. The host's own
// copy of the message (mpQuestDataDL[its index], the posted quest on its hub board) is the hidden one as well, as the
// others see it; an image of ours that comes back hidden (the host's broadcast, a joiner's) is kept as the real one,
// which the host's departure builds its quest from.
// ---------------------------------------------------------------------------------------------------------------
const SURPRISE_ICON: u8 = 42;
static mut SURPRISE: [u8; ((QG_SLOTS as usize) + 7) / 8] = [0; ((QG_SLOTS as usize) + 7) / 8];
fn has_surprise(id: u32) -> bool {
    cquest::surprise(id) || installed(id) && unsafe { let s = slot(id) as usize; SURPRISE[s >> 3] >> (s & 7) & 1 != 0 }
}
static mut SUR: Option<(u32, alloc::boxed::Box<[u8]>)> = None;
static mut REAL: Option<(u32, alloc::boxed::Box<[u8]>)> = None;
static mut ICONS: Option<(u32, [u8; 5])> = None;
static mut SEND_IMG: [u8; IMAGE_LEN] = [0; IMAGE_LEN];
static mut RECV_IMG: [u8; IMAGE_LEN] = [0; IMAGE_LEN];
/// sResource (behind GOT 0x1839450) and rGUIMessage's DTI (GOT 0x1839454, registered at main 0xb84240): the game's
/// resource loader vt[0x30](mgr, DTI, path, 1), as DE loads its own files with it
const RES_MGR: u32 = 0x212_6a64;
const DTI_GMD: u32 = 0x212_62e8;
/// the quest's 7 texts in its cQuestData (+0xec + 4 k; main 0x37a384 hands them out): the questData's order
const GMD_LANGS: [&str; 7] = ["eng", "fre", "ger", "ita", "spa", "chT", "chS"];
static mut HIDDEN_GMD: Option<(u32, [u32; 7])> = None;

/// a surprise quest's hidden texts as the game's resources, loaded once from the maker's loose files
/// <lang>/quest/questData/questData_%07d_<lang>_hidden.gmd (kept: one reference each)
unsafe fn hidden_texts(id: u32) -> [u32; 7] {
    unsafe {
        if let Some((i, r)) = HIDDEN_GMD { if i == id { return r; } }
        let m = main_();
        let mgr = ld32(m + RES_MGR);
        let mut r = [0u32; 7];
        if mgr == 0 { warn!("surprise quest {}: no resource manager for its hidden texts", id); return r; }
        let get: extern "C" fn(u32, u32, *const u8, u32) -> u32 = core::mem::transmute(ld32(ld32(mgr) + 0x30) as usize);
        let mut n = 0;
        for (k, l) in GMD_LANGS.iter().enumerate() {
            let path = alloc::format!("{}\\quest\\questData\\questData_{:07}_{}_hidden\0", l, id, l);
            r[k] = get(mgr, m + DTI_GMD, path.as_ptr(), 1);
            if r[k] != 0 { n += 1; } else { warn!("surprise quest {}: its hidden {} text could not be loaded", id, l); }
        }
        info!("surprise quest {}: {} hidden texts loaded", id, n);
        HIDDEN_GMD = Some((id, r));
        r
    }
}
static mut SAID_SAME: u32 = 0;

/// a surprise quest's hidden archive, packed as an image holds it
unsafe fn surprise_arc(id: u32) -> Option<&'static [u8]> {
    unsafe {
        if !has_surprise(id) { return None; }
        if let Some((i, b)) = &SUR { if *i == id { return Some(&b[..]); } }
        let path = alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.sur", forge::fs::romfs::mount_point(), id);
        let Some(file) = forge::fs::read(&path) else { warn!("surprise quest {}: its hidden version could not be read", id); return None; };
        let Some(arc) = packed_arc(&file) else { warn!("surprise quest {}: its hidden version is not an archive", id); return None; };
        if 8 + arc.len() > IMAGE_LEN { warn!("surprise quest {}: its hidden version is {} bytes, too big to share online", id, arc.len()); return None; }
        SUR = Some((id, arc.into_boxed_slice()));
        if let Some((_, b)) = &SUR { Some(&b[..]) } else { None }
    }
}

/// a surprise quest's own archive, packed as its image holds it (what 0x3aae8 gives the game)
unsafe fn real_arc(id: u32) -> Option<&'static [u8]> {
    unsafe {
        if !has_surprise(id) { return None; }
        if let Some((i, b)) = &REAL { if *i == id { return Some(&b[..]); } }
        let path = alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.arc", forge::fs::romfs::mount_point(), id);
        let arc = forge::fs::read(&path).and_then(|f| packed_arc(&f))?;
        if 8 + arc.len() > IMAGE_LEN { return None; }
        REAL = Some((id, arc.into_boxed_slice()));
        if let Some((_, b)) = &REAL { Some(&b[..]) } else { None }
    }
}
unsafe fn image_is(image: u32, arc: &[u8]) -> bool {
    unsafe { ld32(image + 4) as usize == arc.len() && core::slice::from_raw_parts((image + 8) as usize as *const u8, arc.len()) == arc }
}

/// whether an image holds the quest installed here (its archive or, a surprise quest's, its hidden one)
unsafe fn same_as_ours(image: u32, id: u32) -> bool {
    let root = forge::fs::romfs::mount_point();
    ["arc", "sur", "secret"].iter().any(|ext| {
        forge::fs::read(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.{}", root, id, ext))
            .and_then(|f| packed_arc(&f))
            .is_some_and(|a| unsafe { image_is(image, &a) })
    })
}

/// a quest's own icons: its loose questData's (loc/quest/questData/questData_%07d.ext +0xd6..0xda)
unsafe fn real_icons(id: u32) -> Option<[u8; 5]> {
    unsafe {
        if let Some((i, ic)) = ICONS { if i == id { return Some(ic); } }
        let path = alloc::format!("{}:/nativeNX/loc/quest/questData/questData_{:07}.ext", forge::fs::romfs::mount_point(), id);
        let q = forge::fs::read(&path)?;
        if q.len() < 0xdb { return None; }
        let mut ic = [0u8; 5];
        ic.copy_from_slice(&q[0xd6..0xdb]);
        ICONS = Some((id, ic));
        Some(ic)
    }
}
fn hidden_icons(ic: [u8; 5]) -> [u8; 5] { let mut h = ic; for v in h.iter_mut() { if *v != 0 { *v = SURPRISE_ICON; } } h }
unsafe fn icons_at(c: u32) -> [u8; 5] { unsafe { [ld8(c + 0xe0), ld8(c + 0xe1), ld8(c + 0xe2), ld8(c + 0xe3), ld8(c + 0xe4)] } }
unsafe fn set_icons(c: u32, ic: [u8; 5]) { unsafe { for k in 0..5 { st8(c + 0xe0 + k as u32, ic[k]); } } }

/// an image {u32 id, u32 size, packed archive} in buf
unsafe fn image_in(buf: *mut u8, id: u32, arc: &[u8]) -> u32 {
    unsafe {
        core::ptr::write_bytes(buf, 0, IMAGE_LEN);
        let p = buf as usize as u32;
        st32(p, id);
        st32(p + 4, arc.len() as u32);
        core::ptr::copy_nonoverlapping(arc.as_ptr(), buf.add(8), arc.len());
        p
    }
}

/// online: 0x21fa6c(net, image, to) sends an event quest's image (it copies the 0x1c00 bytes): a surprise quest's
/// own image goes as its hidden one (another's version of it, as a joiner sends back, as it is)
#[forge::hook(offset = 0x21fa6c)]
fn image_send(net: u32, image: u32, to: u32) -> u32 {
    unsafe {
        if image != 0 {
            let id = ld32(image);
            info!("online: quest image sent: quest {} ({} bytes) to {:#x}", id, ld32(image + 4), to);
            if let (Some(real), Some(s)) = (real_arc(id), surprise_arc(id)) {
                if image_is(image, real) {
                    let p = image_in(SEND_IMG.as_mut_ptr(), id, s);
                    info!("online: surprise quest {}: the others get its hidden version ({} bytes)", id, 8 + s.len());
                    return original!(net, p, to);
                }
                info!("online: surprise quest {}: the image sent is not ours as installed: sent as it is", id);
            }
        }
    }
    original!(net, image, to)
}

/// online: 0x3ca94(store, image, from) keeps the image another player sent (it copies it): our surprise quest's
/// hidden image coming back is kept as the real one
#[forge::hook(offset = 0x3ca94)]
fn image_received(store: u32, image: u32, from: u32) -> u32 {
    unsafe {
        if image != 0 {
            let id = ld32(image);
            info!("online: quest image received from player {}: quest {} ({} bytes)", from, id, ld32(image + 4));
            if let (Some(s), Some(real)) = (surprise_arc(id), real_arc(id)) {
                if image_is(image, s) {
                    let p = image_in(RECV_IMG.as_mut_ptr(), id, real);
                    info!("online: surprise quest {} came back hidden from player {}: the real one kept", id, from);
                    return original!(store, p, from);
                }
            }
            if cquest::installed(id) { cquest::set_foreign(id, !same_as_ours(image, id)); }
        } else { info!("online: quest image of player {} cleared", from); }
    }
    original!(store, image, from)
}

/// online quest start 0x3be7e4(sQuest, info -> u32 quest ID, ..) on the host: sends the image, then the message of
/// the quest's resources (its questData from the cQuestData of 0x3ba50c(sQuest, id) -> 0x39b848(.., 0))
#[forge::hook(offset = 0x3be7e4)]
fn online_quest(sq: u32, info: u32, a2: u32, a3: u32) -> u32 {
    unsafe {
        if info != 0 {
            let id = ld32(info);
            info!("online: quest {} starting (host side)", id);
            // (a quest hidden until played goes out hidden as it is)
            if has_surprise(id) && !cquest::secret_now(id) {
                if let Some(real) = real_icons(id) {
                    let m = main_();
                    let get: Fn2 = core::mem::transmute((m + 0x3ba50c) as usize);
                    let elem: Fn2 = core::mem::transmute((m + 0x39b848) as usize);
                    let rq = get(sq, id);
                    let c = if rq != 0 { elem(rq, 0) } else { 0 };
                    let hide = hidden_icons(real);
                    if c != 0 && ld32(c + 8) == id && (icons_at(c) == real || icons_at(c) == hide) {
                        // while the game writes the quest's data message: the ? icon, and the hidden texts in place of
                        // the quest's own (the message carries the texts the other hunters' games show)
                        let texts = hidden_texts(id);
                        let mut kept = [0u32; 7];
                        let mut swapped = 0;
                        for k in 0..7 {
                            kept[k] = ld32(c + 0xec + 4 * k as u32);
                            if kept[k] != 0 && texts[k] != 0 { st32(c + 0xec + 4 * k as u32, texts[k]); swapped += 1; }
                        }
                        let had = icons_at(c);
                        set_icons(c, hide);
                        let r = original!(sq, info, a2, a3);
                        set_icons(c, had);
                        for k in 0..7 { st32(c + 0xec + 4 * k as u32, kept[k]); }
                        info!("online: surprise quest {}: its quest data went out with the ? icon ({:?} -> {:?}) and {} hidden texts", id, real, hide, swapped);
                        return r;
                    }
                    warn!("online: surprise quest {}: its quest data not found as expected ({:#x}, {:#x}, icons {:?}, file {:?}): sent as it is",
                        id, rq, c, if c != 0 { icons_at(c) } else { [0; 5] }, real);
                }
            }
        }
    }
    original!(sq, info, a2, a3)
}

/// 0x3cf1c(_, a, b) -> 1 when two cQuestData are the same, field by field (the icons at +0xe0..0xe4 too). 0x3cb0c
/// checks an image's quest data against the copy from the quest's message with it (online, on the host at the quest's
/// start, 0x3bf108, and on every member's game, 0x3c3910): "Quest initiation failed" when they differ. A surprise
/// quest's icons differ by design (its own here, the question mark in what the others get), so they don't count; every
/// other field still does.
#[forge::hook(offset = 0x3cf1c)]
fn quest_data_same(a: u32, x: u32, y: u32) -> u32 {
    unsafe {
        if x != 0 && y != 0 {
            let id = ld32(x + 8);
            if id == ld32(y + 8) && has_surprise(id) {
                let keep = icons_at(x);
                let other = icons_at(y);
                set_icons(x, other);
                let r = original!(a, x, y);
                set_icons(x, keep);
                if r != 1 {
                    warn!("online: surprise quest {}: its quest data differs from the image's in more than the icons", id);
                } else if keep != other && SAID_SAME != id {
                    SAID_SAME = id;
                    info!("online: surprise quest {}: the image's quest data checked, icons aside ({:?} / {:?})", id, keep, other);
                }
                return r;
            }
        }
    }
    original!(a, x, y)
}

/// 0x3cb0c(store, k) -> 1 when the image kept for member k makes a quest whose data is the same as the copy from the
/// quest's message (else the host's quest start fails: "Quest initiation failed"); logged for ours (a failure always,
/// a success once per member and quest)
static mut SAID_IMG: [u32; 4] = [0; 4];
#[forge::hook(offset = 0x3cb0c)]
fn image_check(store: u32, k: u32) -> u32 {
    let r = original!(store, k);
    unsafe {
        if store != 0 && k < 4 {
            let img = store + 0x1f44 + k * 0x1c00;
            let id = ld32(img);
            if any(id) {
                if r == 0 {
                    warn!("online: the image of player {} (quest {}, {} bytes) does not match the quest's data: the game refuses it", k, id, ld32(img + 4));
                } else if SAID_IMG[k as usize] != id {
                    SAID_IMG[k as usize] = id;
                    info!("online: the image of player {} (quest {}) matches the quest's data", k, id);
                }
            }
        }
    }
    r
}


type QgNew = extern "C" fn(u32, u32) -> u32;
type QgEnt = extern "C" fn(u32) -> u32;

/// quest list parser 0x39bb30(this): after it (and DE's append inside it), our block at fixed indexes
#[forge::hook(offset = 0x39bb30)]
fn qg_parse(this: u32) -> u32 {
    let r = original!(this);
    unsafe { qg_append(this); }
    r
}

unsafe fn qg_append(grp: u32) {
    unsafe {
        let n = ld32(grp + 0x64);
        let e = ld32(grp + 0x6c);
        if n == 0 || e == 0 || n > QG_BASE { if n > QG_BASE && n < QG_BASE + QG_SLOTS && logok() { warn!("quest list has {} entries: past our base {}, not appended", n, QG_BASE); } return; }
        let total = QG_BASE + QG_SLOTS + cquest::count() as u32;
        let m = main_();
        let qg_new: QgNew = core::mem::transmute((m + 0x37a5ec) as usize);
        let qg_ctor: QgEnt = core::mem::transmute((m + 0x37a654) as usize);
        let qg_dtor: QgEnt = core::mem::transmute((m + 0x37a684) as usize);
        let qg_delete: QgEnt = core::mem::transmute((m + 0x37a628) as usize);
        let blk = qg_new(12 * total + 8, 16);
        if blk == 0 { warn!("quest list: new[] failed"); return; }
        st32(blk, 12);
        st32(blk + 4, total);
        let ne = blk + 8;
        for i in 0..total {
            let p = ne + 12 * i;
            qg_ctor(p);
            if i < n {
                let q = e + 12 * i;
                st32(p + 4, ld32(q + 4));
                st8(p + 8, ld8(q + 8)); st8(p + 9, ld8(q + 9)); st8(p + 10, ld8(q + 10));
            } else if let Some((id, g)) = i.checked_sub(QG_BASE + QG_SLOTS).and_then(|k| cquest::entry(k as usize)) {
                st32(p + 4, id);
                st8(p + 8, 0);
                st8(p + 9, 0);
                st8(p + 10, g as u8);
            } else {
                let mut id = QG_PLACEHOLDER;
                if i >= QG_BASE {
                    let t = slot_id(i - QG_BASE);
                    if installed(t) { id = t; }
                }
                let on = id != QG_PLACEHOLDER;
                st32(p + 4, id);
                st8(p + 8, if on { 0 } else { 127 });
                st8(p + 9, 0);
                st8(p + 10, if !on || grank(i - QG_BASE) { 1 } else { 0 });
            }
        }
        let mut i = n;
        while i > 0 { i -= 1; qg_dtor(e + 12 * i); }
        qg_delete(e - 8);
        st32(grp + 0x6c, ne);
        st32(grp + 0x64, total);
        if logok() { info!("quest list: {} entries, ours at {}..{} ({} campaign quests)", n, QG_BASE, total - 1, cquest::count()); }
    }
}

// ---------------------------------------------------------------------------------------------------------------
// Monster options (the maker's special.go): Always Enraged. The maker keeps it in a field none of the game's quests use,
// questData +0x45 = the s32 property mFailedRemVillagePoint (cQuestData +0x44, 0x371a50), which the game sends to the
// other players with the quest's data (0x396e40): bit 2 k Always Enraged of boss k. Bit 2 k + 1 was Plesioth's Always
// Swimming (builds 26 to 29: a hook on his action rewrite 0xd652c8), removed in build 30 at the user's choice, and is
// no longer read. Byte 3 of a boss record (mAuraType, s8, cQuestData +0x67 + 14 k) keeps the game's own values:
// 0, 1 (Hyper, so Hyper combines with the options) and 6 for Bloodbath Diablos with Always Enraged (the game's own
// byte for its last stage). Maker tests 11 to 13 wrote the options in byte 3 (codes 0x81.. below): still read.
// A monster's options come from the running quest's data, by its ID ([0x188ad90] the quest object, +0xa4 the running
// quest's cQuestData, +0xe0 its ID; bosses at +0x64, 14 bytes each: u16 ID, s8 sub, s8 byte 3 ...), for our quests
// only. Build 27 read them from the spawn copy 0x6fb14 only, and saw nothing (the user's log of 2026-12-24).
const EN_REC: u32 = 0x1428;
const EN_ID: u32 = 0xb5f0;         // u32: the monster's ID (em | variant << 8 | small 0x1000), set by 0x6fb14
const EN_CONTROLLED: u32 = 0x7420; // u8: this machine runs the monster (its AI, its rage)
const REC_START: u32 = 0x5cb6;     // u8: the quest's byte 3 (copied by 0x6fb14)
const REC_ALERT: u32 = 0x2c0;      // u8: 1 / 2 = in combat (0 calm)
const REC_RAGE: u32 = 0x518;       // u8: 0 calm, 1 enraged, 2 tired (0xbce6c sets it with its time)
const REC_RAGE_T: u32 = 0x514;     // f32: the time left of that state (0xc9818 counts it down, ends it at 0)
const RAGE_HOLD: f32 = 600.0;      // frames: an Always Enraged monster's rage time never drops below it
const QUEST_MGR: u32 = 0x188ad90;  // the quest object's pointer (+0xa4 the running quest's cQuestData, +0xe0 its ID)
const QD_BOSS: u32 = 0x64;
const QD_OPTIONS: u32 = 0x44;      // s32 mFailedRemVillagePoint: the option bits (2 per boss)
const OPT_ENRAGED: u8 = 1;
type SetRage = extern "C" fn(u32, u32);

unsafe fn ld16(a: u32) -> u16 { unsafe { core::ptr::read_volatile(a as usize as *const u16) } }

/// a byte 3 of tests 11 to 13: (the game's own value, options); None for the game's own values. With Hyper (0x82, 0x88,
/// 0x91) the game had not loaded the monster as Hyper: read as the option alone. Their swimming codes: no option now
fn aura_code(em: u32, b: u8) -> Option<(u8, u8)> {
    match b {
        0x81 | 0x82 => Some((0, OPT_ENRAGED)),
        0x8a | 0x88 => Some((0, 0)),
        0x90 | 0x91 => Some((0, OPT_ENRAGED)),
        6 if em == 0x407 => Some((6, OPT_ENRAGED)), // Bloodbath Diablos: stays 6, the game's last stage
        3 if em == 0x0a => Some((0, 0)),            // Plesioth, as maker 1.5 test 11 wrote it (swimming)
        _ => None,
    }
}

/// boss k's options in the quest data qd: its bits in the option field, and an old byte 3 code
unsafe fn boss_options(qd: u32, k: u32) -> u8 {
    unsafe {
        let b = qd + QD_BOSS + 14 * k;
        let em = ld16(b) as u32;
        if em == 0 { return 0; }
        let bits = (ld32(qd + QD_OPTIONS) >> (2 * k)) as u8 & OPT_ENRAGED;
        bits | aura_code(em & 0xfff, ld8(b + 3)).map(|x| x.1).unwrap_or(0)
    }
}

/// the running quest's data (0 outside a quest)
fn quest_data() -> u32 {
    unsafe {
        let q = ld32(main_() + QUEST_MGR);
        if q == 0 { 0 } else { ld32(q + 0xa4) }
    }
}

/// per quest data: whether any boss has an option (the hooks below run every frame of every monster), logged once.
/// Only our quests: another quest's field is the game's (or another mod's)
static mut QD_SEEN: (u32, u32) = (0, 0);
static mut QD_ANY: bool = false;
fn quest_has_options(qd: u32) -> bool {
    unsafe {
        let q = ld32(main_() + QUEST_MGR);
        let id = if q != 0 { ld32(q + 0xe0) } else { 0 };
        if (qd, id) == QD_SEEN { return QD_ANY; }
        QD_SEEN = (qd, id);
        QD_ANY = false;
        if !any(id) { return false; }
        for k in 0..5u32 {
            let o = boss_options(qd, k);
            if o != 0 {
                QD_ANY = true;
                let b = qd + QD_BOSS + 14 * k;
                info!("quest {}: monster {} ({:#x}) has Always Enraged (option field {:#x}, byte 3 {:#x})", id, k + 1,
                    ld16(b), ld32(qd + QD_OPTIONS), ld8(b + 3));
            }
        }
        QD_ANY
    }
}

/// the options the running quest gives this monster: those of its bosses with the monster's ID (all of them, if two
/// have it)
fn options_of(this: u32) -> u8 {
    unsafe {
        let qd = quest_data();
        if qd == 0 || !quest_has_options(qd) { return 0; }
        let id = ld32(this + EN_ID) & 0x1fff;
        let mut o = 0;
        for k in 0..5u32 {
            let em = ld16(qd + QD_BOSS + 14 * k) as u32 & 0x1fff;
            if em != 0 && em == id { o |= boss_options(qd, k); }
        }
        o
    }
}

// ---------------------------------------------------------------------------------------------------------------
// DE's Apex monsters. DE does not keep the Apex state in the quest data: its module (exefs/subsdk1) holds a list of
// its own quest IDs, rows {u32 quest, u16 monster, u8 state, u8 slot}, 9 = Apex at spawn. While one of our quests
// runs, eight rows of that list name it with the eight Apex IDs (a row only counts when that monster is spawned);
// any other quest gets DE's rows back.
// ---------------------------------------------------------------------------------------------------------------
/// DE's module in MHGURecomp: at 0x02d55000 with main at 0x00200000 (its log: "[mods] ...: subsdk1 at 02d55000"). The
/// game's own layout (0x2715000 after main) holds the sdk there
const DE_GAP: u32 = 0x2b55000;
/// the module's read-only data (DE 6.0: 0x185000 .. 0x1b1db8)
const DE_RO: (u32, u32) = (0x185000, 0x1b2000);
/// installed only with DE's Apex monsters
const DE_APEX_ARC: &str = "/nativeNX/arc/enemy/em057_03.arc";
const APEX_IDS: [u16; 8] = [0x317, 0x32b, 0x339, 0x305, 0x307, 0x344, 0x320, 0x34d];
/// the first of the eight rows borrowed (0: not looked for yet, 1: none)
static mut APEX_ROWS: u32 = 0;
/// the rows borrowed: eight for the Apex IDs, then one per boss for Frenzy
const DE_ROWS: usize = 13;
static mut APEX_PATCH: [Option<forge::patch::Patch>; DE_ROWS] = [const { None }; DE_ROWS];
/// what they hold now: the quest (0: DE's own rows) and each boss's Frenzy (ID and state)
static mut DE_WRITTEN: (u32, [(u16, u8); 5]) = (0, [(0, 0); 5]);
/// the state each Frenzy row holds now
static mut ROW_STATE: [u8; 5] = [0; 5];
/// the monsters met so far whose ID two bosses share with different Frenzy settings: (spawn serial, ID, the object)
static mut TWINS: [(u16, u16, u32); 16] = [(0, 0, 0); 16];
static mut TWINS_N: usize = 0;

/// Frenzy row k of our quest `want` names (em, state)
unsafe fn frenzy_row(k: usize, want: u32, em: u16, state: u8) {
    unsafe {
        if APEX_ROWS <= 1 { return; }
        let patches = &mut *core::ptr::addr_of_mut!(APEX_PATCH);
        patches[8 + k] = None;
        let mut row = [0u8; 8];
        row[..4].copy_from_slice(&want.to_le_bytes());
        row[4..6].copy_from_slice(&em.to_le_bytes());
        row[6] = state;
        patches[8 + k] = Some(forge::patch::Patch::new(APEX_ROWS + 8 * (8 + k) as u32, &row, true));
        ROW_STATE[k] = state;
    }
}

/// DE reads the first row of an ID, for every monster of that ID. For a monster's archive (any of them frenzied: the
/// Frenzy archive) that row holds the first Frenzy among the bosses of the ID
unsafe fn frenzy_union() {
    unsafe {
        let (want, frz) = DE_WRITTEN;
        if want == 0 { return; }
        for k in 0..5 {
            let em = frz[k].0;
            if em == 0 || frz[..k].iter().any(|f| f.0 == em) { continue; }
            let v = frz.iter().filter(|f| f.0 == em).map(|f| f.1).find(|&v| v != 0).unwrap_or(0);
            if ROW_STATE[k] != v { frenzy_row(k, want, em, v); }
        }
    }
}

/// DE's per-frame entry 0xadb3c reads a monster's state the first time it sees it (and every frame while it has none).
/// Bosses of the same ID with different settings: the row gets this monster's own just before that. The n-th monster of
/// the ID met is the n-th such boss of the quest (past the last: the last one's)
unsafe fn frenzy_each(this: u32) {
    unsafe {
        let (want, frz) = DE_WRITTEN;
        if want == 0 { return; }
        let id = (ld32(this + EN_ID) & 0xffff) as u16;
        let Some(first) = frz.iter().position(|f| f.0 == id && id != 0) else { return; };
        if !frz.iter().any(|f| f.0 == id && f.1 != frz[first].1) { return; }
        let rec = ld32(this + EN_REC);
        if rec == 0 { return; }
        let serial = ld16(rec + 0x1b6);
        let twins = &mut *core::ptr::addr_of_mut!(TWINS);
        let at = twins[..TWINS_N].iter().position(|t| t.0 == serial && t.1 == id);
        let new = match at { Some(i) => twins[i].2 != this, None => true };
        let i = match at {
            Some(i) => i,
            None => {
                if TWINS_N == twins.len() { return; }
                TWINS_N += 1;
                TWINS_N - 1
            }
        };
        twins[i] = (serial, id, this);
        let n = twins[..i].iter().filter(|t| t.1 == id).count();
        let mine = frz.iter().filter(|f| f.0 == id).nth(n).or_else(|| frz.iter().filter(|f| f.0 == id).last());
        let v = mine.map_or(0, |f| f.1);
        if (new || v == 0) && ROW_STATE[first] != v { frenzy_row(first, want, id, v); }
        if new {
            error!("Frenzy: monster {:#x} (em {:#x}, spawn serial {}) is number {} of its kind: state {}", this, id, serial, n + 1, v);
        }
    }
}

#[forge::hook(offset = 0xadb3c)]
fn enemy_update(this: u32, a1: u32, a2: u32, a3: u32) -> u32 {
    unsafe { frenzy_each(this); }
    original!(this, a1, a2, a3)
}

/// DE's row for its Apex Zinogre quest 11391, the first of its eight single Apex hunts in a row
unsafe fn apex_rows() -> u32 {
    unsafe {
        if APEX_ROWS != 0 { return APEX_ROWS; }
        APEX_ROWS = 1;
        if !forge::fs::file_exists(&alloc::format!("{}:{}", forge::fs::romfs::mount_point(), DE_APEX_ARC)) {
            error!("Apex: DE's Apex monsters are not installed");
            return 1;
        }
        let base = main_().wrapping_add(DE_GAP);
        // a module's header: the word at +4 is the offset of its "MOD0"
        let m = ld32(base + 4);
        if m >= 0x200000 || m & 3 != 0 || ld32(base + m) != u32::from_le_bytes(*b"MOD0") {
            error!("Apex: no module at {:#x} (main {:#x}): Apex monsters stay plain", base, main_());
            return 1;
        }
        error!("Apex: DE's module at {:#x} (main {:#x})", base, main_());
        let mut a = base + DE_RO.0;
        while a + 64 <= base + DE_RO.1 {
            if ld32(a) == 11391 && ld32(a + 4) == 0x0009_0339 && ld32(a + 8) == 11392 {
                APEX_ROWS = a;
                error!("Apex: DE's quest list found at {:#x}", a);
                return a;
            }
            a += 4;
        }
        error!("Apex: DE's quest list not found (another DE version?): Apex monsters stay plain");
        1
    }
}

/// the running quest's ID, read as DE reads it
unsafe fn running_quest() -> u32 {
    unsafe {
        let a = ld32(main_() + 0x188ae38);
        let id = if a != 0 { ld32(a + 0xd68) } else { 0 };
        if id != 0 { return id; }
        let q = ld32(main_() + QUEST_MGR);
        if q != 0 { ld32(q + 0xe0) } else { 0 }
    }
}

fn apex_sync() {
    unsafe {
        let id = running_quest();
        let want = if any(id) { id } else { 0 };
        let mut frz = [(0u16, 0u8); 5];
        if want != 0 {
            let q = ld32(main_() + QUEST_MGR);
            let qd = quest_data();
            // Frenzy: bits 10 + 2 k of the option field (maker: 1 from the start, 2 during the hunt)
            if qd != 0 && ld32(q + 0xe0) == want {
                let bits = ld32(qd + QD_OPTIONS);
                for k in 0..5u32 {
                    let em = ld16(qd + QD_BOSS + 14 * k);
                    let v = (bits >> (10 + 2 * k)) & 3;
                    // every boss, the ones with no Frenzy too: two of one ID can differ
                    if em != 0 { frz[k as usize] = (em, if v == 1 || v == 2 { v as u8 } else { 0 }); }
                }
            } else if DE_WRITTEN.0 == want {
                frz = DE_WRITTEN.1; // its data not at hand just now: as written
            }
        }
        if (want, frz) == DE_WRITTEN { return; }
        if want != DE_WRITTEN.0 { TWINS_N = 0; }
        let rows = apex_rows();
        DE_WRITTEN = (want, frz);
        if rows <= 1 { return; }
        let patches = &mut *core::ptr::addr_of_mut!(APEX_PATCH);
        for p in patches.iter_mut() { *p = None; } // dropping a patch puts DE's row back
        if want != 0 {
            for (i, p) in patches.iter_mut().enumerate() {
                let (em, state) = if i < 8 { (APEX_IDS[i], 9) } else { frz[i - 8] };
                let mut row = [0u8; 8];
                row[..4].copy_from_slice(&want.to_le_bytes());
                row[4..6].copy_from_slice(&em.to_le_bytes());
                row[6] = state;
                *p = Some(forge::patch::Patch::new(rows + 8 * i as u32, &row, true));
                if i >= 8 { ROW_STATE[i - 8] = state; }
            }
            frenzy_union();
        }
        error!("Apex / Frenzy: quest {}: DE's list {}, Frenzy {:?}", id, if want != 0 { "names it" } else { "restored" }, frz);
    }
}

/// the arc path builder 0x15339c(this, out, kind, p1, [sp] p2): kind 48 is a monster's archive. DE gives a frenzied
/// monster of the game's its own archive there, by its list: the rows must name this quest before that (the spawn is
/// too late)
#[forge::hook(offset = 0x15339c)]
fn arc_path(this: u32, out: u32, kind: u32, p1: u32, p2: u32) -> u32 {
    if kind == 48 {
        apex_sync();
        unsafe { frenzy_union(); }
    }
    original!(this, out, kind, p1, p2)
}

/// the spawn copy 0x6fb14(this, em, a2, spawn, [sp] a4, a5, a6): the monster's IDs, and from the spawn record (when
/// there is one) its bytes 0, 2..5 and position (byte 3 -> rec+0x5cb6, 0x6fc28); at its end slot 92. A code of ours
/// becomes 0 for the copy (put back after). Its first large monsters are logged (build 27 never saw a code here)
static mut SPAWN_SAID: u32 = 0;
#[forge::hook(offset = 0x6fb14)]
fn spawn_copy(this: u32, em: u32, a2: u32, spawn: u32, a4: u32, a5: u32, a6: u32) -> u32 {
    apex_sync();
    unsafe {
        for t in (*core::ptr::addr_of_mut!(TWINS)).iter_mut() {
            if t.2 == this { t.2 = 0; }
        }
        for t in (*core::ptr::addr_of_mut!(MOLTEN_TRIES)).iter_mut() {
            if t.0 == this { *t = (0, 0); }
        }
        let byte = if spawn != 0 { ld8(spawn + 3) } else { 0 };
        if em & 0x1000 == 0 && SPAWN_SAID < 16 {
            SPAWN_SAID += 1;
            info!("spawn: monster {:#x} em {:#x}, spawn record {:#x}, its byte 3 {:#x}", this, em & 0xffff, spawn, byte);
        }
        match if spawn != 0 { aura_code(em & 0xfff, byte) } else { None } {
            Some((game, _)) if game != byte => {
                st8(spawn + 3, game);
                let r = original!(this, em, a2, spawn, a4, a5, a6);
                st8(spawn + 3, byte);
                r
            }
            _ => original!(this, em, a2, spawn, a4, a5, a6),
        }
    }
}

/// Bloodbath Diablos (em 0x407) with Always Enraged, if the game did not start it in its last stage (stage rec+0x1bb
/// 4): what the game's own start does (0xd34dcc at 0xd351d4, thresholds 0xd3522c): stage 4, its parameters at
/// [this+0xcac0] +0x6c / +0x6d = 101 / 100 % HP (never leaves it), +0x6e / +0x6f / +0x70 = 1 (stages reached, last
/// roar done: the Lv3 look, 0xd39fc8), rec+0x1a8 |= 0x80000. Its stage update 0xd35b78 then locks its rage each frame
unsafe fn bloodbath_last_stage(this: u32, rec: u32) -> bool {
    unsafe {
        if ld32(this + EN_ID) & 0xfff != 0x407 || ld8(rec + 0x1bb) == 4 { return false; }
        let p = ld32(this + 0xcac0);
        if p == 0 { return false; }
        st8(rec + 0x1bb, 4);
        st8(p + 0x6c, 101);
        st8(p + 0x6d, 100);
        st8(p + 0x6e, 1);
        st8(p + 0x6f, 1);
        st8(p + 0x70, 1);
        st32(rec + 0x1a8, ld32(rec + 0x1a8) | 0x80000);
        true
    }
}

/// the rage countdown 0xc9818(this), every frame of every monster (0xc8ddc, from the update 0xadb3c). For a monster
/// with options: the first time, its record's byte 3 set back to the game's own when it holds a code, and Bloodbath's
/// last stage; with Always Enraged, on the machine that runs it: enraged as soon as it is in combat (0xbce6c(this, 1),
/// the state setter without the rage roar, as GU's own classes do it, 0xe5da18), and its rage time kept from running
/// out
const EM_MOLTEN: u32 = 0x220;
/// the times each Molten has been sent to the second enrage: a few, should the game not take it
static mut MOLTEN_TRIES: [(u32, u8); 4] = [(0, 0); 4];
static mut MOLTEN_NEXT: usize = 0;
unsafe fn molten_try(this: u32) -> bool {
    unsafe {
        let tries = &mut *core::ptr::addr_of_mut!(MOLTEN_TRIES);
        if let Some(t) = tries.iter_mut().find(|t| t.0 == this) {
            if t.1 >= 10 { return false; }
            t.1 += 1;
        } else {
            tries[MOLTEN_NEXT & 3] = (this, 1);
            MOLTEN_NEXT += 1;
        }
        true
    }
}

static mut MON_SEEN: [u32; 16] = [0; 16];
static mut MON_SEEN_N: usize = 0;
static mut RAGE_SAID: u32 = 0;
#[forge::hook(offset = 0xc9818)]
fn rage_tick(this: u32) {
    apex_sync();
    unsafe {
        let o = options_of(this);
        let rec = if o != 0 { ld32(this + EN_REC) } else { 0 };
        if rec != 0 {
            let serial = ld16(rec + 0x1b6) as u32;
            let key = this ^ (serial << 20);
            if !MON_SEEN.contains(&key) {
                MON_SEEN[MON_SEEN_N] = key;
                MON_SEEN_N = (MON_SEEN_N + 1) % MON_SEEN.len();
                let b = ld8(rec + REC_START);
                if b >= 0x80 { st8(rec + REC_START, 0); }
                info!("monster {:#x} (em {:#x}) Always Enraged: its record's byte 3 {:#x}{}, stage {}, rage {}, this game runs it: {}",
                    this, ld32(this + EN_ID) & 0xffff, b, if b >= 0x80 { " (set to 0)" } else { "" },
                    ld8(rec + 0x1bb), ld8(rec + REC_RAGE), ld8(this + EN_CONTROLLED) != 0);
            }
            if o & OPT_ENRAGED != 0 {
                if bloodbath_last_stage(this, rec) {
                    info!("Bloodbath Diablos {:#x}: put in its last stage (all red, rage locked)", this);
                }
                if ld8(this + EN_CONTROLLED) != 0 {
                    let mut rage = ld8(rec + REC_RAGE);
                    // Molten Tigrex (DE, 0x220) has a second rage above the first, level 2 (for others: tired). Held
                    // there: from the first rage, set the second; its time is held like the first's
                    if ld32(this + EN_ID) & 0xffff == EM_MOLTEN && (rage == 1 || rage == 2) {
                        if rage == 1 && molten_try(this) {
                            let set: SetRage = core::mem::transmute((main_() + 0xbce6c) as usize);
                            set(this, 2);
                            error!("Molten Tigrex {:#x}: set to his second enrage, level now {}, HP {}/{}", this,
                                ld8(rec + REC_RAGE), ld32(rec + 0x370), ld32(rec + 0x374));
                        }
                        rage = 1; // (the time of either is held below)
                    }
                    if rage == 1 {
                        let t = (rec + REC_RAGE_T) as usize as *mut f32;
                        if core::ptr::read_volatile(t) < RAGE_HOLD { core::ptr::write_volatile(t, RAGE_HOLD); }
                    } else if rage == 0 && ld8(rec + REC_ALERT) != 0 {
                        let set: SetRage = core::mem::transmute((main_() + 0xbce6c) as usize);
                        set(this, 1);
                        if RAGE_SAID < 24 {
                            RAGE_SAID += 1;
                            info!("monster {:#x} (Always Enraged): enraged, HP {}/{}", this, ld32(rec + 0x370), ld32(rec + 0x374));
                        }
                    }
                }
            }
        }
    }
    original!(this)
}

/// the tired gauge's gain 0xbcfc0(this, amount) (damage taken while enraged 0x98e3c, a timer 0xc8f18): full while
/// enraged, it turns the rage into tiredness. None for an Always Enraged monster
#[forge::hook(offset = 0xbcfc0)]
fn tired_gain(this: u32, amount: u32) {
    if options_of(this) & OPT_ENRAGED != 0 { return; }
    original!(this, amount)
}

// ---------------------------------------------------------------------------------------------------------------
// Carves below a monster's rank. A rank the monster has no carve table for holds a placeholder: one First-aid Med (item
// 1716) at 100 %. Our quests can bring a monster below its rank, so the placeholder gives First-aid Med+ (1717) there.
// Many monsters have a real table below their rank too, often with High Rank parts in the Low Rank one. For a
// Restricted Mode character every carve of a monster below the game's rank for it (in the running quest) gives
// First-aid Med+, and its break and capture rewards are none.
// 0x39ad9c loads a carve table (enemy\\hagi\\hagi_sN_emXXX_YY, its resource path at +8): the file's +4.. goes to the
// object's +0x68.., so the 80 entries {chance, count, item} at file +26 are at +0x82, their items at +0x84 + 4 k.
// ---------------------------------------------------------------------------------------------------------------
const FIRST_AID: u16 = 1716;
const FIRST_AID_PLUS: u16 = 1717;

// the game's monsters with no Low Rank quest: High and G Rank only, then G Rank only (event quests agree). The
// others have all three ranks. Of DE's monsters only Apex Seregios (845) has a real table below its quests' rank
const HIGH_UP: [u16; 35] = [
    4, 5, 7, 10, 21, 23, 33, 34, 36, 38, 42, 43, 44, 49, 50, 55, 58, 65, 67, 69, 70, 76, 86, 513, 514, 1026, 1042,
    1056, 1061, 1069, 1081, 1090, 1104, 1303, 1323,
];
const G_ONLY: [u16; 14] = [
    12, 13, 88, 269, 525, 845, 1031, 1044, 1103, 1105, 1106, 1107, 1343, 1351,
];

/// whether monster em is below the game's rank for it in the running quest, for a Restricted Mode character
fn held_back(em: u16) -> bool {
    let lowest = if G_ONLY.contains(&em) { 2 } else if HIGH_UP.contains(&em) { 1 } else { return false; };
    if quest_data() == 0 || !restricted::on() { return false; }
    let tier: extern "C" fn(u32) -> u32 = unsafe { core::mem::transmute((main_() + 0x3a8d68) as usize) };
    let rank = match tier(unsafe { ld32(main_() + QUEST_MGR) }) { 5 => 2, 3 => 1, _ => 0 };
    rank < lowest
}

/// the monster of a carve table (its resource path …hagi_sN_emXXX_YY): YY << 8 | XXX
unsafe fn carve_monster(table: u32) -> Option<u16> {
    let mut path = [0u8; 0x40];
    for (i, c) in path.iter_mut().enumerate() { *c = unsafe { ld8(table + 8 + i as u32) }; }
    let at = path.windows(6).position(|w| w == b"hagi_s")?;
    let p = path.get(at + 6..at + 16)?; // "N_emXXX_YY"
    if &p[1..4] != b"_em" || p[7] != b'_' { return None; }
    let number = |s: &[u8]| s.iter().try_fold(0u16, |n, &c| c.is_ascii_digit().then(|| n * 10 + (c - b'0') as u16));
    Some(number(&p[8..10])? << 8 | number(&p[4..7])?)
}

static mut HELD_SAID: (u32, u16) = (0, 0); // (quest data, monster): said once

#[forge::hook(offset = 0x39ad9c)]
fn carve_load(table: u32, stream: u32) -> u32 {
    let ok = original!(table, stream);
    if ok & 0xff != 0 {
        unsafe {
            let em = carve_monster(table);
            let all = em.is_some_and(held_back);
            for k in 0..80 {
                let a = table + 0x84 + 4 * k;
                let item = ld16(a);
                // (a list ends with ffff 0000, no item)
                if item == FIRST_AID || all && item != 0 && ld16(a - 2) != 0xffff { st16(a, FIRST_AID_PLUS); }
            }
            if all && HELD_SAID != (quest_data(), em.unwrap_or(0)) {
                HELD_SAID = (quest_data(), em.unwrap_or(0));
                error!("restricted mode: monster {} is below its rank in this quest: First-aid Med+ carves", HELD_SAID.1);
            }
        }
    }
    ok
}

/// 0x3a3874(quest, em) -> the monster's break and capture rewards at the quest's rank, 0 = none (its one caller,
/// 0x3829a0, checks). None for a Restricted Mode character's monster below its rank
#[forge::hook(offset = 0x3a3874)]
fn break_rewards(quest: u32, em: u32) -> u32 {
    let found = original!(quest, em);
    if found != 0 && held_back(em as u16) { return 0; }
    found
}

struct CustomQuests;
#[forge::plugin]
impl forge::Plugin for CustomQuests {
    const NAME: &'static str = "Custom Quests";
    fn new() -> Self {
        let m = main_();
        forge::install_hook!(m, board_build);
        forge::install_hook!(m, board_put);
        forge::install_hook!(m, qlist);
        forge::install_hook!(m, qcount);
        forge::install_hook!(m, rank_tabs);
        forge::install_hook!(m, msg);
        forge::install_hook!(m, qg_parse);
        forge::install_hook!(m, load_filter);
        forge::install_hook!(m, tab_row);
        forge::install_hook!(m, quest_open);
        forge::install_hook!(m, quest_open_script);
        forge::install_hook!(m, list_header);
        forge::install_hook!(m, cleared_get);
        forge::install_hook!(m, seen_get);
        forge::install_hook!(m, cleared_set);
        forge::install_hook!(m, event_image);
        forge::install_hook!(m, image_send);
        forge::install_hook!(m, image_received);
        forge::install_hook!(m, online_quest);
        forge::install_hook!(m, seen_set);
        forge::install_hook!(m, ace_lookup);
        forge::install_hook!(m, arena_result);
        forge::install_hook!(m, quest_data_same);
        forge::install_hook!(m, image_check);
        forge::install_hook!(m, spawn_copy);
        forge::install_hook!(m, arc_path);
        forge::install_hook!(m, enemy_update);
        forge::install_hook!(m, rage_tick);
        forge::install_hook!(m, tired_gain);
        forge::install_hook!(m, counter_menu);
        forge::install_hook!(m, counter_state);
        forge::install_hook!(m, counter_draw);
        forge::install_hook!(m, quest_lookup);
        forge::install_hook!(m, carve_load);
        forge::install_hook!(m, break_rewards);
        info!("Custom Quest 1.8 (build 61): Custom Quest tabs in the Hub, Arena quests, Surprise quests, Always Enraged, Campaigns, First-aid Med+ carves, Restricted Mode");
        campaign::load(); // first: its quests in custom quest slots are not custom quests
        find_installed();
        campaign::report();
        restricted::load();
        recents::install();
        extras::install(); // after the list: what goes in depends on it
        Self
    }
}


// ---------------------------------------------------------------------------------------------------------------
// Cleared / seen flags of our quests. The game keeps them as bit maps indexed by the quest's place in the quest list:
// save + 0x42c (cleared, 0x100 bytes = 2048 quests, 0x523da4 / 0x523f30) and save + 0x52c (seen, 0x523d00 /
// 0x523e44). Ours sit at 2048 + slot, past both maps, so the game's own functions would read and write the wrong map.
// They are kept here instead, per hunter, in savedata:/custom_quest_flags.bin. The file is the one build 20 reads
// ('CQF2': records of 700 slots, then 700 serials), with the Arena slots after it ('CQX1': per record the maps' bytes
// 88..99, then the serials of slots 700..799), so build 20 still reads its part (and drops the rest when it writes).
// ---------------------------------------------------------------------------------------------------------------
const NBYTES: usize = ((QG_SLOTS as usize) + 7) / 8;
const KEYLEN: usize = 32;
const MAXREC: usize = 16;
const RECLEN: usize = KEYLEN + 2 * NBYTES;
/// build 20's part: 700 slots
const V2_SLOTS: usize = 700;
const V2_BYTES: usize = (V2_SLOTS + 7) / 8;
const V2_REC: usize = KEYLEN + 2 * V2_BYTES;
const X_BYTES: usize = NBYTES - V2_BYTES;

static mut CUR_KEY: [u8; KEYLEN] = [0xff; KEYLEN];
static mut CUR_OK: bool = false;
static mut FLAGS: [[u8; NBYTES]; 2] = [[0; NBYTES]; 2];
static mut FILE: [[u8; RECLEN]; MAXREC] = [[0; RECLEN]; MAXREC];
static mut FILE_N: usize = 0;
static mut FILE_READ: bool = false;
/// the serial of the quest each slot's flags belong to (CQF2; a CQF1 file: all 0)
static mut KEPT: [u32; QG_SLOTS as usize] = [0; QG_SLOTS as usize];
/// the file needs writing (serials changed) once a hunter is known
static mut FILE_DIRTY: bool = false;

fn file_path() -> alloc::string::String { alloc::format!("{}:/custom_quest_flags.bin", forge::fs::savedata::mount_point()) }

/// the hunter's key: their name, UTF-16, from the guild card (save manager [[main+0x1838dac]] + 0x3834c, name at
/// + 0x20, ends at a zero), zero padded to 32 bytes
unsafe fn user() -> u32 { unsafe { let pp = ld32(main_() + 0x183_8d88); if pp == 0 { 0 } else { ld32(pp) } } }
unsafe fn hunter_key(key: &mut [u8; KEYLEN]) -> bool {
    unsafe {
        let pp = ld32(main_() + 0x183_8dac); if pp == 0 { return false; }
        let mgr = ld32(pp); if mgr == 0 { return false; }
        let card = ld32(mgr + 0x3834c); if card == 0 { return false; }
        let name = card + 0x20;
        let mut k = 0usize;
        while k + 1 < KEYLEN {
            let (a, b) = (ld8(name + k as u32), ld8(name + k as u32 + 1));
            if a == 0 && b == 0 { break; }
            key[k] = a; key[k + 1] = b; k += 2;
        }
        k > 0
    }
}
/// records of test builds 7..14, keyed by the user data's first bytes (a vtable: 48 af 96 01): taken over by the
/// first hunter seen without a record of their own
fn legacy(k: &[u8]) -> bool { k[0] == 0x48 && k[1] == 0xaf && k[2] == 0x96 && k[3] == 0x01 }

unsafe fn read_file() {
    unsafe {
        if FILE_READ { return; }
        FILE_READ = true;
        let mounted = forge::fs::savedata::mount();
        if let Some(b) = forge::fs::read(&file_path()) {
            if b.len() >= 8 && (&b[0..4] == b"CQF1" || &b[0..4] == b"CQF2") {
                let n = (u32::from_le_bytes([b[4], b[5], b[6], b[7]]) as usize).min(MAXREC);
                let all = u32::from_le_bytes([b[4], b[5], b[6], b[7]]) as usize;
                for i in 0..n {
                    let o = 8 + i * V2_REC;
                    if o + V2_REC <= b.len() {
                        FILE[i][..KEYLEN].copy_from_slice(&b[o..o + KEYLEN]);
                        FILE[i][KEYLEN..KEYLEN + V2_BYTES].copy_from_slice(&b[o + KEYLEN..o + KEYLEN + V2_BYTES]);
                        FILE[i][KEYLEN + NBYTES..KEYLEN + NBYTES + V2_BYTES].copy_from_slice(&b[o + KEYLEN + V2_BYTES..o + V2_REC]);
                        FILE_N = i + 1;
                    }
                }
                if &b[0..4] == b"CQF2" {
                    let o = 8 + all * V2_REC;
                    for k in 0..V2_SLOTS {
                        let p = o + 4 * k;
                        if p + 4 <= b.len() { KEPT[k] = u32::from_le_bytes([b[p], b[p + 1], b[p + 2], b[p + 3]]); }
                    }
                    // the Arena slots' part, when there is one
                    let x = o + 4 * V2_SLOTS;
                    if x + 8 <= b.len() && &b[x..x + 4] == b"CQX1" {
                        let xn = u32::from_le_bytes([b[x + 4], b[x + 5], b[x + 6], b[x + 7]]) as usize;
                        for i in 0..xn.min(FILE_N) {
                            let q = x + 8 + i * 2 * X_BYTES;
                            if q + 2 * X_BYTES <= b.len() {
                                FILE[i][KEYLEN + V2_BYTES..KEYLEN + NBYTES].copy_from_slice(&b[q..q + X_BYTES]);
                                FILE[i][KEYLEN + NBYTES + V2_BYTES..].copy_from_slice(&b[q + X_BYTES..q + 2 * X_BYTES]);
                            }
                        }
                        let ko = x + 8 + xn * 2 * X_BYTES;
                        for k in V2_SLOTS..QG_SLOTS as usize {
                            let p = ko + 4 * (k - V2_SLOTS);
                            if p + 4 <= b.len() { KEPT[k] = u32::from_le_bytes([b[p], b[p + 1], b[p + 2], b[p + 3]]); }
                        }
                    }
                }
            }
            info!("flags file read: {} hunter(s)", FILE_N);
        } else {
            info!("flags file: none yet");
        }
        if mounted { forge::fs::savedata::unmount(); }
        // a quest that is not the one a slot's flags were kept for: those flags go, for every hunter
        let mut changed = 0;
        for k in 0..QG_SLOTS as usize {
            if INSTALLED[k >> 3] >> (k & 7) & 1 == 0 || SERIAL[k] == KEPT[k] { continue; }
            let mut had = false;
            for i in 0..FILE_N {
                for m in 0..2 {
                    let o = KEYLEN + m * NBYTES + (k >> 3);
                    if FILE[i][o] >> (k & 7) & 1 != 0 { had = true; FILE[i][o] &= !(1 << (k & 7)); }
                }
            }
            if had && changed < 40 { info!("quest {}: a new quest (serial {:08x}, flags kept for {:08x}): its clear and NEW flags start over", slot_id(k as u32), SERIAL[k], KEPT[k]); }
            KEPT[k] = SERIAL[k];
            changed += 1;
        }
        if changed > 0 { FILE_DIRTY = true; }
    }
}

/// make FLAGS the current hunter's
unsafe fn sync() -> bool {
    unsafe {
        let mut key = [0u8; KEYLEN];
        if !hunter_key(&mut key) { return false; }
        if CUR_OK && key == CUR_KEY { return true; }
        read_file();
        CUR_KEY = key; CUR_OK = true;
        FLAGS = [[0; NBYTES]; 2];
        let mut found = false;
        for i in 0..FILE_N {
            if FILE[i][..KEYLEN] == key {
                FLAGS[0].copy_from_slice(&FILE[i][KEYLEN..KEYLEN + NBYTES]);
                FLAGS[1].copy_from_slice(&FILE[i][KEYLEN + NBYTES..]);
                found = true;
            }
        }
        if !found {
            for i in 0..FILE_N {
                if legacy(&FILE[i]) {
                    FLAGS[0].copy_from_slice(&FILE[i][KEYLEN..KEYLEN + NBYTES]);
                    FLAGS[1].copy_from_slice(&FILE[i][KEYLEN + NBYTES..]);
                    FILE[i][..KEYLEN].copy_from_slice(&key);
                    found = true;
                    info!("flags: the test builds' record is this hunter's now");
                    write_file();
                    break;
                }
            }
        }
        if FILE_DIRTY { FILE_DIRTY = false; write_file(); }
        let name: alloc::string::String = key.chunks(2).take_while(|c| c[0] != 0 || c[1] != 0)
            .map(|c| char::from_u32(u16::from_le_bytes([c[0], c[1]]) as u32).unwrap_or('?')).collect();
        info!("flags: hunter '{}' ({})", name, if found { "record found" } else { "new record" });
        true
    }
}

type FsCreate = extern "C" fn(*const u8, u64) -> u32;
type FsOpen = extern "C" fn(*mut u32, *const u8, i32) -> u32;
type FsSetSize = extern "C" fn(u32, u64) -> u32;
type FsWrite = extern "C" fn(u32, u64, *const u8, u32, *const u32) -> u32;
type FsHandle = extern "C" fn(u32) -> u32;
type FsCommit = extern "C" fn(*const u8) -> u32;

/// a whole file written to the save data, with the game's own nn::fs (its GOT entries)
unsafe fn save_bytes(file: &str, buf: &[u8]) {
    unsafe {
        // the game's own nn::fs (its GOT entries)
        let m = main_();
        let create: FsCreate = core::mem::transmute(ld32(m + 0x183_827c) as usize);
        let open: FsOpen = core::mem::transmute(ld32(m + 0x183_8280) as usize);
        let setsize: FsSetSize = core::mem::transmute(ld32(m + 0x183_8284) as usize);
        let write: FsWrite = core::mem::transmute(ld32(m + 0x183_8260) as usize);
        let flush: FsHandle = core::mem::transmute(ld32(m + 0x183_8264) as usize);
        let close: FsHandle = core::mem::transmute(ld32(m + 0x183_8268) as usize);
        let commit: FsCommit = core::mem::transmute(ld32(m + 0x183_8580) as usize);
        let mut path = alloc::string::String::from(file).into_bytes(); path.push(0);
        let mut mp = alloc::string::String::from(forge::fs::savedata::mount_point()).into_bytes(); mp.push(0);
        let mounted = forge::fs::savedata::mount();
        if !forge::fs::file_exists(file) { let r = create(path.as_ptr(), buf.len() as u64); if r != 0 { warn!("{}: create {:#x}", file, r); } }
        let mut h: u32 = 0;
        let r = open(&mut h, path.as_ptr(), 2 | 4);
        if r == 0 {
            let opt: u32 = 1;
            let r1 = setsize(h, buf.len() as u64);
            let r2 = write(h, 0, buf.as_ptr(), buf.len() as u32, &opt);
            let _ = flush(h);
            close(h);
            let r3 = commit(mp.as_ptr());
            info!("{} written ({} bytes): size {:#x} write {:#x} commit {:#x}", file, buf.len(), r1, r2, r3);
        } else {
            warn!("{}: open {:#x}", file, r);
        }
        if mounted { forge::fs::savedata::unmount(); }
    }
}

unsafe fn write_file() {
    unsafe {
        // the current hunter's record into FILE
        let mut idx = FILE_N;
        for i in 0..FILE_N { if FILE[i][..KEYLEN] == CUR_KEY { idx = i; } }
        if idx == FILE_N { if FILE_N == MAXREC { idx = 0; } else { FILE_N += 1; } }
        FILE[idx][..KEYLEN].copy_from_slice(&CUR_KEY);
        FILE[idx][KEYLEN..KEYLEN + NBYTES].copy_from_slice(&FLAGS[0]);
        FILE[idx][KEYLEN + NBYTES..].copy_from_slice(&FLAGS[1]);
        let mut buf = alloc::vec::Vec::with_capacity(16 + FILE_N * RECLEN + 4 * QG_SLOTS as usize);
        buf.extend_from_slice(b"CQF2");
        buf.extend_from_slice(&(FILE_N as u32).to_le_bytes());
        for i in 0..FILE_N {
            buf.extend_from_slice(&FILE[i][..KEYLEN + V2_BYTES]);
            buf.extend_from_slice(&FILE[i][KEYLEN + NBYTES..KEYLEN + NBYTES + V2_BYTES]);
        }
        for k in 0..V2_SLOTS { buf.extend_from_slice(&KEPT[k].to_le_bytes()); }
        buf.extend_from_slice(b"CQX1");
        buf.extend_from_slice(&(FILE_N as u32).to_le_bytes());
        for i in 0..FILE_N {
            buf.extend_from_slice(&FILE[i][KEYLEN + V2_BYTES..KEYLEN + NBYTES]);
            buf.extend_from_slice(&FILE[i][KEYLEN + NBYTES + V2_BYTES..]);
        }
        for k in V2_SLOTS..QG_SLOTS as usize { buf.extend_from_slice(&KEPT[k].to_le_bytes()); }
        save_bytes(&file_path(), &buf);
    }
}

unsafe fn get_flag(map: usize, id: u32) -> u32 {
    unsafe { if !sync() { return 0; } let s = slot(id) as usize; ((FLAGS[map][s >> 3] >> (s & 7)) & 1) as u32 }
}

unsafe fn set_flag(map: usize, id: u32, on: bool) {
    unsafe {
        if !sync() { return; }
        let s = slot(id) as usize;
        let old = FLAGS[map][s >> 3];
        let new = if on { old | 1 << (s & 7) } else { old & !(1 << (s & 7)) };
        if new == old { return; }
        FLAGS[map][s >> 3] = new;
        info!("quest {}: {} {}", id, if map == 0 { "cleared" } else { "seen" }, on);
        write_file();
    }
}

/// cleared? 0x523da4(map, id)
#[forge::hook(offset = 0x523da4)]
fn cleared_get(map: u32, id: u32) -> u32 {
    if cquest::is(id) { return unsafe { cquest::get_flag(0, id) }; }
    if ours(id) { return unsafe { get_flag(0, id) }; }
    original!(map, id)
}

/// seen? 0x523d00(map, id) (its map at +0x100)
#[forge::hook(offset = 0x523d00)]
fn seen_get(map: u32, id: u32) -> u32 {
    if cquest::is(id) { return unsafe { cquest::get_flag(1, id) }; }
    if ours(id) { return unsafe { get_flag(1, id) }; }
    original!(map, id)
}

/// cleared := v == 1, 0x523f30(map, id, v)
#[forge::hook(offset = 0x523f30)]
fn cleared_set(map: u32, id: u32, v: u32) -> u32 {
    if cquest::is(id) { unsafe { cquest::set_flag(0, id, v == 1) }; return 0; }
    if ours(id) { unsafe { set_flag(0, id, v == 1) }; return 0; }
    original!(map, id, v)
}

/// seen := v == 1, 0x523e44(map, id, v)
#[forge::hook(offset = 0x523e44)]
fn seen_set(map: u32, id: u32, v: u32) -> u32 {
    if cquest::is(id) { unsafe { cquest::set_flag(1, id, v == 1) }; return 0; }
    if ours(id) { unsafe { set_flag(1, id, v == 1) }; return 0; }
    original!(map, id, v)
}

