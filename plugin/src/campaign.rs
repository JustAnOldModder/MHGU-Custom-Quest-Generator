//! Campaigns (build 46): a "Campaign" button under Hunt of the Day Quests at the Hub's quest counter. It opens the
//! ranks (HR1-HR7, G1-G4, EX) of the campaign being played, a rank its quests. The maker keeps any number of campaigns;
//! the one marked "active" is shown. The others' quests stay registered (a friend's quest of one can be joined and
//! its progress kept). The rank list is the counter's own rank screen with our own buttons (eight rows), the quests
//! its own quest list. A rank opens once the ranks before
//! it are passed (their Urgent Quest cleared), a rank's Urgent Quest once its Key Quests are cleared, by the hunter's
//! own cleared flags. The rank list shows eight ranks at once: with more open, going past the bottom or the top
//! button moves the window by one (the game's cursor wraps there, and `scroll` catches it).
//!
//! A Surprise campaign's quests show only what their q%07d.secret files hold until the hunter has played them
//! (cquest.rs).
//!
//! loc/arc/quest/campaigns.txt (the maker's, in its mod folder):
//!   campaign My Campaign
//!   slot 0                             (the campaign's number: its progress is kept under it)
//!   active                             (the campaign the game shows; none: the first)
//!   surprise                           (its quests stay hidden until played)
//!   HR1 K1090060@0 K1090061@1 U1090062@2   (K = key quest, U = urgent quest, no letter = any other quest;
//!   G1 U1060000@140                        ID@n: the quest at that ID is the campaign's quest n, rank x 20 + place)
//! The quests are campaign quests (cquest.rs). Without "@n" (earlier versions): a campaign ID of its own, or a custom
//! quest's ID (it is then left off the custom boards).
//!
//! The counter (0x781e60 runs it, 0x782af8 draws it): state +0x3c (1 main menu, 2 rank screen, 5 quest list) and its
//! step +0x3d; main menu cursor +0x134c, button codes +0x11ad; rank screen: kind +0x95, button count +0x9c, codes
//! +0x9d, cursor +0x1370. The GUI (0x65cb3c(counter, 2)) has eight button rows; the main menu uses five (DE six).

use super::*;
use alloc::vec::Vec;

const PRESS_A: u32 = 0x2000;
/// the eight button rows of the counter's screen
const ROWS: [u32; 8] = [8, 9, 10, 11, 12, 13, 14, 24];
const LABELS: [&[u8]; 12] = [b"HR1\0", b"HR2\0", b"HR3\0", b"HR4\0", b"HR5\0", b"HR6\0", b"HR7\0", b"G1\0", b"G2\0", b"G3\0", b"G4\0", b"EX\0"];
const HR_RANKS: usize = 7;
const MAX_LIST: usize = 100;
const HELP_MAIN: u32 = 0x7f00;
const HELP_RANKS: u32 = 0x7f02;

const KEY: u8 = 1;
const URGENT: u8 = 2;

struct Campaign { name: Vec<u8>, number: u32, active: bool, surprise: bool, ranks: [Vec<(u32, u8)>; 12] }

static mut CAMPAIGNS: Vec<Campaign> = Vec::new();
/// the screen we are on: 0 the game's own, 2 the campaign's ranks, 3 a rank's quest list
static mut MODE: u8 = 0;
static mut CAMP: usize = 0;
/// Surprise quests hidden until played
static mut SECRET: usize = 0;
/// the help text of the rank screen, with the campaign's name
static mut RANKS_HELP: Vec<u8> = Vec::new();
/// the open ranks; the screen's eight buttons show them from TOP on
static mut OPEN: [u8; 12] = [0; 12];
static mut OPENS: usize = 0;
static mut TOP: usize = 0;
/// the rank of each button of our screen
static mut ENTRY: [u8; 8] = [0; 8];
static mut ENTRIES: usize = 0;
/// the crowns of our buttons (2: all cleared)
static mut BADGES: [u8; 8] = [0; 8];
static mut LIST: [[u32; MAX_LIST]; 8] = [[0; MAX_LIST]; 8];
/// our button's place in the main menu (0xff: not there) and the counter it is in
static mut MAIN: u32 = 0xff;
static mut COUNTER: u32 = 0;

