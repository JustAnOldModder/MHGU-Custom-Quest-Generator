"""rebuild the old Custom Quests pack (11493, Deviant EX 40116..41816) at the Custom Quest tab's G IDs 11500.."""
import sys, os, struct
# needs MHGU Definitive Edition's tools/arcpack.py and tools/gulib (its source repository): set DE_TOOLS to that tools folder
sys.path.insert(0, os.environ.get('DE_TOOLS', 'tools')); sys.path.insert(0, os.path.join(os.environ.get('DE_TOOLS', 'tools'), 'gulib'))
import arcpack

LOOSE = ('loc\\quest\\', 'eng\\', 'fre\\', 'ger\\', 'ita\\', 'spa\\', 'chT\\', 'chS\\')

def move(src_arc, old, new, outroot, log):
    so, sn = b'%07d' % old, b'%07d' % new
    ver, ents = arcpack.read(open(src_arc, 'rb').read())
    out = []
    for path, th, data in ents:
        path = path.replace(so.decode(), sn.decode())
        data = data.replace(so, sn)
        if path.startswith('loc\\quest\\questData\\'):
            data = bytearray(data)
            assert struct.unpack_from('<I', data, 0xc)[0] == old
            struct.pack_into('<I', data, 0xc, new)
            data[0x11] = 10                       # every Hub board, like the game's Hub quests
            if data[0x16] != 10: log.append(f'{old}: {data[0x16]} min -> 10')
            data[0x16] = 10                       # 10-minute quests (7 of the old pack's arcs said 50)
            data = bytes(data)
        out.append((path, th, data))
    arc = arcpack.build(out)
    os.makedirs(f'{outroot}/loc/arc/quest', exist_ok=True)
    open(f'{outroot}/loc/arc/quest/q{sn.decode()}.arc', 'wb').write(arc)
    for path, th, data in out:
        if path.startswith(LOOSE):
            ext = '.ext' if 'questData' in path and path.startswith('loc') else ('.qdl' if 'questLink' in path else '.gmd')
            p = f'{outroot}/' + path.replace('\\', '/') + ext
            os.makedirs(os.path.dirname(p), exist_ok=True); open(p, 'wb').write(data)
    log.append(f'{old} -> {new}')

if __name__ == '__main__':
    src, root = sys.argv[1], sys.argv[2]   # the old pack's loc/arc/quest folder, the output nativeNX
    olds = [40116 + 100 * k for k in range(18)]      # 11493 was an unchanged copy of DE's own quest: left out
    log = []
    for k, old in enumerate(olds):
        move(f'{src}/q{old:07d}.arc', old, 11500 + k, root, log)
    print('\n'.join(log))
