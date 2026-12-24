// Package channelpkg prepares existing homebrew channel WADs for native EC downloads.
package channelpkg

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/wii-tools/wadlib"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Manifest struct {
	TitleID  string   `json:"title_id"`
	Version  uint16   `json:"version"`
	Contents []string `json:"contents"`
	SDApp    string   `json:"sd_app,omitempty"`
	// Kind is "channel" for packages synthesized by the server, "installer"
	// for a reviewed app-specific SD installer, and empty for imported WADs.
	Kind string `json:"kind,omitempty"`
	// Recipe identifies the server-controlled on-demand patch recipe that
	// produced this channel. Stock licensed WADs have no recipe marker.
	Recipe string `json:"recipe,omitempty"`
	// Source is the WAD a recipe package was built from. Its version is the
	// WAD's own, which may differ from the catalog's.
	Source string `json:"source,omitempty"`
}

// 00010002 is the system-title range (the Shop Channel itself, for example).
// Packages here are application/channel titles: 00010000, 00010001, 00010004...
var TitlePattern = regexp.MustCompile(`(?i)^0001000[013456789a-f][0-9a-f]{8}$`)

// SystemChannels are the system titles (00010002) the shop may install from a
// retail WAD: channels a console can be missing and that nothing else patches.
// The Wii Shop Channel itself is left out (it would replace the patched shop),
// as are the News and Forecast Channels (the stock WAD would replace WiiLink's
// patched ones) and the vWii-only Wii U Menu.
var SystemChannels = map[string]string{
	"0001000248415941": "Photo Channel 1.1",
	"000100024841594b": "Photo Channel 1.1 (Korea)",
	"0001000248414141": "Photo Channel 1.0",
	"0001000248414341": "Mii Channel",
	"000100024841434b": "Mii Channel (Korea)",
}

// RecipeSystemChannels are WiiLink-patched system-channel IDs. They may be
// served from a recipe package, but Importable deliberately rejects stock WAD
// imports for these titles.
var RecipeSystemChannels = map[string]string{
	"0001000248414645": "Forecast Channel (USA)",
	"0001000248414650": "Forecast Channel (PAL)",
	"000100024841464a": "Forecast Channel (Japan)",
	"0001000248414745": "News Channel (USA)",
	"0001000248414750": "News Channel (PAL)",
	"000100024841474a": "News Channel (Japan)",
}

// Installable reports whether a stored package may exist for this title: an
// application title (TitlePattern) or one of the SystemChannels.
func Installable(titleID string) bool {
	if TitlePattern.MatchString(titleID) {
		return true
	}
	_, ok := SystemChannels[strings.ToLower(titleID)]
	if ok {
		return true
	}
	_, ok = RecipeSystemChannels[strings.ToLower(titleID)]
	return ok
}

var FilePattern = regexp.MustCompile(`(?i)^(tmd(\.[0-9]{1,5})?|[0-9a-f]{8})$`)

// Import validates every decrypted content before atomically publishing a new package.
// Tickets are private and must only be returned through authenticated ECS requests.
func Import(input, root string) (m Manifest, err error) {
	return importPackage(input, root, "", "", "", false)
}

// ImportSDInstaller labels an operator-reviewed, app-specific native installer.
// The executable must be built for this exact slug; ZIP files are not channels.
func ImportSDInstaller(input, root, slug string) (Manifest, error) {
	if !ValidSDApp(slug) {
		return Manifest{}, errors.New("invalid SD installer app slug")
	}
	return importPackage(input, root, slug, "installer", "", false)
}