fn campaigns() -> &'static [Campaign] { unsafe { &*core::ptr::addr_of!(CAMPAIGNS) } }

pub fn load() {
    let root = forge::fs::romfs::mount_point();
    let Some(b) = forge::fs::read(&alloc::format!("{}:/nativeNX/loc/arc/quest/campaigns.txt", root)) else { info!("campaigns: no campaigns.txt"); return; };
    let text = core::str::from_utf8(&b).unwrap_or("");
    let list = unsafe { &mut *core::ptr::addr_of_mut!(CAMPAIGNS) };
    for line in text.trim_start_matches('\u{feff}').lines() {
        let line = line.trim();
        if line.starts_with('#') { continue; }
        if let Some(name) = line.strip_prefix("campaign ") {
            // (the game reads a text starting with '<' as a formatting code: no '<')
            let mut name: Vec<u8> = name.trim().bytes().filter(|&c| c != 0 && c != b'<').collect();
            name.push(0);
            list.push(Campaign { name, number: 0, active: false, surprise: false, ranks: core::array::from_fn(|_| Vec::new()) });
            continue;
        }
        let Some(c) = list.last_mut() else { continue; };
        if line == "surprise" { c.surprise = true; continue; }
        if line == "active" { c.active = true; continue; }
        if let Some(n) = line.strip_prefix("slot ") { c.number = n.trim().parse().unwrap_or(u32::MAX); continue; }
        let mut words = line.split('#').next().unwrap_or("").split_whitespace();
        let Some(rank) = words.next().and_then(|w| LABELS.iter().position(|l| &l[..l.len() - 1] == w.as_bytes())) else { continue; };
        for w in words {
            let (kind, rest) = match w.as_bytes()[0] { b'K' => (KEY, &w[1..]), b'U' => (URGENT, &w[1..]), _ => (0, w) };
            let (digits, at) = match rest.split_once('@') { Some((d, n)) => (d, Some(n.parse::<u32>().ok())), None => (rest, None) };
            if let Ok(id) = digits.parse::<u32>() {
                if c.ranks[rank].len() < MAX_LIST {
                    c.ranks[rank].push((id, kind));
                    let place = match at { Some(n) => n.and_then(|n| cquest::place_of(c.number, n)), None => cquest::own_id_place(id) };
                    if let Some(p) = place { cquest::register(id, p, rank >= HR_RANKS); }
                }
            }
        }
    }
    let mut secret = 0;
    for q in list.iter().filter(|c| c.surprise).flat_map(|c| c.ranks.iter().flatten()) {
        if cquest::make_secret(q.0) { secret += 1; }
    }
    let playing = list.iter().position(|c| c.active).unwrap_or(0);
    unsafe { CAMP = playing; SECRET = secret; }
}

/// once the custom quests are found too (a campaign can list one of them)
pub fn report() {
    let list = campaigns();
    if list.is_empty() { return; }
    let quests: usize = list.iter().map(|c| c.ranks.iter().map(|r| r.len()).sum::<usize>()).sum();
    let missing = list.iter().flat_map(|c| c.ranks.iter().flatten()).filter(|q| !have(q.0)).count();
    unsafe { error!("campaigns: playing campaign {} of {}", CAMP + 1, list.len()); }
    error!("campaigns: {} loaded, {} quests ({} not installed, {} hidden until played)", list.len(), quests, missing, unsafe { SECRET });
}

/// whether a quest belongs to a campaign (then it is not listed with the custom quests)
pub fn has_quest(id: u32) -> bool {
    campaigns().iter().any(|c| c.ranks.iter().flatten().any(|q| q.0 == id))
}

