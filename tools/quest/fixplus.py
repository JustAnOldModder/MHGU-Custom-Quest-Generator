# add the missing questPlus_0000 resource to a quest archive (before its questLink), data from another archive
# usage: python3 fixplus.py <quest arc to fix> <a quest arc that has quest\plus\questPlus_0000>
import struct, zlib, sys, os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from verify import arc

def build(ents):
    n = len(ents); hdr = 12 + 0x50 * n; start = (hdr + 0x7fff) // 0x8000 * 0x8000
    blobs = [zlib.compress(d, 9) for _, _, d in ents]
    out = bytearray(b'ARC\0' + struct.pack('<HHI', 0x11, n, 0))
    off = start
    for (name, typ, d), z in zip(ents, blobs):
        rec = name.encode().ljust(64, b'\0') + struct.pack('<IIII', typ, len(z), len(d) | (2 << 29), off)
        out += rec; off += len(z)
    out += b'\0' * (start - len(out))
    for z in blobs: out += z
    return bytes(out)

dst, src = sys.argv[1], sys.argv[2]
v, ents = arc(dst)
names = [e[0] for e in ents]
plus = 'quest\\plus\\questPlus_0000'
if plus in names: print('already has it'); sys.exit()
_, sents = arc(src)
pd = [e for e in sents if e[0] == plus][0][2]
li = [i for i, e in enumerate(ents) if e[1] == 0x00e0bb1c][0]
new = [(e[0], e[1], e[2]) for e in ents]
new.insert(li, (plus, 0x26bec21c, pd))
open(dst, 'wb').write(build(new))
print('added; entries', len(new))