// ImportChannel atomically publishes a real retail WAD (Virtual Console,
// WiiWare, DLC, channels, IOS) as a fakesigned package. The WAD supplies its
// own title ID, which must equal expectedTitle (the catalog's), so a console
// already holding that title installs this exact release. Unlike Publish the
// package is not labelled for an SD installer app (SDApp is empty).
func ImportChannel(wad []byte, root, expectedTitle string) (Manifest, error) {
	expectedTitle = strings.ToLower(expectedTitle)
	if !Importable(expectedTitle) {
		return Manifest{}, errors.New("invalid title ID")
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return Manifest{}, err
	}
	tmp, err := os.CreateTemp(root, ".import-*.wad")
	if err != nil {
		return Manifest{}, err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(wad); err != nil {
		tmp.Close()
		return Manifest{}, err
	}
	if err := tmp.Close(); err != nil {
		return Manifest{}, err
	}
	return importPackage(name, root, "", "channel", expectedTitle, true)
}

// ImportChannelFile is ImportChannel for a WAD that is already on disk.
func ImportChannelFile(path, root, expectedTitle string) (Manifest, error) {
	expectedTitle = strings.ToLower(expectedTitle)
	if !Importable(expectedTitle) {
		return Manifest{}, errors.New("invalid title ID")
	}
	return importPackage(path, root, "", "channel", expectedTitle, true)
}

// Importable reports whether an externally supplied WAD may be imported.
// Forecast and News are intentionally absent: their stock WADs must never
// replace the WiiLink-patched recipes served under the same title IDs.
func Importable(titleID string) bool {
	if TitlePattern.MatchString(titleID) {
		return true
	}
	_, ok := SystemChannels[strings.ToLower(titleID)]
	return ok
}

// Publish atomically installs a freshly synthesized channel, replacing any
// older package with the same title. It is only called for packages the server
// built itself; the same validation as Import is applied first.
func Publish(wad []byte, root, slug, titleID string) (Manifest, error) {
	if !ValidSDApp(slug) {
		return Manifest{}, errors.New("invalid app slug")
	}
	titleID = strings.ToLower(titleID)
	if !TitlePattern.MatchString(titleID) {
		return Manifest{}, errors.New("invalid title ID")
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return Manifest{}, err
	}
	tmp, err := os.CreateTemp(root, ".publish-*.wad")
	if err != nil {
		return Manifest{}, err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(wad); err != nil {
		tmp.Close()
		return Manifest{}, err
	}
	if err := tmp.Close(); err != nil {
		return Manifest{}, err
	}
	return importPackage(name, root, slug, "channel", titleID, true)
}

func importPackage(input, root, slug, kind, expectedTitle string, replace bool) (m Manifest, err error) {
	m.SDApp = slug
	m.Kind = kind
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("malformed WAD: %v", recovered)
		}
	}()
	st, err := os.Stat(input)
	if err != nil {
		return m, err
	}
	if st.Size() < 32 || st.Size() > 512<<20 {
		return m, errors.New("WAD must be 32 bytes to 512 MiB")
	}
	file, err := os.Open(input)
	if err != nil {
		return m, err
	}
	defer file.Close()
	w, dataAt, err := loadWADTables(file, st.Size())
	if err != nil {
		return m, err
	}
	m.TitleID = fmt.Sprintf("%016x", w.TMD.TitleID)
	m.TitleID = strings.ToLower(m.TitleID)
	m.Version = w.TMD.TitleVersion
	// A system channel only comes in through ImportChannel, which names it.
	if !TitlePattern.MatchString(m.TitleID) && (expectedTitle == "" || !Importable(m.TitleID)) {
		return m, errors.New("only application-channel title IDs are accepted; IOS titles are excluded")
	}
	if expectedTitle != "" && m.TitleID != strings.ToLower(expectedTitle) {
		return m, errors.New("channel title ID does not match the catalog")
	}
	if w.Ticket.TitleID != w.TMD.TitleID || len(w.TMD.Contents) == 0 {
		return m, errors.New("inconsistent ticket/TMD/content table")
	}
	ids := map[uint32]bool{}
	indices := map[uint16]bool{}
	bootFound := false
	for _, c := range w.TMD.Contents {
		if ids[c.ID] || indices[c.Index] {
			return m, errors.New("duplicate content ID or index")
		}
		ids[c.ID] = true
		indices[c.Index] = true
		if c.Index == w.TMD.BootIndex {
			bootFound = true
		}
		m.Contents = append(m.Contents, fmt.Sprintf("%08x", c.ID))
	}
	// DLC (00010005) is data for a game, never launched: its TMD's boot
	// index need not name a content.
	if !bootFound && !strings.HasPrefix(m.TitleID, "00010005") {
		return m, errors.New("missing boot content")
	}
	if err = os.MkdirAll(root, 0755); err != nil {
		return m, err
	}
	dest := filepath.Join(root, m.TitleID)
	if _, e := os.Stat(dest); !os.IsNotExist(e) && !replace {
		return m, errors.New("title already exists; import into a new staging store for review")
	}
	stage, err := os.MkdirTemp(root, ".import-")
	if err != nil {
		return m, err
	}
	defer os.RemoveAll(stage)
	write := func(name string, b []byte, mode os.FileMode) error {
		return os.WriteFile(filepath.Join(stage, name), b, mode)
	}
	tmd, err := w.GetTMD()
	if err != nil {
		return m, err
	}
	if err = FakesignTMD(tmd); err != nil {
		return m, err
	}
	tmd = append(tmd, w.CertificateChain...)
	if err = write("tmd", tmd, 0644); err != nil {
		return m, err
	}
	if err = write(fmt.Sprintf("tmd.%d", m.Version), tmd, 0644); err != nil {
		return m, err
	}
	pickKeyType(&w.Ticket, w.TMD.Contents, file, dataAt, filepath.Join(stage, "probe"))
	key := w.Ticket.GetTitleKey()
	for i, c := range w.TMD.Contents {
		// Contents follow one another in TMD order, each aligned to 64 bytes.
		size := int64(c.Size+15) &^ 15
		if c.Size > uint64(st.Size()) || dataAt+size > st.Size() {
			return m, fmt.Errorf("content %08x is not in the WAD", c.ID)
		}
		section := io.NewSectionReader(file, dataAt, size)
		if err = copyContent(filepath.Join(stage, m.Contents[i]), section, key, c); err != nil {
			return m, err
		}
		dataAt += (size + 63) &^ 63
	}
	// A ticket dumped from another console carries that console's ID and
	// ECDH data. Common tickets (console ID 0) install everywhere; personal
	// leftovers would otherwise fail with a device-ID mismatch on every other
	// console. FakesignTicket below signs the corrected fields.
	w.Ticket.ConsoleID = 0
	w.Ticket.ECDHData = [60]byte{}
	ticket, err := w.GetTicket()
	if err != nil {
		return m, err
	}
	if err = FakesignTicket(ticket); err != nil {
		return m, err
	}
	if err = write("ticket.bin", ticket, 0600); err != nil {
		return m, err
	}
	if err = write("certs.bin", w.CertificateChain, 0600); err != nil {
		return m, err
	}
	manifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return m, err
	}
	if err = write("manifest.json", manifest, 0644); err != nil {
		return m, err
	}
	if err = os.Chmod(stage, 0755); err != nil {
		return m, err
	}
	if !replace {
		return m, os.Rename(stage, dest)
	}
	// Rename the old package aside, move the new one in, then delete the old
	// files. Requests that already opened a file keep their handle; new
	// requests see one complete package or the other.
	old, err := os.MkdirTemp(root, ".old-")
	if err != nil {
		return m, err
	}
	if err = os.Remove(old); err != nil {
		return m, err
	}
	hadOld := true
	if err = os.Rename(dest, old); err != nil {
		if !os.IsNotExist(err) {
			return m, err
		}
		hadOld = false
	}
	if err = os.Rename(stage, dest); err != nil {
		if hadOld {
			_ = os.Rename(old, dest)
		}
		return m, err
	}
	if hadOld {
		_ = os.RemoveAll(old)
	}
	return m, nil
}