// -- what the hunter may see ------------------------------------------------------------------------------------

unsafe fn cleared(id: u32) -> bool {
    unsafe {
        let m = main_();
        let pp = ld32(m + 0x183_8d88);
        if pp == 0 { return false; }
        let save = ld32(pp);
        if save == 0 { return false; }
        let f: extern "C" fn(u32, u32) -> u32 = core::mem::transmute((m + 0x523da4) as usize);
        f(save + 0x42c, id) == 1
    }
}

/// every quest of one kind in a rank cleared (true when it has none)
unsafe fn all_cleared(r: &[(u32, u8)], kind: u8) -> bool {
    r.iter().filter(|q| q.1 == kind && have(q.0)).all(|q| unsafe { cleared(q.0) })
}

/// a rank is passed once its Urgent Quest is cleared (without one: its Key Quests)
unsafe fn passed(r: &[(u32, u8)]) -> bool {
    unsafe { if r.iter().any(|q| q.1 == URGENT && have(q.0)) { all_cleared(r, URGENT) } else { all_cleared(r, KEY) } }
}

unsafe fn rank_open(c: &Campaign, r: usize) -> bool {
    c.ranks[r].iter().any(|q| have(q.0)) && c.ranks[..r].iter().all(|p| unsafe { passed(p) })
}

/// the quests a rank shows now, into `out`; how many
unsafe fn visible(c: &Campaign, r: usize, out: &mut [u32; MAX_LIST]) -> usize {
    unsafe {
        let rank = &c.ranks[r];
        let keys = all_cleared(rank, KEY);
        let mut n = 0;
        for &(id, kind) in rank.iter() {
            if have(id) && (kind != URGENT || keys) && n < MAX_LIST { out[n] = id; n += 1; }
        }
        n
    }
}

unsafe fn crown(quests: &mut dyn Iterator<Item = &(u32, u8)>) -> u8 {
    let mut any = false;
    for q in quests {
        if !have(q.0) { continue; }
        any = true;
        if !unsafe { cleared(q.0) } { return 0; }
    }
    if any { 2 } else { 0 }
}

// -- our two screens --------------------------------------------------------------------------------------------

unsafe fn put(entry: u8, badge: u8) {
    unsafe {
        if ENTRIES < 8 { ENTRY[ENTRIES] = entry; BADGES[ENTRIES] = badge; ENTRIES += 1; }
    }
}

/// the ranks the hunter has reached, and the first eight as buttons; the help text says when there are more
unsafe fn fill_ranks() {
    unsafe {
        OPENS = 0;
        let Some(c) = campaigns().get(CAMP) else { show(0); return; };
        for r in 0..LABELS.len() {
            if rank_open(c, r) { OPEN[OPENS] = r as u8; OPENS += 1; }
        }
        show(0);
        let help = &mut *core::ptr::addr_of_mut!(RANKS_HELP);
        help.clear();
        help.reserve(256); // (the game keeps the pointer: never moved)
        help.extend_from_slice(&c.name[..c.name.len() - 1]);
        help.extend_from_slice(if OPENS > 8 { b"\r\nUp and down scroll through all the ranks.\0" }
            else { b"\r\nClear a rank's Urgent Quest to open the next.\0" });
    }
}

/// the buttons from open rank `top` on
unsafe fn show(top: usize) {
    unsafe {
        TOP = top;
        ENTRIES = 0;
        BADGES = [0; 8];
        let Some(c) = campaigns().get(CAMP) else { return; };
        for k in top..OPENS.min(top + 8) {
            let r = OPEN[k] as usize;
            put(r as u8, crown(&mut c.ranks[r].iter()));
        }
    }
}

