//! How far the loaded hunter is in the campaign, for the Hyper materials.
//!
//! The campaign is the one the Custom Quest plugin plays: romfs loc/arc/quest/campaigns.txt, the campaign marked
//! "active" (none: the first), its ranks' quests read as that plugin reads them. Whether a quest is cleared is the
//! game's own check (0x523da4), which the Custom Quest plugin answers for its campaign quests from the loaded
//! hunter's flags.

use super::*;
use alloc::vec::Vec;

const FILE: &str = "nativeNX/loc/arc/quest/campaigns.txt";
const LABELS: [&str; 12] = ["HR1", "HR2", "HR3", "HR4", "HR5", "HR6", "HR7", "G1", "G2", "G3", "G4", "EX"];
pub const KEY: u8 = 1;
pub const URGENT: u8 = 2;

/// main: the pointer to the pointer to the quest flags' save data (+0x42c: the cleared map)
const SAVE_DATA: u32 = 0x183_8d88;

/// each rank's quests whose files are there: (quest ID, key / urgent / any other)
type Ranks = [Vec<(u32, u8)>; 12];
static mut CAMPAIGN: Option<Option<Ranks>> = None;

fn installed(root: &str, id: u32) -> bool {
    forge::fs::file_exists(&alloc::format!("{}:/nativeNX/loc/arc/quest/q{:07}.arc", root, id))
        && forge::fs::file_exists(&alloc::format!("{}:/nativeNX/loc/quest/questData/questData_{:07}.ext", root, id))
}

fn read() -> Option<Ranks> {
    let root = forge::fs::romfs::mount_point();
    let file = forge::fs::read(&alloc::format!("{}:/{}", root, FILE))?;
    let text = core::str::from_utf8(&file).unwrap_or("");
    let mut list: Vec<(bool, Ranks)> = Vec::new();
    for line in text.trim_start_matches('\u{feff}').lines() {
        let line = line.trim();
        if line.starts_with('#') { continue; }
        if line.starts_with("campaign ") { list.push((false, core::array::from_fn(|_| Vec::new()))); continue; }
        let Some(c) = list.last_mut() else { continue; };
        if line == "active" { c.0 = true; continue; }
        let mut words = line.split('#').next().unwrap_or("").split_whitespace();
        let Some(rank) = words.next().and_then(|w| LABELS.iter().position(|&l| l == w)) else { continue; };
        for w in words {
            let (kind, rest) = match w.as_bytes()[0] { b'K' => (KEY, &w[1..]), b'U' => (URGENT, &w[1..]), _ => (0, w) };
            let digits = rest.split_once('@').map_or(rest, |(d, _)| d);
            if let Ok(id) = digits.parse::<u32>() {
                if installed(root, id) { c.1[rank].push((id, kind)); }
            }
        }
    }
    let playing = list.iter().position(|c| c.0).unwrap_or(0);
    if playing < list.len() { Some(list.swap_remove(playing).1) } else { None }
}

/// read once: the quests it lists are the ones the Custom Quest plugin found at start
fn campaign() -> Option<&'static Ranks> {
    unsafe {
        let c = &mut *core::ptr::addr_of_mut!(CAMPAIGN);
        c.get_or_insert_with(read).as_ref()
    }
}

/// whether there is a campaign with quests to follow
pub fn found() -> bool { campaign().is_some_and(|c| c.iter().any(|r| !r.is_empty())) }

fn cleared(id: u32) -> bool {
    unsafe {
        let m = main_();
        let pp = ld32(m + SAVE_DATA);
        if pp == 0 { return false; }
        let save = ld32(pp);
        if save == 0 { return false; }
        let f: extern "C" fn(u32, u32) -> u32 = core::mem::transmute((m + 0x52_3da4) as usize);
        f(save + 0x42c, id) == 1
    }
}

/// a rank is passed once its Urgent Quest is cleared (without one: its Key Quests)
fn passed(rank: &[(u32, u8)]) -> bool {
    let kind = if rank.iter().any(|q| q.1 == URGENT) { URGENT } else { KEY };
    rank.iter().filter(|q| q.1 == kind).all(|q| cleared(q.0))
}

/// whether the hunter has reached campaign rank `rank` (HR1 = 0): every rank before it passed, and the campaign has
/// quests there or later
pub fn reached(rank: usize) -> bool {
    let Some(c) = campaign() else { return false; };
    rank < c.len() && c[rank..].iter().any(|r| !r.is_empty()) && c[..rank].iter().all(|r| passed(r))
}
