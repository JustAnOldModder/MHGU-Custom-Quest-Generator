import sys,struct,re
import os
sys.path.insert(0,os.path.dirname(os.path.abspath(__file__)))
import armdis as D
img=D.img
u=lambda a:struct.unpack_from('<I',img,a)[0]
def ann(lo,hi):
    lines=D.dis(lo,hi); lit={}
    for l in lines:
        a=int(l.split()[0],16); m=re.search(r'ldr (\w+), \[pc, #(0x[0-9a-f]+|\d+)\]',l)
        s=l
        if m:
            la=a+8+int(m.group(2),0); v=u(la); lit[m.group(1)]=(a,v); s+=f'   ; ={v:#x}'
        m2=re.search(r'(?:add|ldr) (\w+), (?:\[)?pc, (\w+)',l)
        if m2 and m2.group(2) in lit:
            v=(a+8+lit[m2.group(2)][1])&0xffffffff
            s+=f'   ; -> {v:#x}' + (f' [{u(v):#x}]' if 'ldr' in l and v+4<=len(img) else '')
        print(s)
if __name__=='__main__': ann(int(sys.argv[1],16),int(sys.argv[2],16))
