//! Campaign quests: each quest's data loaded only when the game first asks for it (not preloaded with the game's), and
//! their clear / NEW flags per hunter and per campaign, apart from the custom quests'.
//!
//! A campaign (number c, 0..9) holds up to 240 quests (place n = rank x 20 + 0..19, ranks HR1..HR7, G1..G4, EX). The
//! maker puts the campaign being played into custom quest slots kept for it (its campaigns.txt entries give each
//! one's ID and place, "1090060@0"): HR1..HR7 in 1090060..1090199, G1..G4 and EX in 1060000..1060099, Arena quests in
//! 1020150..1020199. Earlier versions gave every campaign IDs of its own, still read (no "@"):
//!   1050000 + c x 1000 + 300 + n     a hunting quest (the ten-thousands digit 5: no special meaning to the game)
//!   1020300 + c x 300 + n            an Arena quest (the ten-thousands digit 2: an Arena quest to the game)
//! All are event IDs (millions digit 1), so their images go to the other players online as the custom quests' do.
//! A campaign quest is installed when a campaign of campaigns.txt lists it and its files are there.
//!
//! Flags: savedata:/campaign_flags.bin: 'CMF1', u32 records, records of {hunter key 32, cleared 275, seen 275}, then
//! the serial (the maker's .cqid) each of the 2200 places' flags belong to (a new quest there starts uncleared), then
//! 'PLY1' and each record's played 275 (without it, played = cleared). Those 2200 places are the ranks before EX, as
//! they were before build 46; EX Rank's follow: 'EXR1', the serials of its 200 places, then each record's cleared,
//! seen and played 25.
//!
//! Surprise campaigns: a quest of one keeps its real files; q%07d.secret (an archive) and the loose
//! <lang>/quest/questData/questData_s<the ID's last 6 digits>_<lang>.gmd are how it shows until the hunter has played
//! it (won, lost or given up: the quest's end): those texts and a ? icon in place of its own, and its departure builds
//! from .secret, whose texts have the same names (so the hunt never picks up the quest's own, already loaded). The name
//! keeps 7 characters before the language: the game takes the language folder from the 9th character on.

use super::*;
use alloc::vec::Vec;

pub const CAMPS: u32 = 10;
pub const PER: u32 = 240;
/// a campaign's quests before EX Rank (HR1..G4), and EX Rank's
const MAIN_PER: u32 = 220;
const EX_PER: u32 = PER - MAIN_PER;
const TOTAL: usize = (CAMPS * PER) as usize;
const BYTES: usize = TOTAL / 8;
const MAIN_TOTAL: usize = (CAMPS * MAIN_PER) as usize;
const MAIN_BYTES: usize = MAIN_TOTAL / 8;
const EX_BYTES: usize = BYTES - MAIN_BYTES;
/// a record's cleared, seen and played flags
const MAPS: usize = 3;
const PLAYED: usize = 2;
const RECLEN: usize = KEYLEN + MAPS * BYTES;
/// a record in the file's first part (its played flags follow the serials)
const RECOLD: usize = KEYLEN + 2 * MAIN_BYTES;

/// the flag place of campaign c's quest n: c x 220 + n before EX Rank; EX Rank's after all of those
pub fn place_of(c: u32, n: u32) -> Option<u32> {
    if c >= CAMPS || n >= PER { return None; }
    Some(if n < MAIN_PER { c * MAIN_PER + n } else { CAMPS * MAIN_PER + c * EX_PER + n - MAIN_PER })
}
/// the place a campaign ID of earlier versions names
pub fn own_id_place(id: u32) -> Option<u32> {
    match id {
        1_050_000..=1_059_999 => { let k = id - 1_050_000; place_of(k / 1000, (k % 1000).checked_sub(300)?) }
        1_020_300..=1_023_299 => { let k = id - 1_020_300; place_of(k / 300, k % 300) }
        _ => None,
    }
}
fn place(id: u32) -> Option<u32> { find(id).map(|q| q.place) }
/// a campaign quest's ID: one installed here, or one of earlier versions' own
pub fn is(id: u32) -> bool { find(id).is_some() || own_id_place(id).is_some() }
/// an Arena quest's own campaign ID (the custom quests' Arena IDs are told apart by their range: lib.rs)
pub fn arena(id: u32) -> bool { (1_020_300..=1_023_299).contains(&id) && is(id) }

