//! Custom Quest 1.4 (plugin build 20): a "Custom Quest" tab after Event in each Hub rank (Low, High, G).
//! Tabs: the Hub's unused star codes 7 / 8 / 9 (tab IDs 8 / 9 / 10, no board in the Hub's row) get boards of our own.
//! Quests: event IDs 1090000..1090199 (Low / High), 1080000..1080199, 1070000..1070199, 1060000..1060099 (G),
//! appended to the game's quest list at fixed indexes (2048 + slot) so their cleared bits never move. See Plugin.md.
#![no_std]
#![allow(static_mut_refs)]
extern crate alloc;
use forge::log::prelude::*;

unsafe fn ld32(a: u32) -> u32 { unsafe { core::ptr::read_volatile(a as usize as *const u32) } }
unsafe fn ld8(a: u32) -> u8 { unsafe { core::ptr::read_volatile(a as usize as *const u8) } }
unsafe fn st8(a: u32, v: u8) { unsafe { core::ptr::write_volatile(a as usize as *mut u8, v) } }
unsafe fn st32(a: u32, v: u32) { unsafe { core::ptr::write_volatile(a as usize as *mut u32, v) } }
fn main_() -> u32 { forge::mem::text_addr() }

const QG_BASE: u32 = 2048;
const QG_SLOTS: u32 = 700;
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
fn ev_id(s: u32) -> u32 {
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
        _ => None,
    }
}
fn ours(id: u32) -> bool { ev_slot(id).is_some() }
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

/// each installed quest's serial: the maker gives every new quest a random one (loc/arc/quest/q%07d.cqid, 'CQID' +
/// u32) and keeps it when the quest is edited; quests without one have 0. A slot whose quest has another serial than
/// the one its clear and NEW flags were kept with is a new quest there: its flags start over.
static mut SERIAL: [u32; QG_SLOTS as usize] = [0; QG_SLOTS as usize];

fn find_installed() {
    let root = forge::fs::romfs::mount_point();
    let mut n = 0; let mut list = alloc::string::String::new();
    for s in 0..QG_SLOTS {
        let id = ev_id(s);
        if forge::fs::file_exists(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.arc", root, id)) {
            unsafe { INSTALLED[(s >> 3) as usize] |= 1 << (s & 7); SLOT_ID[s as usize] = id; }
            n += 1;
            if n <= 60 { list.push_str(&alloc::format!(" {}", id)); }
            if let Some(b) = forge::fs::read(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.cqid", root, id)) {
                if b.len() >= 8 && &b[0..4] == b"CQID" { unsafe { SERIAL[s as usize] = u32::from_le_bytes([b[4], b[5], b[6], b[7]]); } }
            }
        }
    }
    info!("custom quests installed: {}{}{}", n, if n > 0 { ":" } else { "" }, list);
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
    unsafe { COUNT = [0; 3]; }
    let r = original!(boards);
    unsafe {
        if logok() { info!("board pass: ours low {} high {} G {}", COUNT[0], COUNT[1], COUNT[2]); }
    }
    r
}

/// board_put 0x3bb318(boards, id, star, record): our quests go on our boards, by their questData star
#[forge::hook(offset = 0x3bb318)]
fn board_put(boards: u32, id: u32, star: u32, record: u32) -> u32 {
    if !ours(id) { return original!(boards, id, star, record); }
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
        if (8..=10).contains(&tab) && hub() {
            let b = (tab - 8) as usize;
            return if COUNT[b] > 0 { BOARD[b].as_ptr() as u32 } else { 0 };
        }
    }
    original!(mgr, tab)
}

/// list count 0x3bc9f8(mgr, tab) -> u16
#[forge::hook(offset = 0x3bc9f8)]
fn qcount(mgr: u32, tab: u32) -> u32 {
    unsafe {
        if (8..=10).contains(&tab) && hub() { return COUNT[(tab - 8) as usize] as u32; }
    }
    original!(mgr, tab)
}

