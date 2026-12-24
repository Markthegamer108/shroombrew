package wadpatch

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"errors"
)

const (
	tmdHeaderSize    = 0x1e4
	tmdRecordSize    = 36
	tmdSignedStart   = 0x140
	tmdMinorOffset   = 0x1e2
	tmdNumOffset     = 0x1de
	tmdBootOffset    = 0x1e0
	tmdTitleIDOffset = 0x18c
	tmdRegionOffset  = 0x19c
	tmdSizeOffset    = 0x1dc
)

// ContentRecord is one 36-byte TMD content record.
type ContentRecord struct {
	ID    uint32
	Index uint16
	Type  uint16
	Size  uint64
	Hash  [20]byte
}

// TMD is a parsed title metadata structure. Fields not normally modified are
// kept in their raw form so dumping an unmodified TMD reproduces its input.
type TMD struct {
	SignatureType [4]byte
	Signature     [256]byte
	IssuerRaw     [64]byte

	TMDVersion       byte
	CACRLVersion     byte
	SignerCRLVersion byte
	VWii             byte
	IOSTID           [8]byte
	TitleID          [8]byte
	TitleType        [4]byte
	GroupID          uint16
	Zero             [2]byte
	Region           uint16
	Ratings          [16]byte
	Reserved1        [12]byte
	IPCMask          [12]byte
	Reserved2        [18]byte
	AccessRights     [4]byte
	TitleVersion     uint16
	NumContents      uint16
	BootIndex        uint16
	MinorVersion     uint16
	Records          []ContentRecord
}

// ParseTMD parses a TMD. Trailing bytes (such as an appended certificate
// chain in NUS downloads) are ignored, matching libWiiPy's TMD.load.
func ParseTMD(raw []byte) (*TMD, error) {
	if len(raw) < tmdHeaderSize {
		return nil, errors.New("TMD too short")
	}
	t := &TMD{}
	copy(t.SignatureType[:], raw[0x00:0x04])
	copy(t.Signature[:], raw[0x04:0x104])
	copy(t.IssuerRaw[:], raw[0x140:0x180])
	t.TMDVersion = raw[0x180]
	t.CACRLVersion = raw[0x181]
	t.SignerCRLVersion = raw[0x182]
	t.VWii = raw[0x183]
	copy(t.IOSTID[:], raw[0x184:0x18c])
	copy(t.TitleID[:], raw[0x18c:0x194])
	copy(t.TitleType[:], raw[0x194:0x198])
	t.GroupID = binary.BigEndian.Uint16(raw[0x198:0x19a])
	copy(t.Zero[:], raw[0x19a:0x19c])
	t.Region = binary.BigEndian.Uint16(raw[0x19c:0x19e])
	copy(t.Ratings[:], raw[0x19e:0x1ae])
	copy(t.Reserved1[:], raw[0x1ae:0x1ba])
	copy(t.IPCMask[:], raw[0x1ba:0x1c6])
	copy(t.Reserved2[:], raw[0x1c6:0x1d8])
	copy(t.AccessRights[:], raw[0x1d8:0x1dc])
	t.TitleVersion = binary.BigEndian.Uint16(raw[0x1dc:0x1de])
	t.NumContents = binary.BigEndian.Uint16(raw[0x1de:0x1e0])
	t.BootIndex = binary.BigEndian.Uint16(raw[0x1e0:0x1e2])
	t.MinorVersion = binary.BigEndian.Uint16(raw[0x1e2:0x1e4])
	n := int(t.NumContents)
	end := tmdHeaderSize + n*tmdRecordSize
	if end > len(raw) {
		return nil, errors.New("TMD content table truncated")
	}
	t.Records = make([]ContentRecord, n)
	for i := range t.Records {
		r := raw[tmdHeaderSize+i*tmdRecordSize : tmdHeaderSize+(i+1)*tmdRecordSize]
		t.Records[i] = ContentRecord{
			ID:    binary.BigEndian.Uint32(r[0:4]),
			Index: binary.BigEndian.Uint16(r[4:6]),
			Type:  binary.BigEndian.Uint16(r[6:8]),
			Size:  binary.BigEndian.Uint64(r[8:16]),
		}
		copy(t.Records[i].Hash[:], r[16:36])
	}
	return t, nil
}

