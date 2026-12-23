# MHGU 1.4.0 main, uncompressed, each segment at its offset from main's base (0x00200000 at run time):
# the file in $MHGU_MAIN, else ./main.bin. Addresses are offsets from main's base.
import os
import sys
from capstone import Cs, CS_ARCH_ARM, CS_MODE_ARM
cs=Cs(CS_ARCH_ARM, CS_MODE_ARM)
img=open(os.environ.get('MHGU_MAIN', 'main.bin'),'rb').read()
def dis(lo,hi):
    out=[]
    for a in range(lo,hi,4):
        l=list(cs.disasm(img[a:a+4],a))
        out.append(f'{a:#x} {l[0].mnemonic} {l[0].op_str}' if l else f'{a:#x} .word {img[a:a+4][::-1].hex()}')
    return out
def funcstart(a):
    while a>0:
        l=list(cs.disasm(img[a:a+4],a))
        if l and l[0].mnemonic=='push' and 'lr' in l[0].op_str: return a
        a-=4
if __name__=='__main__':
    lo=int(sys.argv[1],16); hi=int(sys.argv[2],16)
    print('\n'.join(dis(lo,hi)))
