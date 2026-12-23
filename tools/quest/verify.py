# verify generated quest archives: structure against the game's own, fields, texts, loose files
# usage: python3 verify.py <mod>/romfs/nativeNX [quest IDs...]
import struct, zlib, sys, os, glob
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from qd import dec

def arc(path):
    b = open(path, 'rb').read()
    assert b[:4] == b'ARC\0', path
    ver, n = struct.unpack_from('<HH', b, 4)
    ents = []
    for i in range(n):
        e = b[12 + 0x50 * i:12 + 0x50 * (i + 1)]
        name = e[:64].split(b'\0')[0].decode()
        typ, cs, sz, off = struct.unpack_from('<IIII', e, 64)
        flags = sz >> 29; sz &= 0x1fffffff
        raw = b[off:off + cs]
        data = zlib.decompress(raw) if raw[:1] == b'\x78' else raw
        assert len(data) == sz, (name, len(data), sz)
        ents.append((name, typ, data, flags, off))
    return ver, ents

def gmd(d):
    assert d[:4] == b'GMD\0'
    sc = struct.unpack_from('<I', d, 0x18)[0]; ss = struct.unpack_from('<I', d, 0x20)[0]; nl = struct.unpack_from('<I', d, 0x24)[0]
    name = d[0x28:0x28 + nl].decode()
    strs = d[len(d) - ss:].split(b'\0')[:sc]
    return name, [s.decode('utf-8') for s in strs], struct.unpack_from('<I', d, 0xc)[0], struct.unpack_from('<I', d, 4)[0]

def link(d):
    assert d[:8] == b'\0\0KC\x01\0\0\0', d[:8]
    return [(struct.unpack_from('<I', d, 8 + 20 * k)[0], d[8 + 20 * k + 4:8 + 20 * k + 20].split(b'\0')[0].decode()) for k in range(15)]

def check(path, root):
    ver, ents = arc(path)
    qid = int(os.path.basename(path)[1:8])
    names = [e[0] for e in ents]
    n = len(ents)
    probs = []
    if ver != 0x11: probs.append('version %x' % ver)
    if not names[n - 1].startswith('loc\\quest\\questData\\questData_'): probs.append('questData not last')
    if not names[n - 9].startswith('loc\\quest\\questLink\\'): probs.append('questLink not at n-9')
    q = ents[n - 1][2]; lk = link(ents[n - 9][2])
    d = dec(q)
    if d['id'] != qid: probs.append('id %d' % d['id'])
    # every resource named by the link is in the arc, in slot order
    paths = {'0x2553701d': 'quest\\boss\\setEmMain\\', '0x32ca92f8': 'quest\\zako\\emSetList\\', '0x5b3c302d': 'quest\\rem\\',
             '0x54539aee': 'quest\\supp\\', '0x26bec21c': 'quest\\plus\\questPlus_'}
    want = []
    for t, nm in lk:
        p = paths['0x%08x' % t] + nm
        if p not in want: want.append(p)
    if names[:n - 9] != want: probs.append('resources %s vs link %s' % (names[:n - 9], want))
    sizes = {'quest\\boss\\setEmMain\\': 32, 'quest\\rem\\': 184, 'quest\\plus\\questPlus_': 25}
    for nm, typ, data, fl, off in ents[:n - 9]:
        for pre, sz in sizes.items():
            if nm.startswith(pre) and len(data) != sz: probs.append('%s size %d' % (nm, len(data)))
    for nm, typ, data, fl, off in ents:
        if fl != 2: probs.append('flags %d on %s' % (fl, nm))
    texts = {}
    for i, l in enumerate(['eng', 'fre', 'ger', 'ita', 'spa', 'chT', 'chS']):
        nm, typ, data, fl, off = ents[n - 8 + i]
        if nm != '%s\\quest\\questData\\questData_%07d_%s' % (l, qid, l): probs.append('gmd name ' + nm)
        gname, strs, unk, v = gmd(data)
        if gname != 'questData_%07d' % qid: probs.append('gmd inner name ' + gname)
        if len(strs) != 7: probs.append('gmd %s has %d strings' % (l, len(strs)))
        texts[l] = strs
    # message refs in questData
    for i, l in enumerate(['eng', 'fre', 'ger', 'ita', 'spa', 'chT', 'chS']):
        t, = struct.unpack_from('<I', q, 0xdf + 20 * i); s = q[0xdf + 20 * i + 4:0xdf + 20 * i + 20].split(b'\0')[0].decode()
        if t != 0x242bb29a or s != '%07d_%s' % (qid, l): probs.append('msg ref %d %x %s' % (i, t, s))
    # loose files match the arc
    sid = '%07d' % qid
    loose = {os.path.join(root, 'loc/quest/questData/questData_%s.ext' % sid): q,
             os.path.join(root, 'loc/quest/questLink/questLink_%s.qdl' % sid): ents[n - 9][2]}
    for i, l in enumerate(['eng', 'fre', 'ger', 'ita', 'spa', 'chT', 'chS']):
        loose[os.path.join(root, '%s/quest/questData/questData_%s_%s.gmd' % (l, sid, l))] = ents[n - 8 + i][2]
    for p, data in loose.items():
        if not os.path.exists(p): probs.append('missing ' + p)
        elif open(p, 'rb').read() != data: probs.append('differs ' + p)
    return d, lk, texts, probs, ents

if __name__ == '__main__':
    root = sys.argv[1]
    for path in sorted(glob.glob(os.path.join(root, 'loc/arc/quest/q*.arc'))):
        d, lk, texts, probs, ents = check(path, root)
        if len(sys.argv) > 2 and str(d['id']) not in sys.argv[2:]: continue
        print('==', os.path.basename(path), 'PROBLEMS: ' + '; '.join(probs) if probs else 'ok')
        print('   type %d board %d star %d rank %d stage %d start %d mins %d carts %d acset %d bgm %d req %d clear %d obj1 %d t %x n %d fee %d reward %d acad %d hrp %d rush %d icons %s flags %x' % (
            d['type'], d['board'], d['star'], d['rank'], d['stage'], d['start'], d['mins'], d['carts'], d['acset'], d['bgm'], d['entry1'], d['clear'], d['c1'], d['id1'], d['n1'], d['fee'], d['reward'], d['acad'], d['hrp'], d['rush'], d['icons'], d['flags']))
        print('   tail', d['tail'], 'zako', d['zako'], 'emset', d['emset'], 'appear', d['appear'], 'stray', d['stray'], 'gather', d['hagi'], d['pick'], d['fish'], 'sub', d['subt'], d['subreward'])
        print('   bosses', [(hex(b['em']), b['sub'], b['aura'], b['restore'], b['hp'], b['atk'], b['oth'], b['diff'], b['scale'], b['stbl'], b['stam']) for b in d['bosses'] if b['em']])
        print('   link', [x[1] for x in lk])
        print('   eng', [s.replace('\r\n', '|') for s in texts['eng']])
        print('   fre obj/fail/sub', [s.replace('\r\n', '|') for s in texts['fre'][3:]])
