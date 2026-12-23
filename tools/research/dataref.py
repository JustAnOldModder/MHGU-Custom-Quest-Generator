# MHGU 1.4.0 main, uncompressed, each segment at its offset from main's base (0x00200000 at run time):
# the file in $MHGU_MAIN, else ./main.bin. Addresses are offsets from main's base.
import os
# find code that takes the address of a data object: ldr rm, [pc, #imm] (literal v) ... add/ldr rd, [pc, rm] with a+8+v in range
import struct, sys, numpy as np
img=open(os.environ.get('MHGU_MAIN', 'main.bin'),'rb').read()
TEXT=0x13f1dec
w=np.frombuffer(img[:len(img)//4*4],dtype='<u4').astype(np.int64)
def refs(lo, hi):
    out=[]
    for tgt in range(lo, hi):
        a = tgt - 8 - w
        idx=np.nonzero((a>=0)&(a<TEXT)&((a%4)==0))[0]
        for i in idx:
            aa=int(a[i]); ins=struct.unpack_from('<I',img,aa)[0]
            if not ((ins & 0x0FFF0FF0)==0x008F0000 or (ins & 0x0FFF0FF0)==0x079F0000 or (ins&0x0FFF0FF0)==0x07DF0000): continue
            rm=ins&0xf
            for back in range(1,80):
                b=aa-4*back
                if b<0: break
                bi=struct.unpack_from('<I',img,b)[0]
                if (bi & 0x0F7F0000)==0x051F0000 and ((bi>>12)&0xf)==rm:  # ldr rm,[pc,#+-imm]
                    imm=bi&0xfff; la=b+8+(imm if bi&0x00800000 else -imm)
                    if la==i*4: out.append((aa,b,tgt))
                    break
    return out
if __name__=='__main__':
    lo=int(sys.argv[1],16); hi=int(sys.argv[2],16) if len(sys.argv)>2 else lo+1
    for aa,b,t in refs(lo,hi): print(hex(aa),'(literal load at',hex(b)+')','->',hex(t))
