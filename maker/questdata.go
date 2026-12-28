package main

// questData (MHGU v1.4, 369 bytes, little endian; cQuestData property order of the game's own property list):
//   +0x00 'KC' header (00 00 'K' 'C', u32 1, u32 0)  +0x0C u32 quest ID
//   +0x10 mQuestType (0 hunt, 1 slay, 2 capture, 3 gather, 4 hunt N, 5 multi-monster)  +0x11 board (10 = the Hub)
//   +0x12 star (1..7 Hub, 11..14 = G1..G4)  +0x13 rank tier (1 Low, 3 High, 5 G)  +0x14 stage  +0x15 start (0 camp, 1 random)
//   +0x16 minutes  +0x17 faints  +0x18 arena gear set  +0x19 BGM  +0x1A, 0x1B requirements (text questMessage 48 + n)
//   +0x1C 0 = both must be met  +0x1D clear type  +0x1E repel HP  +0x1F objective 1 (1 hunt, 2 capture, 3 all large)
//   +0x20 u16 target  +0x22 u16 count  +0x24 objective 2 (u8, u16 target, u16 count)  +0x29 subquest (u8, u16, u16)
//   +0x2E..0x30 gathering levels  +0x31 u32 fee  +0x35 u32  +0x39 u32 reward  +0x3D u32 sub reward
//   +0x41 u32 Wycademy points  +0x45 u32  +0x49 u32 sub points  +0x4D u32 HR points  +0x51 u32 sub HR points
//   +0x55 u8 x3 extra reward lottery  +0x58 2 x supply delivery {u8 label, u8 type, u16 target, u16 count}
//   +0x64 5 x 13 B boss {u16 em, u8 subtype, u8 aura, u8 restore, u8 HP row, u8 attack row, u8 other row,
//         u8 difficulty, u16 size %, u8 size table, u8 stamina}
//   +0xA5 small monsters HP / attack / other rows  +0xA8 small-monster set conditions (2 x 5 B)  +0xB2 spawn type
//   +0xB3 5 x 4 B appear conditions  +0xC7 stray (intruder) settings  +0xD6 5 icons  +0xDB u32
//   +0xDF 7 x {u32 GMD type, char[16] "<ID>_<lang>"}  +0x16B u32  +0x16F u16 flags

import (
	"encoding/binary"
	"fmt"
)

const qdSize = 369

var langs = []string{"eng", "fre", "ger", "ita", "spa", "chT", "chS"}

type Boss struct {
	Em      int  `json:"em"`
	Sub     int  `json:"sub"`
	Aura    int  `json:"aura"`
	Restore int  `json:"restore"`
	mate    bool // the Seltas the Queen brings (seltas.go)
	HP      int  `json:"hp"`
	Atk     int  `json:"atk"`
	Oth     int  `json:"oth"`
	Diff    int  `json:"diff"`
	Size    int  `json:"size"`
	SizeTbl int  `json:"sizeTbl"`
	Stam    int  `json:"stam"`
	// the options Aura carries (special.go): read from it, and Aura made from them when the quest is saved
	Hyper   bool `json:"hyper"`
	Enraged bool `json:"enraged"`
	Frenzy  int  `json:"frenzy"`
	// the start area chosen (areas.go; not in the record: its spawn file), 0 = the usual one
	Area int `json:"area"`
}

type QD struct {
	raw []byte
}

func parseQD(b []byte) (*QD, error) {
	if len(b) != qdSize || b[2] != 'K' || b[3] != 'C' {
		return nil, fmt.Errorf("not a v1.4 questData (%d bytes)", len(b))
	}
	return &QD{append([]byte(nil), b...)}, nil
}

func (q *QD) u8(o int) int   { return int(q.raw[o]) }
func (q *QD) u16(o int) int  { return int(binary.LittleEndian.Uint16(q.raw[o:])) }
func (q *QD) u32(o int) int  { return int(binary.LittleEndian.Uint32(q.raw[o:])) }
func (q *QD) set8(o, v int)  { q.raw[o] = byte(v) }
func (q *QD) set16(o, v int) { binary.LittleEndian.PutUint16(q.raw[o:], uint16(v)) }
func (q *QD) set32(o, v int) { binary.LittleEndian.PutUint32(q.raw[o:], uint32(v)) }
func (q *QD) ID() int        { return q.u32(0xc) }
func (q *QD) Type() int      { return q.u8(0x10) }
func (q *QD) Star() int      { return q.u8(0x12) }
func (q *QD) Rank() int      { return q.u8(0x13) }
func (q *QD) Stage() int     { return q.u8(0x14) }
func (q *QD) Obj1() int      { return q.u8(0x1f) }
func (q *QD) Target1() int   { return q.u16(0x20) }
func (q *QD) Count1() int    { return q.u16(0x22) }
func (q *QD) Obj2() int      { return q.u8(0x24) }
func (q *QD) Target2() int   { return q.u16(0x25) }
func (q *QD) ClearType() int { return q.u8(0x1d) }
func (q *QD) Rush() int      { return q.u8(0xb2) }
func (q *QD) Fee() int       { return q.u32(0x31) }
func (q *QD) Reward() int    { return q.u32(0x39) }
func (q *QD) Academy() int   { return q.u32(0x41) }
func (q *QD) HRP() int       { return q.u32(0x4d) }
func (q *QD) Bytes() []byte  { return append([]byte(nil), q.raw...) }
func (q *QD) Clone() *QD     { return &QD{q.Bytes()} }