/// rank tab list 0x783b48(counter, screen, flag): screen +0x59 rank kind (1 Hub low, 3 Hub high, 4 G),
/// +0x60 entry count, +0x61.. entry codes (max 8): ours after the game's
#[forge::hook(offset = 0x783b48)]
fn rank_tabs(counter: u32, screen: u32, flag: u32) -> u32 {
    let r = original!(counter, screen, flag);
    unsafe {
        if hub() {
            let kind = ld8(screen + 0x59) as i8;
            let code: u8 = match kind { 1 => 7, 3 => 8, 4 => 9, _ => 0 };
            if code != 0 && COUNT[(code - 7) as usize] > 0 {
                let n = ld8(screen + 0x60) as i8;
                if (0..8).contains(&n) {
                    st8(screen + 0x61 + n as u32, code);
                    st8(screen + 0x60, (n + 1) as u8);
                    st8(screen + n as u32 + 0x115c, badge((code - 7) as usize));
                    // the builder set the tab cursor (counter + 0x1370) for the old count at its end (0x783f48):
                    // set it again for the new count and put it back on the selected tab
                    let m = main_();
                    let cur = counter + 0x1370;
                    let init: extern "C" fn(u32, u32, u32, u32) = core::mem::transmute((m + 0x54edec) as usize);
                    init(cur, (n + 1) as u32, 1, 0);
                    let cols = ld8(counter + 0x137e) as u32;
                    let sel = ld8(screen + 0x1178) as u32;
                    if cols != 0 {
                        core::ptr::write_unaligned((counter + 0x1380) as *mut u16, (sel / cols) as u16);
                        st8(counter + 0x137d, (sel % cols) as u8);
                    }
                    if logok() { info!("rank kind {}: Custom Quest tab added (entry {})", kind, n); }
                }
            }
        }
    }
    r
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
    if ours(id) { return 1; }
    original!(mgr, id)
}

#[forge::hook(offset = 0x54af8c)]
fn quest_open(id: u32, tab: u32, screen: u32) -> u32 {
    if ours(id) { return 1; }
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
        let base = badges.wrapping_sub(0x1198);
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
        let path = alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.arc", forge::fs::romfs::mount_point(), id);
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
        if pic != 0 { core::ptr::write_bytes(pic as usize as *mut u8, 0, 0x800); }
        info!("quest {}: image ready ({} bytes of {})", id, 8 + arc.len(), IMAGE_LEN);
        true
    }
}

/// 0x3aae8(store, id) -> 1 when the DLC store has the event quest: ours come from their archive
#[forge::hook(offset = 0x3aae8)]
fn event_image(store: u32, id: u32) -> u32 {
    if event(id) && installed(id) && unsafe { put_image(id) } { return 1; }
    original!(store, id)
}

/// online: 0x21fa6c(net, image, to) sends an event quest's image
#[forge::hook(offset = 0x21fa6c)]
fn image_send(net: u32, image: u32, to: u32) -> u32 {
    unsafe { if image != 0 { info!("online: quest image sent: quest {} ({} bytes) to {:#x}", ld32(image), ld32(image + 4), to); } }
    original!(net, image, to)
}

/// online: 0x3ca94(store, image, from) keeps the image another player sent
#[forge::hook(offset = 0x3ca94)]
fn image_received(store: u32, image: u32, from: u32) -> u32 {
    unsafe {
        if image != 0 { info!("online: quest image received from player {}: quest {} ({} bytes)", from, ld32(image), ld32(image + 4)); }
        else { info!("online: quest image of player {} cleared", from); }
    }
    original!(store, image, from)
}

/// online quest start 0x3be7e4(sQuest, info -> u32 quest ID, ..)
#[forge::hook(offset = 0x3be7e4)]
fn online_quest(sq: u32, info: u32, a2: u32, a3: u32) -> u32 {
    unsafe { if info != 0 { info!("online: quest {} starting (host side)", ld32(info)); } }
    original!(sq, info, a2, a3)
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
        let total = QG_BASE + QG_SLOTS;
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
                st8(p + 10, if !on || i - QG_BASE >= 200 { 1 } else { 0 });
            }
        }
        let mut i = n;
        while i > 0 { i -= 1; qg_dtor(e + 12 * i); }
        qg_delete(e - 8);
        st32(grp + 0x6c, ne);
        st32(grp + 0x64, total);
        if logok() { info!("quest list: {} entries, ours at {}..{}", n, QG_BASE, total - 1); }
    }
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
        info!("Custom Quest 1.4 (build 20): Custom Quest tabs in the Hub");
        find_installed();
        Self
    }
}


