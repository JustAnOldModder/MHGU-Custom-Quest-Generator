"""clone a quest arc to a new ID with a new English title; writes DE-style loose files + the arc"""
import sys, os, struct
# needs MHGU Definitive Edition's tools/arcpack.py and tools/gulib (its source repository): set DE_TOOLS to that tools folder
sys.path.insert(0, os.environ.get('DE_TOOLS', 'tools')); sys.path.insert(0, os.path.join(os.environ.get('DE_TOOLS', 'tools'), 'gulib'))
import arcpack
from gmd import gmd_strings

def gmd_set(d, strings):
    sc, ss = struct.unpack_from('<I', d, 0x18)[0], struct.unpack_from('<I', d, 0x20)[0]
    body = b''.join(s.encode('utf-8') + b'\0' for s in strings)
    out = bytearray(d[:len(d) - ss]) + body
    struct.pack_into('<I', out, 0x18, len(strings)); struct.pack_into('<I', out, 0x20, len(body))
    assert gmd_strings(bytes(out)) == strings
    return bytes(out)

def clone(src_arc, old, new, title, outroot):
    so, sn = b'%07d' % old, b'%07d' % new
    ver, ents = arcpack.read(open(src_arc, 'rb').read())
    out = []
    for path, th, data in ents:
        path = path.replace(so.decode(), sn.decode())
        data = data.replace(so, sn)
        if path.startswith('loc\\quest\\questData\\'):
            data = bytearray(data); struct.pack_into('<I', data, 0xc, new); data = bytes(data)
        if path.endswith('_eng') and 'questData' in path:
            s = gmd_strings(data); s[0] = title; data = gmd_set(data, s)
        out.append((path, th, data))
    os.makedirs(f'{outroot}/loc/arc/quest', exist_ok=True)
    open(f'{outroot}/loc/arc/quest/q{sn.decode()}.arc', 'wb').write(arcpack.build(out))
    for path, th, data in out:     # loose copies, as DE ships them
        if path.startswith(('loc\\quest\\', 'eng\\', 'fre\\', 'ger\\', 'ita\\', 'spa\\', 'chT\\', 'chS\\')):
            ext = '.ext' if 'questData' in path and path.startswith('loc') else ('.qdl' if 'questLink' in path else '.gmd')
            p = f'{outroot}/' + path.replace('\\', '/') + ext
            os.makedirs(os.path.dirname(p), exist_ok=True); open(p, 'wb').write(data)

if __name__ == '__main__':
    game, root = sys.argv[1], sys.argv[2]   # the game's loc/arc/quest folder, the output nativeNX
    clone(f'{game}/q0010101.arc', 10101, 10800, 'Custom Test (Low)', root)
    clone(f'{game}/q0010401.arc', 10401, 10900, 'Custom Test (High)', root)
    clone(f'{game}/q0011101.arc', 11101, 11500, 'Custom Test (G)', root)
