import struct
def dec(qd):
    u8 = lambda o: qd[o]
    u16 = lambda o: struct.unpack_from('<H', qd, o)[0]
    u32 = lambda o: struct.unpack_from('<I', qd, o)[0]
    r = dict(id=u32(0xc), type=u8(0x10), board=u8(0x11), star=u8(0x12), rank=u8(0x13), stage=u8(0x14), start=u8(0x15),
             mins=u8(0x16), carts=u8(0x17), acset=u8(0x18), bgm=u8(0x19), entry1=u8(0x1a), entry2=u8(0x1b), entryc=u8(0x1c),
             clear=u8(0x1d), gekitai=u8(0x1e), c1=u8(0x1f), id1=u16(0x20), n1=u16(0x22), c2=u8(0x24), id2=u16(0x25), n2=u16(0x27),
             subt=u8(0x29), subid=u16(0x2a), subn=u16(0x2c), hagi=u8(0x2e), pick=u8(0x2f), fish=u8(0x30),
             fee=u32(0x31), vp=u32(0x35), reward=u32(0x39), subreward=u32(0x3d), acad=u32(0x41), facad=u32(0x45), subacad=u32(0x49),
             hrp=u32(0x4d), subhrp=u32(0x51), tail=qd[0x55:0x64].hex(),
             zako=tuple(qd[0xa5:0xa8]), emset=qd[0xa8:0xb2].hex(), rush=u8(0xb2), appear=qd[0xb3:0xc7].hex(), stray=qd[0xc7:0xd6].hex(),
             icons=tuple(qd[0xd6:0xdb]), after=qd[0xdb:0xdf].hex(), flags=u16(0x16f))
    bosses = []
    for k in range(5):
        o = 0x64 + 13 * k
        em = u16(o)
        bosses.append(dict(em=em, sub=u8(o + 2), aura=u8(o + 3), restore=u8(o + 4), hp=u8(o + 5), atk=u8(o + 6), oth=u8(o + 7),
                           diff=u8(o + 8), scale=u16(o + 9), stbl=u8(o + 11), stam=u8(o + 12)))
    r['bosses'] = bosses
    r['nboss'] = sum(1 for b in bosses if b['em'])
    return r
