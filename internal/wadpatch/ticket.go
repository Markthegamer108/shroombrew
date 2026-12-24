package wadpatch

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"strings"
)

const (
	ticketSize         = 0x2a4
	ticketSignedStart  = 0x140
	ticketUnknown2Off  = 0x1f2
	ticketTitleKeyOff  = 0x1bf
	ticketTitleIDOff   = 0x1dc
	ticketCommonKeyOff = 0x1f1
	ticketIsDevXS06    = "Root-CA00000002-XS00000006"
	ticketIsDevXS04    = "Root-CA00000002-XS00000004"
)

// TitleLimit is one ticket play-limit entry.
type TitleLimit struct {
	Type  uint32
	Value uint32
}

// Ticket is a v0 Wii ticket. Dump follows libWiiPy's Ticket.dump layout.
type Ticket struct {
	// Raw preserves ticket padding/reserved bytes that libWiiPy normalizes
	// while dumping. It is not required for newly-created tickets.
	Raw                      [ticketSize]byte
	SignatureType            [4]byte
	Signature                [256]byte
	IssuerRaw                [64]byte
	ECDHData                 [60]byte
	TicketVersion            byte
	ReservedBeforeTitleKey   [2]byte
	TitleKeyEnc              [16]byte
	ReservedAfterTitleKey    byte
	TicketID                 [8]byte
	ConsoleID                [4]byte
	TitleID                  [8]byte
	Unknown1                 [2]byte
	TitleVersion             uint16
	PermittedTitles          [4]byte
	PermitMask               [4]byte
	TitleExportAllowed       byte
	CommonKeyIndex           byte
	Unknown2                 [48]byte
	ContentAccessPermissions [64]byte
	PermissionsPadding       [2]byte
	TitleLimits              [8]TitleLimit
	IsDev                    bool
}

// ParseTicket parses a v0 ticket. Trailing bytes (cetk certificate data)
// are ignored.
func ParseTicket(raw []byte) (*Ticket, error) {
	if len(raw) < ticketSize {
		return nil, errors.New("ticket too short")
	}
	if raw[0x1bc] == 1 {
		return nil, errors.New("v1 tickets are not supported")
	}
	t := &Ticket{}
	copy(t.Raw[:], raw[:ticketSize])
	copy(t.SignatureType[:], raw[0x00:0x04])
	copy(t.Signature[:], raw[0x04:0x104])
	copy(t.IssuerRaw[:], raw[0x140:0x180])
	copy(t.ECDHData[:], raw[0x180:0x1bc])
	t.TicketVersion = raw[0x1bc]
	copy(t.ReservedBeforeTitleKey[:], raw[0x1bd:0x1bf])
	copy(t.TitleKeyEnc[:], raw[0x1bf:0x1cf])
	t.ReservedAfterTitleKey = raw[0x1cf]
	copy(t.TicketID[:], raw[0x1d0:0x1d8])
	copy(t.ConsoleID[:], raw[0x1d8:0x1dc])
	copy(t.TitleID[:], raw[0x1dc:0x1e4])
	copy(t.Unknown1[:], raw[0x1e4:0x1e6])
	t.TitleVersion = binary.BigEndian.Uint16(raw[0x1e6:0x1e8])
	copy(t.PermittedTitles[:], raw[0x1e8:0x1ec])
	copy(t.PermitMask[:], raw[0x1ec:0x1f0])
	t.TitleExportAllowed = raw[0x1f0]
	t.CommonKeyIndex = raw[0x1f1]
	copy(t.Unknown2[:], raw[0x1f2:0x222])
	copy(t.ContentAccessPermissions[:], raw[0x222:0x262])
	copy(t.PermissionsPadding[:], raw[0x262:0x264])
	for i := 0; i < 8; i++ {
		off := 0x264 + i*8
		t.TitleLimits[i] = TitleLimit{
			Type:  binary.BigEndian.Uint32(raw[off : off+4]),
			Value: binary.BigEndian.Uint32(raw[off+4 : off+8]),
		}
	}
	issuer := string(bytes.TrimRight(t.IssuerRaw[:], "\x00"))
	t.IsDev = strings.Contains(issuer, ticketIsDevXS06) || strings.Contains(issuer, ticketIsDevXS04)
	return t, nil
}

