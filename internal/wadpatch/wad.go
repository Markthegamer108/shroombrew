package wadpatch

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const wadHeaderSize = 64

// WADHeader holds the 32-byte WAD header fields.
type WADHeader struct {
	Magic       [4]byte
	Type        [2]byte
	Version     [2]byte
	CertSize    uint32
	CRLSize     uint32
	TicketSize  uint32
	TMDSize     uint32
	ContentSize uint32
	MetaSize    uint32
}

func align16Size(v uint64) uint64 { return alignUp64(v, 16) }

// ContentRegionSize mirrors libWiiPy's ContentRegion.dump size calculation.
// CPython interns small integers, so for at most 257 records the last record
// contributes its raw size; beyond that the identity check fails and every
// record is 64-byte aligned.
func ContentRegionSize(records []ContentRecord) uint64 {
	var size uint64
	last := len(records) - 1
	for i, r := range records {
		if i == last && last <= 256 {
			size += r.Size
		} else {
			size += alignUp64(r.Size, 64)
		}
	}
	return size
}

// Title holds every component of an installable channel WAD.
type Title struct {
	Type      [2]byte
	Version   [2]byte
	CertChain []byte
	CRL       []byte
	Ticket    Ticket
	TMD       TMD
	Meta      []byte
	// Contents are the encrypted bytes of each content (list index matches
	// TMD record order). Encrypted length is 16-byte aligned.
	Contents [][]byte
	// ContentGaps preserves the bytes between encrypted contents when reading
	// an existing WAD. Usually these are zero padding; a few retail/community
	// WADs contain nonzero bytes there.
	ContentGaps [][]byte
	// SourceURL is the WAD this title was built from, empty for NUS titles.
	SourceURL string
}

// NewTitle returns an empty Title with channel WAD defaults.
func NewTitle() *Title {
	t := &Title{}
	copy(t.Type[:], "Is")
	return t
}

// ParseWAD splits a raw WAD into its sections.
func ParseWAD(raw []byte) (*WADHeader, map[string][]byte, error) {
	if len(raw) < 32 {
		return nil, nil, errors.New("WAD too short")
	}
	h := &WADHeader{}
	copy(h.Magic[:], raw[0:4])
	if !bytes.Equal(h.Magic[:], []byte{0, 0, 0, 0x20}) {
		return nil, nil, errors.New("not a WAD file")
	}
	copy(h.Type[:], raw[4:6])
	copy(h.Version[:], raw[6:8])
	if !bytes.Equal(h.Type[:], []byte("Is")) && !bytes.Equal(h.Type[:], []byte("ib")) {
		return nil, nil, errors.New("invalid WAD type")
	}
	h.CertSize = binary.BigEndian.Uint32(raw[8:12])
	h.CRLSize = binary.BigEndian.Uint32(raw[12:16])
	h.TicketSize = binary.BigEndian.Uint32(raw[16:20])
	h.TMDSize = binary.BigEndian.Uint32(raw[20:24])
	h.ContentSize = binary.BigEndian.Uint32(raw[24:28])
	h.MetaSize = binary.BigEndian.Uint32(raw[28:32])

	off := int64(wadHeaderSize)
	read := func(size uint32) ([]byte, error) {
		start := alignUp(int(off), 64)
		end := start + int(size)
		if start < 0 || end < start || end > len(raw) {
			return nil, errors.New("WAD section truncated")
		}
		off = int64(end)
		return raw[start:end], nil
	}
	// libWiiPy aligns the content size up to 16 before calculating offsets.
	contentSize := alignUp(int(h.ContentSize), 16)
	sections := map[string][]byte{}
	var err error
	if sections["cert"], err = read(h.CertSize); err != nil {
		return nil, nil, err
	}
	if sections["crl"], err = read(h.CRLSize); err != nil {
		return nil, nil, err
	}
	if sections["ticket"], err = read(h.TicketSize); err != nil {
		return nil, nil, err
	}
	if sections["tmd"], err = read(h.TMDSize); err != nil {
		return nil, nil, err
	}
	if sections["content"], err = read(uint32(contentSize)); err != nil {
		return nil, nil, err
	}
	if sections["meta"], err = read(h.MetaSize); err != nil {
		return nil, nil, err
	}
	return h, sections, nil
}