// ---------------------------------------------------------------------------------------------------------------
// Cleared / seen flags of our quests. The game keeps them as bit maps indexed by the quest's place in the quest list:
// save + 0x42c (cleared, 0x100 bytes = 2048 quests, 0x523da4 / 0x523f30) and save + 0x52c (seen, 0x523d00 /
// 0x523e44). Ours sit at 2048 + slot, past both maps, so the game's own functions would read and write the wrong map.
// They are kept here instead, per hunter, in savedata:/custom_quest_flags.bin.
// ---------------------------------------------------------------------------------------------------------------
const NBYTES: usize = ((QG_SLOTS as usize) + 7) / 8;
const KEYLEN: usize = 32;
const MAXREC: usize = 16;
const RECLEN: usize = KEYLEN + 2 * NBYTES;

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
                    let o = 8 + i * RECLEN;
                    if o + RECLEN <= b.len() { FILE[i].copy_from_slice(&b[o..o + RECLEN]); FILE_N = i + 1; }
                }
                if &b[0..4] == b"CQF2" {
                    let o = 8 + all * RECLEN;
                    for k in 0..QG_SLOTS as usize {
                        let p = o + 4 * k;
                        if p + 4 <= b.len() { KEPT[k] = u32::from_le_bytes([b[p], b[p + 1], b[p + 2], b[p + 3]]); }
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

unsafe fn write_file() {
    unsafe {
        // the current hunter's record into FILE
        let mut idx = FILE_N;
        for i in 0..FILE_N { if FILE[i][..KEYLEN] == CUR_KEY { idx = i; } }
        if idx == FILE_N { if FILE_N == MAXREC { idx = 0; } else { FILE_N += 1; } }
        FILE[idx][..KEYLEN].copy_from_slice(&CUR_KEY);
        FILE[idx][KEYLEN..KEYLEN + NBYTES].copy_from_slice(&FLAGS[0]);
        FILE[idx][KEYLEN + NBYTES..].copy_from_slice(&FLAGS[1]);
        let mut buf = alloc::vec::Vec::with_capacity(8 + FILE_N * RECLEN + 4 * QG_SLOTS as usize);
        buf.extend_from_slice(b"CQF2");
        buf.extend_from_slice(&(FILE_N as u32).to_le_bytes());
        for i in 0..FILE_N { buf.extend_from_slice(&FILE[i]); }
        for k in 0..QG_SLOTS as usize { buf.extend_from_slice(&KEPT[k].to_le_bytes()); }
        // the game's own nn::fs (its GOT entries)
        let m = main_();
        let create: FsCreate = core::mem::transmute(ld32(m + 0x183_827c) as usize);
        let open: FsOpen = core::mem::transmute(ld32(m + 0x183_8280) as usize);
        let setsize: FsSetSize = core::mem::transmute(ld32(m + 0x183_8284) as usize);
        let write: FsWrite = core::mem::transmute(ld32(m + 0x183_8260) as usize);
        let flush: FsHandle = core::mem::transmute(ld32(m + 0x183_8264) as usize);
        let close: FsHandle = core::mem::transmute(ld32(m + 0x183_8268) as usize);
        let commit: FsCommit = core::mem::transmute(ld32(m + 0x183_8580) as usize);
        let mut path = file_path().into_bytes(); path.push(0);
        let mut mp = alloc::string::String::from(forge::fs::savedata::mount_point()).into_bytes(); mp.push(0);
        let mounted = forge::fs::savedata::mount();
        if !forge::fs::file_exists(&file_path()) { let r = create(path.as_ptr(), buf.len() as u64); if r != 0 { warn!("flags file: create {:#x}", r); } }
        let mut h: u32 = 0;
        let r = open(&mut h, path.as_ptr(), 2 | 4);
        if r == 0 {
            let opt: u32 = 1;
            let r1 = setsize(h, buf.len() as u64);
            let r2 = write(h, 0, buf.as_ptr(), buf.len() as u32, &opt);
            let _ = flush(h);
            close(h);
            let r3 = commit(mp.as_ptr());
            info!("flags file written ({} bytes, {} hunter(s)): size {:#x} write {:#x} commit {:#x}", buf.len(), FILE_N, r1, r2, r3);
        } else {
            warn!("flags file: open {:#x}", r);
        }
        if mounted { forge::fs::savedata::unmount(); }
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
    if ours(id) { return unsafe { get_flag(0, id) }; }
    original!(map, id)
}

/// seen? 0x523d00(map, id) (its map at +0x100)
#[forge::hook(offset = 0x523d00)]
fn seen_get(map: u32, id: u32) -> u32 {
    if ours(id) { return unsafe { get_flag(1, id) }; }
    original!(map, id)
}

/// cleared := v == 1, 0x523f30(map, id, v)
#[forge::hook(offset = 0x523f30)]
fn cleared_set(map: u32, id: u32, v: u32) -> u32 {
    if ours(id) { unsafe { set_flag(0, id, v == 1) }; return 0; }
    original!(map, id, v)
}

/// seen := v == 1, 0x523e44(map, id, v)
#[forge::hook(offset = 0x523e44)]
fn seen_set(map: u32, id: u32, v: u32) -> u32 {
    if ours(id) { unsafe { set_flag(1, id, v == 1) }; return 0; }
    original!(map, id, v)
}

