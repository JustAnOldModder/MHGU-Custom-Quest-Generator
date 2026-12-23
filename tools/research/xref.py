# MHGU 1.4.0 main, uncompressed, each segment at its offset from main's base (0x00200000 at run time):
# the file in $MHGU_MAIN, else ./main.bin. Addresses are offsets from main's base.
import os
import sys,struct
import numpy as np
img=open(os.environ.get('MHGU_MAIN', 'main.bin'),'rb').read()
TEXT=0x13f1dec
w=np.frombuffer(img[:TEXT//4*4],dtype='<u4')
idx=np.arange(len(w),dtype=np.int64)
isbl=((w>>24)&0x0f)==0x0b
off=(w&0xffffff).astype(np.int64); off=np.where(off&0x800000,off-0x1000000,off)
tgt=idx*4+8+off*4
def callers(t):
    return [int(i*4) for i in np.nonzero(isbl & (tgt==t))[0]]
if __name__=='__main__':
    for a in sys.argv[1:]:
        t=int(a,16); c=callers(t); print(hex(t),len(c),[hex(x) for x in c[:40]])