// LoadWAD parses a complete WAD into a Title.
func LoadWAD(raw []byte) (*Title, error) {
	h, sections, err := ParseWAD(raw)
	if err != nil {
		return nil, err
	}
	t := NewTitle()
	t.Type = h.Type
	t.Version = h.Version
	t.CertChain = append([]byte(nil), sections["cert"]...)
	t.CRL = append([]byte(nil), sections["crl"]...)
	t.Meta = append([]byte(nil), sections["meta"]...)
	ticket, err := ParseTicket(sections["ticket"])
	if err != nil {
		return nil, fmt.Errorf("ticket: %w", err)
	}
	t.Ticket = *ticket
	tmd, err := ParseTMD(sections["tmd"])
	if err != nil {
		return nil, fmt.Errorf("tmd: %w", err)
	}
	t.TMD = *tmd
	if err := t.loadContentRegion(sections["content"]); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Title) loadContentRegion(region []byte) error {
	records := t.TMD.Records
	t.Contents = make([][]byte, len(records))
	t.ContentGaps = make([][]byte, len(records))
	var off uint64
	for i, r := range records {
		start := off
		need := align16Size(r.Size)
		if start+need > uint64(len(region)) {
			return fmt.Errorf("content %d truncated in region", i)
		}
		t.Contents[i] = append([]byte(nil), region[start:start+need]...)
		if i < len(records)-1 {
			next := alignUp64(start+r.Size, 64)
			if next > start+need {
				t.ContentGaps[i] = append([]byte(nil), region[start+need:next]...)
			}
			off = next
		} else {
			off = start + need
		}
	}
	return nil
}

// ContentPlain returns the decrypted content at list index i, checking its
// SHA-1 hash against the TMD record.
func (t *Title) ContentPlain(index int) ([]byte, error) {
	if index < 0 || index >= len(t.TMD.Records) || index >= len(t.Contents) {
		return nil, errors.New("content index out of range")
	}
	key, err := t.Ticket.TitleKey()
	if err != nil {
		return nil, err
	}
	rec := t.TMD.Records[index]
	dec, err := DecryptContent(t.Contents[index], key, rec.Index, rec.Size)
	if err != nil {
		return nil, err
	}
	if sha1.Sum(dec) != rec.Hash {
		return nil, fmt.Errorf("content %d hash mismatch", index)
	}
	return dec, nil
}

// ContentPlainUnchecked decrypts content index without validating its hash.
func (t *Title) ContentPlainUnchecked(index int) ([]byte, error) {
	if index < 0 || index >= len(t.TMD.Records) || index >= len(t.Contents) {
		return nil, errors.New("content index out of range")
	}
	key, err := t.Ticket.TitleKey()
	if err != nil {
		return nil, err
	}
	rec := t.TMD.Records[index]
	return DecryptContent(t.Contents[index], key, rec.Index, rec.Size)
}

// SetContent encrypts dec with the title key and replaces content index,
// updating the TMD record size and hash like libWiiPy's Title.set_content.
func (t *Title) SetContent(index int, dec []byte) error {
	if index < 0 || index >= len(t.TMD.Records) || index >= len(t.Contents) {
		return errors.New("content index out of range")
	}
	key, err := t.Ticket.TitleKey()
	if err != nil {
		return err
	}
	rec := &t.TMD.Records[index]
	enc, err := EncryptContent(dec, key, rec.Index)
	if err != nil {
		return err
	}
	hash := sha1.Sum(dec)
	rec.Size = uint64(len(dec))
	rec.Hash = hash
	t.Contents[index] = enc
	t.TMD.NumContents = uint16(len(t.TMD.Records))
	return nil
}

// WriteContentRegion writes the content region data in libWiiPy's layout.
func (t *Title) WriteContentRegion(w io.Writer) (int64, error) {
	var written int64
	for i, enc := range t.Contents {
		if i > 0 {
			pad := (64 - written%64) % 64
			if pad > 0 {
				if _, err := w.Write(make([]byte, pad)); err != nil {
					return written, err
				}
				written += pad
			}
		}
		n, err := w.Write(enc)
		written += int64(n)
		if err != nil {
			return written, err
		}
		if pad := (16 - len(enc)%16) % 16; pad > 0 {
			if _, err := w.Write(make([]byte, pad)); err != nil {
				return written, err
			}
			written += int64(pad)
		}
		if i < len(t.Contents)-1 {
			// Match libWiiPy's alignment based on the record's plaintext size.
			start := uint64(written - int64(len(enc)) - int64((16-len(enc)%16)%16))
			next := alignUp64(start+t.TMD.Records[i].Size, 64)
			if next < uint64(written) {
				return written, errors.New("invalid content alignment")
			}
			gapLen := int(next - uint64(written))
			if gapLen > 0 {
				var gap []byte
				if i < len(t.ContentGaps) && len(t.ContentGaps[i]) == gapLen {
					gap = t.ContentGaps[i]
				} else {
					gap = make([]byte, gapLen)
				}
				n, err := w.Write(gap)
				written += int64(n)
				if err != nil {
					return written, err
				}
			}
		}
	}
	return written, nil
}