func (q *QD) Boss(k int) Boss {
	o := 0x64 + 13*k
	b := Boss{Em: q.u16(o), Sub: q.u8(o + 2), Aura: q.u8(o + 3), Restore: q.u8(o + 4), HP: q.u8(o + 5), Atk: q.u8(o + 6),
		Oth: q.u8(o + 7), Diff: q.u8(o + 8), Size: q.u16(o + 9), SizeTbl: q.u8(o + 11), Stam: q.u8(o + 12)}
	b.Hyper, b.Enraged = decodeAura(b.Em, b.Aura)
	if o := q.u32(qdOptions) >> (2 * k); b.Em != 0 { // (the option field: special.go)
		b.Enraged = b.Enraged || o&optEnraged != 0
		b.Frenzy = q.u32(qdOptions) >> (frzShift + 2*k) & 3
	}
	return b
}

func (q *QD) SetBoss(k int, b Boss) {
	o := 0x64 + 13*k
	q.set16(o, b.Em)
	q.set8(o+2, b.Sub)
	q.set8(o+3, b.Aura)
	q.set8(o+4, b.Restore)
	q.set8(o+5, b.HP)
	q.set8(o+6, b.Atk)
	q.set8(o+7, b.Oth)
	q.set8(o+8, b.Diff)
	q.set16(o+9, b.Size)
	q.set8(o+11, b.SizeTbl)
	q.set8(o+12, b.Stam)
}

func (q *QD) Bosses() []Boss {
	var out []Boss
	for k := 0; k < 5; k++ {
		if b := q.Boss(k); b.Em != 0 {
			out = append(out, b)
		}
	}
	return out
}

func (q *QD) Icons() []int {
	return []int{q.u8(0xd6), q.u8(0xd7), q.u8(0xd8), q.u8(0xd9), q.u8(0xda)}
}

func (q *QD) SetMessages(id int) { q.setMessageNames(fmt.Sprintf("%07d", id)) }

// the texts it names: <base>_<language>, base 7 characters (the game takes the language folder from the 9th character)
func (q *QD) setMessageNames(base string) {
	for i, l := range langs {
		o := 0xdf + 20*i
		binary.LittleEndian.PutUint32(q.raw[o:], typeGMD)
		name := make([]byte, 16)
		copy(name, base+"_"+l)
		copy(q.raw[o+4:], name)
	}
}

// resource types (MT DTI hashes)
const (
	typeSet   = 0x2553701d
	typeESL   = 0x32ca92f8
	typeRem   = 0x5b3c302d
	typeSupp  = 0x54539aee
	typePlus  = 0x26bec21c
	typeLink  = 0x00e0bb1c
	typeGMD   = 0x242bb29a
	typeQD    = 0x1bbfd18e
	linkSize  = 308
	linkSlots = 15
)

// questLink: 8-byte header, 15 x {u32 type, char[16] name}: 5 setEmMain, 3 emSetList, 5 rem (mRemNo_1, _2, _Add1,
// _Add2, _Sub), supp, questPlus (its 4-digit number)
type Link [linkSlots]string

var linkTypes = [linkSlots]uint32{typeSet, typeSet, typeSet, typeSet, typeSet, typeESL, typeESL, typeESL,
	typeRem, typeRem, typeRem, typeRem, typeRem, typeSupp, typePlus}

func parseLink(b []byte) (Link, error) {
	var l Link
	if len(b) != linkSize || b[2] != 'K' || b[3] != 'C' {
		return l, fmt.Errorf("not a questLink (%d bytes)", len(b))
	}
	for k := 0; k < linkSlots; k++ {
		n := b[8+20*k+4 : 8+20*k+20]
		e := 0
		for e < len(n) && n[e] != 0 {
			e++
		}
		l[k] = string(n[:e])
	}
	return l, nil
}

func (l Link) Bytes() []byte {
	b := make([]byte, linkSize)
	copy(b, []byte{0, 0, 'K', 'C', 1, 0, 0, 0})
	for k := 0; k < linkSlots; k++ {
		binary.LittleEndian.PutUint32(b[8+20*k:], linkTypes[k])
		copy(b[8+20*k+4:8+20*k+20], l[k])
	}
	return b
}

// the arc path of a resource a questLink slot names
func linkPath(slot int, name string) string {
	switch {
	case slot < 5:
		return `quest\boss\setEmMain\` + name
	case slot < 8:
		return `quest\zako\emSetList\` + name
	case slot < 13:
		return `quest\rem\` + name
	case slot == 13:
		return `quest\supp\` + name
	default:
		return `quest\plus\questPlus_` + name
	}
}