struct Quest { id: u32, place: u32, serial: u32, g: bool, surprise: bool, secret: bool }
/// the installed campaign quests, by ID
static mut QUESTS: Vec<Quest> = Vec::new();

fn quests() -> &'static [Quest] { unsafe { &*core::ptr::addr_of!(QUESTS) } }
fn find(id: u32) -> Option<&'static Quest> { quests().binary_search_by_key(&id, |q| q.id).ok().map(|i| &quests()[i]) }
pub fn installed(id: u32) -> bool { find(id).is_some() }
pub fn surprise(id: u32) -> bool { find(id).is_some_and(|q| q.surprise) }
pub fn count() -> usize { quests().len() }
/// the k-th installed quest: its ID and whether it is G Rank
pub fn entry(k: usize) -> Option<(u32, bool)> { quests().get(k).map(|q| (q.id, q.g)) }

/// a quest a campaign lists at flag place `place`, G Rank when in its G ranks: installed when its archive and loose
/// questData are there
pub fn register(id: u32, place: u32, g: bool) -> bool {
    let Err(at) = quests().binary_search_by_key(&id, |q| q.id) else { return true; };
    let root = forge::fs::romfs::mount_point();
    if !forge::fs::file_exists(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.arc", root, id)) { return false; }
    if !forge::fs::file_exists(&alloc::format!("{}:/nativeNX/loc/quest/questData/questData_{:07}.ext", root, id)) {
        error!("campaigns: quest {} skipped: its loose questData file is missing", id);
        return false;
    }
    let serial = forge::fs::read(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.cqid", root, id))
        .filter(|b| b.len() >= 8 && &b[0..4] == b"CQID")
        .map_or(0, |b| u32::from_le_bytes([b[4], b[5], b[6], b[7]]));
    let surprise = forge::fs::file_exists(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.sur", root, id));
    unsafe { (*core::ptr::addr_of_mut!(QUESTS)).insert(at, Quest { id, place, serial, g, surprise, secret: false }); }
    true
}

/// a quest of a Surprise campaign: hidden until played, when its .secret is there
pub fn make_secret(id: u32) -> bool {
    let list = unsafe { &mut *core::ptr::addr_of_mut!(QUESTS) };
    let Ok(at) = list.binary_search_by_key(&id, |q| q.id) else { return false; };
    let root = forge::fs::romfs::mount_point();
    list[at].secret = forge::fs::file_exists(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.secret", root, id));
    list[at].secret
}

/// whether a quest is still hidden from the current hunter
pub unsafe fn secret_now(id: u32) -> bool {
    unsafe { find(id).is_some_and(|q| q.secret) && get_flag(PLAYED, id) == 0 && get_flag(0, id) == 0 }
}

// -- the quest data ----------------------------------------------------------------------------------------------
// The game preloads every listed quest's loose questData into an array with room for 864 (DE: 1280) and looks a quest
// up in it (0x3ba50c). Campaign quests are not preloaded (load_filter): each is loaded here the first time the game
// asks for it, as the preload does (sResource, rQuestData's DTI) but at once, and kept.

/// sResource (behind GOT 0x1839450) and rQuestData's DTI (behind GOT 0x183c984)
const RES_MGR: u32 = 0x212_6a64;
const DTI_QUEST: u32 = 0x188_ab98;
static mut DATA: Vec<(u32, u32)> = Vec::new();

unsafe fn data(id: u32) -> u32 {
    unsafe {
        let cache = &mut *core::ptr::addr_of_mut!(DATA);
        let res = match cache.iter().find(|c| c.0 == id) {
            Some(&(_, r)) => r,
            None => {
                if !installed(id) { return 0; }
                let m = main_();
                let mgr = ld32(m + RES_MGR);
                if mgr == 0 { return 0; }
                let get: extern "C" fn(u32, u32, *const u8, u32) -> u32 = core::mem::transmute(ld32(ld32(mgr) + 0x30) as usize);
                let path = alloc::format!("loc\\quest\\questData\\questData_{:07}\0", id);
                let r = get(mgr, m + DTI_QUEST, path.as_ptr(), 1);
                if r == 0 {
                    error!("campaigns: quest {}: its data could not be loaded", id);
                    return 0;
                }
                cache.push((id, r));
                info!("campaigns: quest {} loaded", id);
                r
            }
        };
        if ld8(res + 0x50) & 1 == 0 { return 0; } // still loading: asked again later
        res
    }
}

/// quest data lookup 0x3ba50c(mgr, id) -> rQuestData: the game's own answer first (the quest running, the quests
/// received online), then ours
#[forge::hook(offset = 0x3ba50c)]
fn quest_lookup(mgr: u32, id: u32) -> u32 {
    let r = original!(mgr, id);
    if r == 0 && is(id) {
        unsafe {
            let ours = data(id);
            return if ours != 0 && dress(id, ours) { ours } else { 0 };
        }
    }
    r
}

// -- hidden until played -------------------------------------------------------------------------------------------
// The game reads a listed quest's icons and 7 texts (one per language) from its cQuestData (element 0 of the
// rQuestData, +0xe0..0xe4 and +0xec..0x104): a Surprise quest's get the .secret texts and a ? icon there until the
// hunter has played it, then its own again.

/// sResource vt[0x30]'s DTI for the texts (rGUIMessage, GOT 0x1839454)
const DTI_TEXT: u32 = 0x212_62e8;
const LANGS: [&str; 7] = ["eng", "fre", "ger", "ita", "spa", "chT", "chS"];
/// per quest: the quest data we saw last (`c`), its own texts and icons, the texts we left in it, and the hidden ones
struct Dress { id: u32, c: u32, own: [u32; 7], icons: [u8; 5], shown: [u32; 7], secret: [u32; 7] }
static mut DRESS: Vec<Dress> = Vec::new();

unsafe fn secret_texts(id: u32) -> [u32; 7] {
    unsafe {
        let mut r = [0u32; 7];
        let m = main_();
        let mgr = ld32(m + RES_MGR);
        if mgr == 0 { return r; }
        let get: extern "C" fn(u32, u32, *const u8, u32) -> u32 = core::mem::transmute(ld32(ld32(mgr) + 0x30) as usize);
        for (k, l) in LANGS.iter().enumerate() {
            let path = alloc::format!("{}\\quest\\questData\\questData_s{:06}_{}\0", l, id % 1_000_000, l);
            r[k] = get(mgr, m + DTI_TEXT, path.as_ptr(), 1);
            if r[k] == 0 { error!("campaigns: quest {}: its hidden {} text could not be loaded", id, l); }
        }
        r
    }
}

/// give our quest data what the hunter may see; false while the hidden texts are still loading
unsafe fn dress(id: u32, rq: u32) -> bool {
    unsafe {
        if !find(id).is_some_and(|q| q.secret) { return true; }
        if ld32(rq + 0x64) == 0 { return true; }
        let c = ld32(rq + 0x6c);
        if c == 0 || ld32(c + 8) != id { return true; }
        let list = &mut *core::ptr::addr_of_mut!(DRESS);
        let at = match list.iter().position(|d| d.id == id) {
            Some(i) => i,
            None => {
                list.push(Dress { id, c: 0, own: [0; 7], icons: [0; 5], shown: [0; 7], secret: [0; 7] });
                list.len() - 1
            }
        };
        let d = &mut list[at];
        let mut cur = [0u32; 7];
        for k in 0..7 { cur[k] = ld32(c + 0xec + 4 * k as u32); }
        // (the icons as first loaded: they are the file's, and we may have changed them since)
        if d.c == 0 {
            for k in 0..5 { d.icons[k] = ld8(c + 0xe0 + k as u32); }
        }
        // newly loaded quest data: the texts it holds are its own
        if d.c != c || d.shown != cur { (d.c, d.own, d.shown) = (c, cur, cur); }
        let hide = secret_now(id);
        let mut want = d.own;
        if hide {
            if d.secret == [0; 7] { d.secret = secret_texts(id); }
            if d.secret.iter().any(|&t| t != 0 && ld8(t + 0x50) & 1 == 0) { return false; }
            for k in 0..7 { if d.secret[k] != 0 { want[k] = d.secret[k]; } }
        }
        if d.shown != want {
            // a reference for the quest data to drop when it goes, so ours stays good
            if hide { secret_texts(id); }
            for k in 0..7 { st32(c + 0xec + 4 * k as u32, want[k]); }
            d.shown = want;
        }
        // one ? for the monsters, as the maker writes the .secret
        let mut icons = d.icons;
        if hide && icons != [0; 5] { icons = [SURPRISE_ICON, 0, 0, 0, 0]; }
        for k in 0..5 { st8(c + 0xe0 + k as u32, icons[k]); }
        true
    }
}

// -- online: another player's quest under one of our IDs -----------------------------------------------------------

/// IDs whose quest, as the host sent it, is not the one installed here: clearing it marks nothing
static mut FOREIGN: Vec<u32> = Vec::new();

pub fn set_foreign(id: u32, yes: bool) {
    let list = unsafe { &mut *core::ptr::addr_of_mut!(FOREIGN) };
    let at = list.iter().position(|&x| x == id);
    match (at, yes) {
        (None, true) => list.push(id),
        (Some(i), false) => { list.swap_remove(i); }
        _ => {}
    }
}
fn foreign(id: u32) -> bool { unsafe { (*core::ptr::addr_of!(FOREIGN)).contains(&id) } }

// -- the flags -----------------------------------------------------------------------------------------------------

static mut CUR_KEY: [u8; KEYLEN] = [0xff; KEYLEN];
static mut CUR_OK: bool = false;
static mut FLAGS: [[u8; BYTES]; MAPS] = [[0; BYTES]; MAPS];
static mut FILE: [[u8; RECLEN]; MAXREC] = [[0; RECLEN]; MAXREC];
static mut FILE_N: usize = 0;
static mut FILE_READ: bool = false;
static mut KEPT: [u32; TOTAL] = [0; TOTAL];
static mut DIRTY: bool = false;

fn file_path() -> alloc::string::String { alloc::format!("{}:/campaign_flags.bin", forge::fs::savedata::mount_point()) }

unsafe fn read_file() {
    unsafe {
        if FILE_READ { return; }
        FILE_READ = true;
        let mounted = forge::fs::savedata::mount();
        if let Some(b) = forge::fs::read(&file_path()) {
            if b.len() >= 8 && &b[0..4] == b"CMF1" {
                let all = u32::from_le_bytes([b[4], b[5], b[6], b[7]]) as usize;
                for i in 0..all.min(MAXREC) {
                    let o = 8 + i * RECOLD;
                    if o + RECOLD <= b.len() {
                        FILE[i] = [0; RECLEN];
                        FILE[i][..KEYLEN].copy_from_slice(&b[o..o + KEYLEN]);
                        for m in 0..2 {
                            let (at, from) = (KEYLEN + m * BYTES, o + KEYLEN + m * MAIN_BYTES);
                            FILE[i][at..at + MAIN_BYTES].copy_from_slice(&b[from..from + MAIN_BYTES]);
                        }
                        // (no play record yet: what was cleared was played)
                        FILE[i].copy_within(KEYLEN..KEYLEN + MAIN_BYTES, KEYLEN + PLAYED * BYTES);
                        FILE_N = i + 1;
                    }
                }
                let o = 8 + all * RECOLD;
                for k in 0..MAIN_TOTAL {
                    let p = o + 4 * k;
                    if p + 4 <= b.len() { KEPT[k] = u32::from_le_bytes([b[p], b[p + 1], b[p + 2], b[p + 3]]); }
                }
                let mut o = o + 4 * MAIN_TOTAL;
                if o + 4 <= b.len() && &b[o..o + 4] == b"PLY1" {
                    for i in 0..FILE_N {
                        let (p, at) = (o + 4 + i * MAIN_BYTES, KEYLEN + PLAYED * BYTES);
                        if p + MAIN_BYTES <= b.len() { FILE[i][at..at + MAIN_BYTES].copy_from_slice(&b[p..p + MAIN_BYTES]); }
                    }
                    o += 4 + FILE_N * MAIN_BYTES;
                }
                if o + 4 <= b.len() && &b[o..o + 4] == b"EXR1" {
                    let o = o + 4;
                    for k in 0..TOTAL - MAIN_TOTAL {
                        let p = o + 4 * k;
                        if p + 4 <= b.len() { KEPT[MAIN_TOTAL + k] = u32::from_le_bytes([b[p], b[p + 1], b[p + 2], b[p + 3]]); }
                    }
                    let o = o + 4 * (TOTAL - MAIN_TOTAL);
                    for i in 0..FILE_N {
                        for m in 0..MAPS {
                            let (p, at) = (o + (i * MAPS + m) * EX_BYTES, KEYLEN + m * BYTES + MAIN_BYTES);
                            if p + EX_BYTES <= b.len() { FILE[i][at..at + EX_BYTES].copy_from_slice(&b[p..p + EX_BYTES]); }
                        }
                    }
                }
            }
            info!("campaign flags read: {} hunter(s)", FILE_N);
        }
        if mounted { forge::fs::savedata::unmount(); }
        // a quest that is not the one a place's flags were kept for: those flags go, for every hunter
        for q in quests() {
            let Some(v) = place(q.id).map(|v| v as usize) else { continue; };
            if q.serial == KEPT[v] { continue; }
            for i in 0..FILE_N {
                for m in 0..MAPS { FILE[i][KEYLEN + m * BYTES + (v >> 3)] &= !(1 << (v & 7)); }
            }
            KEPT[v] = q.serial;
            DIRTY = true;
        }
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
        FLAGS = [[0; BYTES]; MAPS];
        for i in 0..FILE_N {
            if FILE[i][..KEYLEN] == key {
                for m in 0..MAPS { FLAGS[m].copy_from_slice(&FILE[i][KEYLEN + m * BYTES..KEYLEN + (m + 1) * BYTES]); }
            }
        }
        true
    }
}

unsafe fn write_file() {
    unsafe {
        let mut idx = FILE_N;
        for i in 0..FILE_N { if FILE[i][..KEYLEN] == CUR_KEY { idx = i; } }
        if idx == FILE_N { if FILE_N == MAXREC { idx = 0; } else { FILE_N += 1; } }
        FILE[idx][..KEYLEN].copy_from_slice(&CUR_KEY);
        for m in 0..MAPS { FILE[idx][KEYLEN + m * BYTES..KEYLEN + (m + 1) * BYTES].copy_from_slice(&FLAGS[m]); }
        let mut buf = Vec::with_capacity(16 + FILE_N * RECLEN + 4 * TOTAL);
        buf.extend_from_slice(b"CMF1");
        buf.extend_from_slice(&(FILE_N as u32).to_le_bytes());
        for i in 0..FILE_N {
            buf.extend_from_slice(&FILE[i][..KEYLEN]);
            for m in 0..2 { let at = KEYLEN + m * BYTES; buf.extend_from_slice(&FILE[i][at..at + MAIN_BYTES]); }
        }
        for k in 0..MAIN_TOTAL { buf.extend_from_slice(&KEPT[k].to_le_bytes()); }
        buf.extend_from_slice(b"PLY1");
        for i in 0..FILE_N { let at = KEYLEN + PLAYED * BYTES; buf.extend_from_slice(&FILE[i][at..at + MAIN_BYTES]); }
        buf.extend_from_slice(b"EXR1");
        for k in MAIN_TOTAL..TOTAL { buf.extend_from_slice(&KEPT[k].to_le_bytes()); }
        for i in 0..FILE_N {
            for m in 0..MAPS { let at = KEYLEN + m * BYTES + MAIN_BYTES; buf.extend_from_slice(&FILE[i][at..at + EX_BYTES]); }
        }
        save_bytes(&file_path(), &buf);
        DIRTY = false;
    }
}

/// a quest's end, won or not: it shows its own details from now on
pub unsafe fn mark_played(id: u32) {
    unsafe {
        let Some(v) = place(id).map(|v| v as usize) else { return; };
        if !installed(id) || foreign(id) || !sync() { return; }
        let bit = 1 << (v & 7);
        if FLAGS[PLAYED][v >> 3] & bit != 0 { return; }
        FLAGS[PLAYED][v >> 3] |= bit;
        info!("campaigns: quest {} played", id);
        write_file();
    }
}

/// map 0: cleared, 1: seen, 2: played
pub unsafe fn get_flag(map: usize, id: u32) -> u32 {
    unsafe {
        let Some(v) = place(id).map(|v| v as usize) else { return 0; };
        if !installed(id) || !sync() { return 0; }
        ((FLAGS[map][v >> 3] >> (v & 7)) & 1) as u32
    }
}

pub unsafe fn set_flag(map: usize, id: u32, on: bool) {
    unsafe {
        let Some(v) = place(id).map(|v| v as usize) else { return; };
        if !installed(id) || !sync() { return; }
        if map == 0 && on && foreign(id) {
            error!("campaigns: quest {} cleared as another player's quest: not marked on your campaign", id);
            return;
        }
        let old = FLAGS[map][v >> 3];
        let new = if on { old | 1 << (v & 7) } else { old & !(1 << (v & 7)) };
        if new == old && !DIRTY { return; }
        FLAGS[map][v >> 3] = new;
        if map == 0 { info!("campaigns: quest {} cleared {}", id, on); }
        write_file();
    }
}