/// after a frame of the rank screen in which the cursor was on `before`: past the bottom or the top button (it wraps
/// there) the buttons move on by one, and past the last or first open rank it goes round
unsafe fn scroll(counter: u32, before: u32) {
    unsafe {
        if OPENS <= 8 || ENTRIES != 8 { return; }
        let cur = counter + 0x1370;
        let now = cursor_sel(cur);
        let last = OPENS - 8;
        let (top, sel) = if before == 7 && now == 0 {
            if TOP < last { (TOP + 1, 7) } else { (0, 0) }
        } else if before == 0 && now == 7 {
            if TOP > 0 { (TOP - 1, 0) } else { (last, 7) }
        } else {
            return;
        };
        show(top);
        st8(cur + 0xd, sel);
        st8(counter + 0x11b4, sel);
    }
}

unsafe fn label(k: usize) -> *const u8 {
    unsafe { LABELS.get(ENTRY[k] as usize).map_or(b"\0".as_ptr(), |l| l.as_ptr()) }
}

unsafe fn sound(a: u32, id: u32) {
    let f: extern "C" fn(u32, u32) -> u32 = unsafe { core::mem::transmute((main_() + 0x54f260) as usize) };
    f(a, id);
}
unsafe fn confirm_sound() { unsafe { sound(1, 0x9a) } }
unsafe fn no_sound() { unsafe { sound(0, 3) } }

/// the help box at the bottom (its text comes from the message getter: `help_text`)
unsafe fn help(id: u32) {
    let f: extern "C" fn(u32, u32, u32, u32, u32, u32) -> u32 = unsafe { core::mem::transmute((main_() + 0x65e5bc) as usize) };
    f(4, 1, 1, id, 0, 0);
}

pub fn help_text(index: u32) -> Option<&'static [u8]> {
    match index {
        HELP_MAIN => Some(b"Show the campaign's quests.\0"),
        HELP_RANKS => unsafe { let h = &*core::ptr::addr_of!(RANKS_HELP); if h.is_empty() { None } else { Some(&h[..]) } },
        _ => None,
    }
}

/// a cursor of the game's (0x54edec(cursor, count, wrap, keep position))
unsafe fn cursor_init(cur: u32, n: u32, keep: u32) {
    let f: extern "C" fn(u32, u32, u32, u32) -> u32 = unsafe { core::mem::transmute((main_() + 0x54edec) as usize) };
    f(cur, n, 1, keep);
}
/// position + page * rows
unsafe fn cursor_sel(cur: u32) -> u32 {
    unsafe { ld8(cur + 0xd) as u32 + ld16(cur + 0x10) as u32 * ld8(cur + 0xe) as u32 }
}

/// our buttons on the counter's rank screen, as its builder 0x783b48 lays it out. Kind 4 with codes below 10 makes
/// the confirm check (0x784964) take the list code + 1 with no progress test.
unsafe fn open_screen(counter: u32, sel: u32) {
    unsafe {
        let n = ENTRIES as u32;
        st8(counter + 0x95, 4);
        st8(counter + 0x9c, n as u8);
        for k in 0..8u32 { st8(counter + 0x9d + k, if k < n { k as u8 } else { 0xff }); }
        let sel = if sel < n { sel } else { 0 };
        cursor_init(counter + 0x1370, n, 0);
        st8(counter + 0x137d, sel as u8);
        st8(counter + 0x11b4, sel as u8);
        st16(counter + 0x3c, 2); // the rank screen, from its first step
    }
}

/// the buttons of our screens, over the game's rank buttons (the tab row hook drew `ENTRIES` of them)
pub unsafe fn label_buttons(gui: u32) {
    unsafe {
        let text: extern "C" fn(u32, u32, u32, *const u8) -> u32 = core::mem::transmute((main_() + 0x56ea08) as usize);
        for k in 0..ENTRIES.min(8) {
            text(gui, ROWS[k], 2, label(k));
            text(gui, ROWS[k], 3, b"\0".as_ptr());
        }
    }
}

/// on our two screens: how many buttons and their crowns
pub fn screen_buttons() -> Option<(u32, *const u8)> {
    unsafe { if MODE != 0 { Some((ENTRIES as u32, core::ptr::addr_of!(BADGES) as *const u8)) } else { None } }
}