// Dump serializes the TMD exactly like libWiiPy's TMD.dump.
func (t *TMD) Dump() []byte {
	buf := make([]byte, 0, tmdHeaderSize+len(t.Records)*tmdRecordSize)
	buf = append(buf, t.SignatureType[:]...)
	buf = append(buf, t.Signature[:]...)
	buf = append(buf, make([]byte, 60)...)
	buf = append(buf, t.IssuerRaw[:]...)
	buf = append(buf, t.TMDVersion, t.CACRLVersion, t.SignerCRLVersion, t.VWii)
	buf = append(buf, t.IOSTID[:]...)
	buf = append(buf, t.TitleID[:]...)
	buf = append(buf, t.TitleType[:]...)
	buf = binary.BigEndian.AppendUint16(buf, t.GroupID)
	buf = append(buf, t.Zero[:]...)
	buf = binary.BigEndian.AppendUint16(buf, t.Region)
	buf = append(buf, t.Ratings[:]...)
	buf = append(buf, t.Reserved1[:]...)
	buf = append(buf, t.IPCMask[:]...)
	buf = append(buf, t.Reserved2[:]...)
	buf = append(buf, t.AccessRights[:]...)
	buf = binary.BigEndian.AppendUint16(buf, t.TitleVersion)
	num := t.NumContents
	if int(num) != len(t.Records) {
		// Title.dump_wad keeps NumContents in sync with the record list.
		num = uint16(len(t.Records))
	}
	buf = binary.BigEndian.AppendUint16(buf, num)
	buf = binary.BigEndian.AppendUint16(buf, t.BootIndex)
	buf = binary.BigEndian.AppendUint16(buf, t.MinorVersion)
	for _, r := range t.Records {
		buf = binary.BigEndian.AppendUint32(buf, r.ID)
		buf = binary.BigEndian.AppendUint16(buf, r.Index)
		buf = binary.BigEndian.AppendUint16(buf, r.Type)
		buf = binary.BigEndian.AppendUint64(buf, r.Size)
		buf = append(buf, r.Hash[:]...)
	}
	return buf
}

// SignedLen returns the TMD length without any appended data.
func (t *TMD) SignedLen() int {
	return tmdHeaderSize + len(t.Records)*tmdRecordSize
}

// Fakesign mirrors libWiiPy's TMD.fakesign: clear the signature and increment
// minor_version until SHA-1 of the signed portion starts with 0x00.
func (t *TMD) Fakesign() error {
	t.Signature = [256]byte{}
	t.NumContents = uint16(len(t.Records))
	prefix := t.Dump()
	// The signed portion begins at offset 0x140; only minor_version changes.
	body := append([]byte(nil), prefix[tmdSignedStart:]...)
	minorOff := tmdMinorOffset - tmdSignedStart
	for v := 1; v <= 0xffff; v++ {
		binary.BigEndian.PutUint16(body[minorOff:], uint16(v))
		sum := sha1.Sum(body)
		if sum[0] == 0 {
			t.MinorVersion = uint16(v)
			return nil
		}
	}
	return errors.New("TMD fakesign brute force exhausted")
}

// IsFakesigned reports whether the TMD has a zero signature and a hash
// prefixed with 0x00.
func (t *TMD) IsFakesigned() bool {
	if t.Signature != ([256]byte{}) {
		return false
	}
	raw := t.Dump()
	sum := sha1.Sum(raw[tmdSignedStart:])
	return sum[0] == 0
}

func (t *TMD) TitleIDHex() string { return hexString(t.TitleID[:]) }

func hexString(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, c := range b {
		out[2*i] = digits[c>>4]
		out[2*i+1] = digits[c&15]
	}
	return string(out)
}

func diffBytes(a, b []byte) string {
	var buf bytes.Buffer
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			buf.WriteString("first diff at ")
			buf.WriteString(itoa(i))
			buf.WriteString(": ")
			buf.WriteString(hexString(a[i:min(i+8, len(a))]))
			buf.WriteString(" vs ")
			buf.WriteString(hexString(b[i:min(i+8, len(b))]))
			break
		}
	}
	return buf.String()
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var tmp [24]byte
	i := len(tmp)
	for v > 0 {
		i--
		tmp[i] = byte('0' + v%10)
		v /= 10
	}
	return string(tmp[i:])
}