// pickKeyType sets the ticket's common key index (0x1F1) to the one whose key
// decrypts the contents. Some archive WADs were fakesigned by tools that left
// junk there, or the Korean key's 1 in a Japanese ticket (Samba de Amigo DLC).
// IOS only knows 0 (common), 1 (Korean) and 2 (vWii) and refuses the rest, and
// Dolphin stops on a "Bad common key index" panic. The smallest content is
// tried; if no key fits it, the import reports the content as damaged.
func pickKeyType(ticket *wadlib.Ticket, contents []wadlib.ContentRecord, file io.ReaderAt, at int64, scratch string) {
	defer os.Remove(scratch)
	keyType := ticket.KeyType
	if keyType > wadlib.KeyTypevWii {
		keyType = wadlib.KeyTypeCommon
	}
	ticket.KeyType = keyType
	var probe wadlib.ContentRecord
	var probeAt int64
	for i, c := range contents {
		if i == 0 || c.Size < probe.Size {
			probe, probeAt = c, at
		}
		at += (int64(c.Size) + 63) &^ 63
	}
	if len(contents) == 0 {
		return
	}
	for _, try := range []wadlib.KeyType{keyType, wadlib.KeyTypeCommon, wadlib.KeyTypeKoren, wadlib.KeyTypevWii} {
		ticket.KeyType = try
		section := io.NewSectionReader(file, probeAt, int64(probe.Size+15)&^15)
		if copyContent(scratch, section, ticket.GetTitleKey(), probe) == nil {
			return
		}
	}
	ticket.KeyType = keyType
}