/// every campaign quest the hunter can choose now, rank by rank
pub unsafe fn each_open(f: &mut dyn FnMut(u32)) {
    unsafe {
        let Some(c) = campaigns().get(CAMP) else { return; };
        let mut out = [0u32; MAX_LIST];
        for r in 0..LABELS.len() {
            if rank_open(c, r) {
                let n = visible(c, r, &mut out);
                for &id in &out[..n] { f(id); }
            }
        }
    }
}

/// the quest list of rank button `list` - 1 (the game asks list code + 1), while we are in a campaign
pub unsafe fn list(list: u32) -> Option<(u32, u32)> {
    unsafe {
        if MODE < 2 || !(1..=8).contains(&list) { return None; }
        let k = list as usize - 1;
        if k >= ENTRIES { return Some((0, 0)); }
        let Some(c) = campaigns().get(CAMP) else { return Some((0, 0)); };
        let out = &mut (*core::ptr::addr_of_mut!(LIST))[k];
        let n = visible(c, ENTRY[k] as usize, out);
        Some((if n > 0 { out.as_ptr() as u32 } else { 0 }, n as u32))
    }
}

/// the title over a campaign rank's quest list
pub fn list_title() -> Option<*const u8> {
    unsafe {
        if MODE != 3 { return None; }
        let k = cursor_sel(COUNTER + 0x1370) as usize;
        if k >= ENTRIES { return None; }
        LABELS.get(ENTRY[k] as usize).map(|l| l.as_ptr())
    }
}

// -- the counter ------------------------------------------------------------------------------------------------

/// main menu builder 0x783074(counter, screen): our button after the game's (and DE's)
#[forge::hook(offset = 0x783074)]
fn counter_menu(counter: u32, screen: u32) -> u32 {
    unsafe { MODE = 0; MAIN = 0xff; }
    let r = original!(counter, screen);
    unsafe {
        crate::recents::fill(); // the hunter's open quests, as they are now
        COUNTER = counter;
        if hub() && !campaigns().is_empty() {
            let cur = counter + 0x134c;
            let n = ld16(cur + 0x14) as u32;
            if (1..8).contains(&n) {
                cursor_init(cur, n + 1, 1);
                MAIN = n;
                error!("campaigns: button added to the counter as entry {}", n);
            }
        }
    }
    r
}

/// the pad's newly pressed buttons
unsafe fn pressed() -> u32 {
    unsafe {
        let p = ld32(main_() + 0x183_931c);
        if p == 0 { return 0; }
        let o = ld32(p);
        if o == 0 { return 0; }
        ld32(o + 0x6bfc)
    }
}

/// the game's own first step of a counter frame, its help overlay: true while it takes the input
unsafe fn overlay(counter: u32) -> bool {
    let f: extern "C" fn(u32, u32) -> u32 = unsafe { core::mem::transmute((main_() + 0x782e70) as usize) };
    f(counter, counter + 0x3c) != 0
}

/// what our screens do with A and B; false leaves the frame to the game
unsafe fn input(counter: u32, state: u8, keys: u32) -> bool {
    unsafe {
        let a = keys & PRESS_A != 0;
        let sel = cursor_sel(counter + 0x1370) as usize;
        match (state, MODE) {
            (1, 0) if a && cursor_sel(counter + 0x134c) == MAIN => {
                if overlay(counter) { return true; }
                MODE = 2;
                fill_ranks();
                if ENTRIES == 0 {
                    MODE = 0;
                    no_sound();
                    return true;
                }
                error!("campaigns: opened, {} rank buttons", ENTRIES);
                confirm_sound();
                open_screen(counter, 0);
                true
            }
            (2, 2) if a && sel < ENTRIES => {
                let n = list(sel as u32 + 1).map_or(0, |l| l.1);
                error!("campaigns: rank {} chosen, {} quests", ENTRY[sel], n);
                if n == 0 { no_sound(); return true; }
                false // the game opens the quest list
            }
            _ => false,
        }
    }
}