// WADSectionSource is a streaming WAD writer input.
type WADSectionSource struct {
	Type        [2]byte
	Version     [2]byte
	Cert        []byte
	CRL         []byte
	Ticket      []byte
	TMD         []byte
	ContentSize uint32
	// WriteContent writes exactly the content region bytes (WAD section
	// padding to 64 is added by WriteWAD).
	WriteContent func(io.Writer) (int64, error)
	Meta         []byte
}

type countWriter struct {
	w io.Writer
	n int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// WriteWAD writes a WAD in the exact layout produced by libWiiPy's WAD.dump.
func WriteWAD(w io.Writer, s WADSectionSource) error {
	hdr := make([]byte, 32)
	binary.BigEndian.PutUint32(hdr[0:4], 0x20)
	copy(hdr[4:6], s.Type[:])
	copy(hdr[6:8], s.Version[:])
	binary.BigEndian.PutUint32(hdr[8:12], uint32(len(s.Cert)))
	binary.BigEndian.PutUint32(hdr[12:16], uint32(len(s.CRL)))
	binary.BigEndian.PutUint32(hdr[16:20], uint32(len(s.Ticket)))
	binary.BigEndian.PutUint32(hdr[20:24], uint32(len(s.TMD)))
	binary.BigEndian.PutUint32(hdr[24:28], s.ContentSize)
	binary.BigEndian.PutUint32(hdr[28:32], uint32(len(s.Meta)))
	cw := &countWriter{w: w}
	if _, err := cw.Write(hdr); err != nil {
		return err
	}
	// libWiiPy pads the 32-byte header out to the 64-byte header size.
	if _, err := cw.Write(make([]byte, wadHeaderSize-32)); err != nil {
		return err
	}
	writeSection := func(b []byte) error {
		if _, err := cw.Write(b); err != nil {
			return err
		}
		pad := (64 - cw.n%64) % 64
		if pad > 0 {
			if _, err := cw.Write(make([]byte, pad)); err != nil {
				return err
			}
		}
		return nil
	}
	if err := writeSection(s.Cert); err != nil {
		return err
	}
	if err := writeSection(s.CRL); err != nil {
		return err
	}
	if err := writeSection(s.Ticket); err != nil {
		return err
	}
	if err := writeSection(s.TMD); err != nil {
		return err
	}
	src := &countWriter{w: w, n: cw.n}
	if s.WriteContent != nil {
		if _, err := s.WriteContent(src); err != nil {
			return err
		}
	}
	cw.n = src.n
	pad := (64 - cw.n%64) % 64
	if pad > 0 {
		if _, err := cw.Write(make([]byte, pad)); err != nil {
			return err
		}
	}
	if err := writeSection(s.Meta); err != nil {
		return err
	}
	return nil
}

// WriteWAD streams the title as an installable WAD.
func (t *Title) WriteWAD(w io.Writer) error {
	t.TMD.NumContents = uint16(len(t.TMD.Records))
	tmd := t.TMD.Dump()
	ticket := t.Ticket.Dump()
	size := ContentRegionSize(t.TMD.Records)
	if size > 0xffffffff {
		return errors.New("content region too large for WAD")
	}
	wtype := t.Type
	if wtype == ([2]byte{}) {
		copy(wtype[:], "Is")
	}
	return WriteWAD(w, WADSectionSource{
		Type:        wtype,
		Version:     t.Version,
		Cert:        t.CertChain,
		CRL:         t.CRL,
		Ticket:      ticket,
		TMD:         tmd,
		ContentSize: uint32(size),
		WriteContent: func(dst io.Writer) (int64, error) {
			return t.WriteContentRegion(dst)
		},
		Meta: t.Meta,
	})
}

// DumpWAD serializes the title into a complete WAD in memory.
func (t *Title) DumpWAD() ([]byte, error) {
	var buf bytes.Buffer
	if err := t.WriteWAD(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