// loadWADTables reads everything of a WAD but its contents, and where those
// start. Contents stay on disk: a song pack is over 100 MB, and holding it in
// memory a few times over ran the server out of it.
func loadWADTables(file io.ReaderAt, size int64) (*wadlib.WAD, int64, error) {
	section := func(at, length int64) ([]byte, error) {
		if length > 16<<20 || at+length > size {
			return nil, errors.New("contents as described in header were in sum larger than the WAD")
		}
		b := make([]byte, length)
		_, err := io.ReadFull(io.NewSectionReader(file, at, length), b)
		return b, err
	}
	align := func(n uint32) int64 { return (int64(n) + 63) &^ 63 }
	w := new(wadlib.WAD)
	head, err := section(0, 0x20)
	if err != nil {
		return nil, 0, err
	}
	if !bytes.Equal(head[:4], []byte{0, 0, 0, 0x20}) {
		return nil, 0, errors.New("header should be 32 bytes in default Nintendo configuration")
	}
	if err = w.LoadHeader(head); err != nil {
		return nil, 0, err
	}
	at := int64(64)
	if w.CertificateChain, err = section(at, int64(w.Header.CertificateSize)); err != nil {
		return nil, 0, err
	}
	at += align(w.Header.CertificateSize)
	if w.CertificateRevocationList, err = section(at, int64(w.Header.CRLSize)); err != nil {
		return nil, 0, err
	}
	at += align(w.Header.CRLSize)
	ticket, err := section(at, int64(w.Header.TicketSize))
	if err != nil {
		return nil, 0, err
	}
	if err = w.LoadTicket(ticket); err != nil {
		return nil, 0, err
	}
	at += align(w.Header.TicketSize)
	tmd, err := section(at, int64(w.Header.TMDSize))
	if err != nil {
		return nil, 0, err
	}
	if err = w.LoadTMD(tmd); err != nil {
		return nil, 0, err
	}
	return w, at + align(w.Header.TMDSize), nil
}

// copyContent writes one encrypted content to path and checks its plaintext
// against the TMD on the way.
func copyContent(path string, encrypted io.Reader, key [16]byte, record wadlib.ContentRecord) error {
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return err
	}
	var iv [16]byte
	binary.BigEndian.PutUint16(iv[:], record.Index)
	decrypt := cipher.NewCBCDecrypter(block, iv[:])
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer out.Close()
	hash, left := sha1.New(), record.Size
	buffer, plain := make([]byte, 1<<20), make([]byte, 1<<20)
	for {
		n, err := io.ReadFull(encrypted, buffer)
		if err == io.EOF {
			break
		}
		if err != nil && err != io.ErrUnexpectedEOF {
			return err
		}
		n &^= 15
		if _, err := out.Write(buffer[:n]); err != nil {
			return err
		}
		decrypt.CryptBlocks(plain[:n], buffer[:n])
		take := uint64(n)
		if take > left {
			take = left
		}
		hash.Write(plain[:take])
		left -= take
	}
	if left != 0 || !bytes.Equal(hash.Sum(nil), record.Hash[:]) {
		return fmt.Errorf("content %08x does not match its TMD", record.ID)
	}
	return out.Close()
}

func Load(root, title string) (Manifest, error) {
	var m Manifest
	title = strings.ToLower(title)
	if !Installable(title) {
		return m, errors.New("invalid title ID")
	}
	b, e := os.ReadFile(filepath.Join(root, title, "manifest.json"))
	if e != nil {
		return m, e
	}
	e = json.Unmarshal(b, &m)
	if e == nil && strings.ToLower(m.TitleID) != title {
		e = errors.New("manifest title mismatch")
	}
	return m, e
}
func (m Manifest) Allows(name string) bool {
	name = strings.ToLower(name)
	if !FilePattern.MatchString(name) {
		return false
	}
	if name == "tmd" || name == fmt.Sprintf("tmd.%d", m.Version) {
		return true
	}
	if strings.HasPrefix(name, "tmd") {
		return false
	}
	for _, n := range m.Contents {
		if strings.EqualFold(n, name) {
			return true
		}
	}
	return false
}