// Dump serializes the ticket exactly like libWiiPy's Ticket.dump.
func (t *Ticket) Dump() []byte {
	if t.Raw != ([ticketSize]byte{}) {
		buf := append([]byte(nil), t.Raw[:]...)
		copy(buf[0:4], t.SignatureType[:])
		copy(buf[4:0x104], t.Signature[:])
		copy(buf[0x140:0x180], t.IssuerRaw[:])
		copy(buf[0x180:0x1bc], t.ECDHData[:])
		buf[0x1bc] = t.TicketVersion
		copy(buf[0x1bd:0x1bf], t.ReservedBeforeTitleKey[:])
		copy(buf[0x1bf:0x1cf], t.TitleKeyEnc[:])
		buf[0x1cf] = t.ReservedAfterTitleKey
		copy(buf[0x1d0:0x1d8], t.TicketID[:])
		copy(buf[0x1d8:0x1dc], t.ConsoleID[:])
		copy(buf[0x1dc:0x1e4], t.TitleID[:])
		copy(buf[0x1e4:0x1e6], t.Unknown1[:])
		binary.BigEndian.PutUint16(buf[0x1e6:0x1e8], t.TitleVersion)
		copy(buf[0x1e8:0x1ec], t.PermittedTitles[:])
		copy(buf[0x1ec:0x1f0], t.PermitMask[:])
		buf[0x1f0] = t.TitleExportAllowed
		buf[0x1f1] = t.CommonKeyIndex
		copy(buf[0x1f2:0x222], t.Unknown2[:])
		copy(buf[0x222:0x262], t.ContentAccessPermissions[:])
		copy(buf[0x262:0x264], t.PermissionsPadding[:])
		for i, l := range t.TitleLimits {
			off := 0x264 + i*8
			binary.BigEndian.PutUint32(buf[off:off+4], l.Type)
			binary.BigEndian.PutUint32(buf[off+4:off+8], l.Value)
		}
		return buf
	}
	buf := make([]byte, 0, ticketSize)
	buf = append(buf, t.SignatureType[:]...)
	buf = append(buf, t.Signature[:]...)
	buf = append(buf, make([]byte, 60)...)
	buf = append(buf, t.IssuerRaw[:]...)
	buf = append(buf, t.ECDHData[:]...)
	buf = append(buf, t.TicketVersion)
	buf = append(buf, t.ReservedBeforeTitleKey[:]...)
	buf = append(buf, t.TitleKeyEnc[:]...)
	buf = append(buf, t.ReservedAfterTitleKey)
	buf = append(buf, t.TicketID[:]...)
	buf = append(buf, t.ConsoleID[:]...)
	buf = append(buf, t.TitleID[:]...)
	buf = append(buf, t.Unknown1[:]...)
	buf = binary.BigEndian.AppendUint16(buf, t.TitleVersion)
	buf = append(buf, t.PermittedTitles[:]...)
	buf = append(buf, t.PermitMask[:]...)
	buf = append(buf, t.TitleExportAllowed)
	buf = append(buf, t.CommonKeyIndex)
	buf = append(buf, t.Unknown2[:]...)
	buf = append(buf, t.ContentAccessPermissions[:]...)
	buf = append(buf, t.PermissionsPadding[:]...)
	for _, l := range t.TitleLimits {
		buf = binary.BigEndian.AppendUint32(buf, l.Type)
		buf = binary.BigEndian.AppendUint32(buf, l.Value)
	}
	return buf
}

// TitleKey decrypts the ticket's encrypted title key.
func (t *Ticket) TitleKey() ([]byte, error) {
	return DecryptTitleKey(t.TitleKeyEnc[:], int(t.CommonKeyIndex), t.TitleID, t.IsDev)
}

// SetTitleKey encrypts and stores titleKey for this ticket's title ID.
func (t *Ticket) SetTitleKey(titleKey []byte) error {
	enc, err := EncryptTitleKey(titleKey, int(t.CommonKeyIndex), t.TitleID, t.IsDev)
	if err != nil {
		return err
	}
	copy(t.TitleKeyEnc[:], enc)
	return nil
}

// Fakesign mirrors libWiiPy's Ticket.fakesign: clear the signature and
// increment the first two bytes of unknown2 until SHA-1 of the signed
// portion starts with 0x00.
func (t *Ticket) Fakesign() error {
	t.Signature = [256]byte{}
	body := t.Dump()[ticketSignedStart:]
	off := ticketUnknown2Off - ticketSignedStart
	for v := 1; v <= 0xffff; v++ {
		binary.BigEndian.PutUint16(body[off:], uint16(v))
		sum := sha1.Sum(body)
		if sum[0] == 0 {
			binary.BigEndian.PutUint16(t.Unknown2[0:2], uint16(v))
			return nil
		}
	}
	return errors.New("ticket fakesign brute force exhausted")
}

// IsFakesigned reports whether the ticket has a zero signature and a hash
// prefixed with 0x00.
func (t *Ticket) IsFakesigned() bool {
	if t.Signature != ([256]byte{}) {
		return false
	}
	raw := t.Dump()
	sum := sha1.Sum(raw[ticketSignedStart:])
	return sum[0] == 0
}

func (t *Ticket) TitleIDHex() string { return hexString(t.TitleID[:]) }