/// the counter's frame 0x781e60(counter)
#[forge::hook(offset = 0x781e60)]
fn counter_state(counter: u32) -> u32 {
    unsafe {
        if MAIN == 0xff || counter != COUNTER { return original!(counter); }
        let state = ld8(counter + 0x3c);
        let step = ld8(counter + 0x3d);
        let sel = cursor_sel(counter + 0x134c);
        let rank_sel = cursor_sel(counter + 0x1370);
        if step == 1 && input(counter, state, pressed()) { return 0; }
        let r = original!(counter);
        let now = ld8(counter + 0x3c);
        if MODE == 2 && state == 2 && step == 1 && now == 2 { scroll(counter, rank_sel); }
        match MODE {
            0 => {
                if now == 1 && state == 1 && cursor_sel(counter + 0x134c) == MAIN && (step == 0 || sel != MAIN) { help(HELP_MAIN); }
            }
            _ if now <= 1 => MODE = 0,
            2 => {
                if now == 5 { MODE = 3; }
                else if now == 2 && step == 0 { help(HELP_RANKS); }
                else if !matches!(now, 2..=5 | 11) { MODE = 0; }
            }
            _ => {
                if now == 2 { MODE = 2; }
                else if !matches!(now, 3..=5 | 11) { MODE = 0; }
            }
        }
        r
    }
}

/// slide a button left as the game does the chosen one (0x545a40 sets the float at +0x90 and marks it changed)
unsafe fn slide(gui: u32, inst: u32, chosen: bool) {
    unsafe {
        let res = ld32(gui + 0x24);
        if res == 0 { return; }
        let n = ld32(res + 0x298);
        let table = if inst < n { ld32(res + 0xf8) } else { ld32(res + 0x294) };
        if table == 0 { return; }
        let obj = ld32(table + 4 * if inst < n { inst } else { inst - n });
        if obj == 0 { return; }
        let v: u32 = if chosen { (-32.0f32).to_bits() } else { 0 };
        if ld32(obj + 0x90) != v {
            st32(obj + 0x90, v);
            st32(obj + 0x54, ld32(obj + 0x54) | 0x1_0000);
        }
    }
}

/// the counter's drawing 0x782af8(counter): our button on the main menu, after the game (and DE) drew theirs
#[forge::hook(offset = 0x782af8)]
fn counter_draw(counter: u32) -> u32 {
    let r = original!(counter);
    unsafe {
        if MAIN != 0xff && counter == COUNTER && ld8(counter + 0x3c) == 1 {
            let screen: extern "C" fn(u32, u32) -> u32 = core::mem::transmute((main_() + 0x65cb3c) as usize);
            let gui = screen(counter, 2);
            if gui != 0 {
                let m = main_();
                let vis: extern "C" fn(u32, u32, u32) -> u32 = core::mem::transmute((m + 0x56e528) as usize);
                let prop: extern "C" fn(u32, u32, u32, u32) -> u32 = core::mem::transmute((m + 0x56e530) as usize);
                let seq: extern "C" fn(u32, u32, u32) -> u32 = core::mem::transmute((m + 0x56e538) as usize);
                let text: extern "C" fn(u32, u32, u32, *const u8) -> u32 = core::mem::transmute((m + 0x56ea08) as usize);
                let row = ROWS[MAIN as usize];
                let chosen = cursor_sel(counter + 0x134c) == MAIN;
                seq(gui, row, 0xf4259);
                vis(gui, row, 1);
                for child in [2, 3, 9, 0xb, 0xe] { prop(gui, row, child, 0); }
                text(gui, row, 4, b"Campaign\0".as_ptr());
                prop(gui, row, 7, (!chosen) as u32);
                slide(gui, row, chosen);
            }
        }
    }
    r
}
