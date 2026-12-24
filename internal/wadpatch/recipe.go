package wadpatch

import (
	"bytes"
	"context"
	"crypto/sha1"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultNUSBase     = "http://nus.cdn.shop.wii.com/ccs/download"
	DefaultPatcherBase = "https://patcher.wiilink24.com"
	maxTitleContents   = 512 << 20
)

// HTTPDoer is the subset of http.Client used by the recipe runner.
type HTTPDoer interface {
	Do(*http.Request) (*http.Response, error)
}

// ContentPatch applies a WiiLink bsdiff patch to a content's position in the
// TMD record list. ContentIndex is not the content ID.
type ContentPatch struct {
	ContentIndex uint16
	Name         string
}

// Recipe describes a reproducible title patch recipe. It contains only
// metadata and patch references; base contents are fetched from NUS at build
// time (or from an original WAD when WADURL is set) and patched contents are
// never stored as static WADs.
type Recipe struct {
	ID                string
	TitleID           string
	Version           uint16
	PatcherFolder     string
	Patches           []ContentPatch
	BuildKind         string
	TicketURL         string
	WADURL            string
	ReplaceHost       string
	TicketFromPatcher bool
	TMDFromPatcher    bool
	Region            *uint16
	Fakesign          bool
	NUSBase           string
	PatcherBase       string
}

func (r Recipe) validate() error {
	if strings.TrimSpace(r.ID) == "" {
		return errors.New("recipe ID is required")
	}
	if len(r.TitleID) != 16 {
		return errors.New("recipe title ID must contain 16 hex characters")
	}
	for _, c := range r.TitleID {
		if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
			return errors.New("recipe title ID is not hexadecimal")
		}
	}
	// Version 0 is a real Wii title version (hundreds of WiiWare/VC games),
	// but NUS-sourced recipes use it to mean "unpinned". A source WAD pins
	// version 0 by checking the WAD's own TMD.
	if r.Version == 0 && r.WADURL == "" {
		return errors.New("recipe TMD version must be pinned")
	}
	if (r.TicketFromPatcher || r.TMDFromPatcher || len(r.Patches) > 0) && r.PatcherFolder == "" {
		return errors.New("recipe needs a WiiLink patch folder")
	}
	if r.BuildKind != "" && r.BuildKind != "revivemii-youtube" && r.BuildKind != "wiimmfi-wad-game" {
		return errors.New("unknown recipe build kind")
	}
	if r.BuildKind == "revivemii-youtube" && r.TicketURL == "" {
		return errors.New("ReviveMii recipe needs a ticket URL")
	}
	if r.BuildKind == "wiimmfi-wad-game" && len(r.Patches) > 0 {
		return errors.New("Wiimmfi WAD-game recipes cannot also apply content patches")
	}
	if r.WADURL != "" && len(r.Patches) > 0 {
		return errors.New("source-WAD recipes cannot also apply content patches")
	}
	for _, p := range r.Patches {
		if p.Name == "" || strings.ContainsAny(p.Name, `/\`) {
			return errors.New("invalid patch name")
		}
	}
	return nil
}

// Build fetches a pinned NUS title, applies recipe-specific content patches
// and title transformations, applies optional WiiLink ticket/TMD artifacts,
// and returns the installable title. HTTP responses and total content bytes
// are bounded to prevent an unexpected source response from growing memory
// without limit.
func Build(ctx context.Context, client HTTPDoer, recipe Recipe) (*Title, error) {
	if client == nil {
		return nil, errors.New("nil HTTP client")
	}
	if err := recipe.validate(); err != nil {
		return nil, err
	}
	if recipe.WADURL != "" {
		return buildFromWAD(ctx, client, recipe)
	}
	nusBase := strings.TrimRight(recipe.NUSBase, "/")
	if nusBase == "" {
		nusBase = DefaultNUSBase
	}
	patchBase := strings.TrimRight(recipe.PatcherBase, "/")
	if patchBase == "" {
		patchBase = DefaultPatcherBase
	}
	tid := strings.ToLower(recipe.TitleID)
	titleURL := nusBase + "/" + tid

	tmdRaw, err := getBounded(ctx, client, titleURL+"/tmd."+strconv.Itoa(int(recipe.Version)), 4<<20)
	if err != nil {
		return nil, fmt.Errorf("download NUS TMD: %w", err)
	}
	tmd, err := ParseTMD(tmdRaw)
	if err != nil {
		return nil, fmt.Errorf("parse NUS TMD: %w", err)
	}
	if tmd.TitleIDHex() != tid || tmd.TitleVersion != recipe.Version {
		return nil, errors.New("NUS TMD does not match pinned title ID/version")
	}

	var ticketRaw []byte
	if recipe.TicketURL != "" {
		ticketRaw, err = getBounded(ctx, client, recipe.TicketURL, 1<<20)
	} else if recipe.TicketFromPatcher {
		ticketRaw, err = getBounded(ctx, client, patchBase+"/"+strings.ToLower(recipe.PatcherFolder)+"/"+tid+".tik", 1<<20)
	} else {
		ticketRaw, err = getBounded(ctx, client, titleURL+"/cetk", 1<<20)
	}
	if err != nil {
		return nil, fmt.Errorf("download ticket: %w", err)
	}
	ticket, err := ParseTicket(ticketRaw)
	if err != nil {
		return nil, fmt.Errorf("parse ticket: %w", err)
	}
	if ticket.TitleIDHex() != tid {
		return nil, errors.New("ticket title ID does not match pinned title ID")
	}
	// The ticket's own version says nothing: WiiLink's ticket for the American
	// Everybody Votes Channel is numbered 256 and opens version 512. A ticket
	// that does not fit fails below, where every content is checked.
	key, err := ticket.TitleKey()
	if err != nil {
		return nil, fmt.Errorf("decrypt title key: %w", err)
	}

	certs, err := downloadCertChain(ctx, client, nusBase)
	if err != nil {
		return nil, fmt.Errorf("download certificate chain: %w", err)
	}
	title := NewTitle()
	title.CertChain = certs
	title.Ticket = *ticket
	title.TMD = *tmd
	title.Contents = make([][]byte, len(tmd.Records))
	var totalContentSize uint64
	for i, rec := range tmd.Records {
		if rec.Size > maxTitleContents || totalContentSize > maxTitleContents-align16Size(rec.Size) {
			return nil, errors.New("NUS title contents exceed the 512 MiB build limit")
		}
		totalContentSize += align16Size(rec.Size)
		cid := fmt.Sprintf("%08x", rec.ID)
		enc, err := getBounded(ctx, client, titleURL+"/"+cid, 128<<20)
		if err != nil {
			return nil, fmt.Errorf("download content %s: %w", cid, err)
		}
		if uint64(len(enc)) < align16Size(rec.Size) {
			return nil, fmt.Errorf("content %s is shorter than its TMD size", cid)
		}
		enc = enc[:align16Size(rec.Size)]
		dec, err := DecryptContent(enc, key, rec.Index, rec.Size)
		if err != nil {
			return nil, fmt.Errorf("decrypt content %s: %w", cid, err)
		}
		if sha1Sum(dec) != rec.Hash {
			return nil, fmt.Errorf("content %s does not match its NUS TMD", cid)
		}
		title.Contents[i] = enc
	}

	patchedPlain := make(map[int][]byte)
	for _, patch := range recipe.Patches {
		index := int(patch.ContentIndex)
		if index >= len(title.TMD.Records) {
			return nil, fmt.Errorf("patch %s content index %d is out of range", patch.Name, index)
		}
		patchURL := patchBase + "/bsdiff/" + strings.ToLower(recipe.PatcherFolder) + "/" + patch.Name + ".bsdiff"
		patchData, err := getBounded(ctx, client, patchURL, 128<<20)
		if err != nil {
			return nil, fmt.Errorf("download patch %s: %w", patch.Name, err)
		}
		plain, err := title.ContentPlain(index)
		if err != nil {
			return nil, fmt.Errorf("read source for patch %s: %w", patch.Name, err)
		}
		patched, err := ApplyBSDiff(plain, patchData)
		if err != nil {
			return nil, fmt.Errorf("apply patch %s: %w", patch.Name, err)
		}
		if err := title.SetContent(index, patched); err != nil {
			return nil, fmt.Errorf("store patch %s: %w", patch.Name, err)
		}
		patchedPlain[index] = patched
	}

	switch recipe.BuildKind {
	case "revivemii-youtube":
		if err := patchReviveMiiYouTube(title, recipe.ReplaceHost); err != nil {
			return nil, err
		}
	case "wiimmfi-wad-game":
		if err := patchWiimmfiWADGame(title); err != nil {
			return nil, err
		}
	}

	tmdChanged := len(recipe.Patches) > 0 || recipe.BuildKind != ""
	if recipe.TMDFromPatcher {
		// WiiLink publishes the patched TMD as <folder>/<folder>.tmd. The
		// filename preserves the folder's spelling, while the URL directory
		// is lowercase.
		tmdURL := patchBase + "/" + strings.ToLower(recipe.PatcherFolder) + "/" + recipe.PatcherFolder + ".tmd"
		patchedTMD, err := getBounded(ctx, client, tmdURL, 4<<20)
		if err != nil {
			return nil, fmt.Errorf("download patched TMD: %w", err)
		}
		patched, parseErr := ParseTMD(patchedTMD)
		err = parseErr
		if err != nil {
			return nil, fmt.Errorf("parse patched TMD: %w", err)
		}
		if patched.TitleIDHex() != tid || patched.TitleVersion != recipe.Version || len(patched.Records) != len(title.Contents) {
			return nil, errors.New("patched TMD does not match title ID, pinned version, or content count")
		}
		title.TMD = *patched
		for i := range title.TMD.Records {
			record := &title.TMD.Records[i]
			// Like WiiLink's own patcher: its TMD keeps old sizes and hashes for
			// the contents it patches, and those are written anew.
			if plain, ok := patchedPlain[i]; ok {
				record.Size, record.Hash = uint64(len(plain)), sha1Sum(plain)
				if record.Index != tmd.Records[i].Index {
					return nil, fmt.Errorf("patched TMD content %d has another index", i)
				}
				continue
			}
			plain, err := title.ContentPlainUnchecked(i)
			if err != nil {
				return nil, fmt.Errorf("patched TMD content %d: %w", i, err)
			}
			if uint64(len(plain)) != record.Size || sha1Sum(plain) != record.Hash {
				return nil, fmt.Errorf("patched TMD content %d does not match patched data", i)
			}
		}
		if err := title.TMD.Fakesign(); err != nil {
			return nil, err
		}
	}

	if recipe.Region != nil {
		title.TMD.Region = *recipe.Region
		tmdChanged = true
	}
	// Any content, region, or metadata change invalidates the NUS TMD
	// signature. Fakesign it unless a validated patcher TMD was supplied.
	if tmdChanged && !recipe.TMDFromPatcher {
		if err := title.TMD.Fakesign(); err != nil {
			return nil, err
		}
	}
	if recipe.Fakesign {
		if err := title.TMD.Fakesign(); err != nil {
			return nil, err
		}
		if err := title.Ticket.Fakesign(); err != nil {
			return nil, err
		}
	}
	if err := ensureTicketAccepted(title); err != nil {
		return nil, err
	}
	return title, nil
}

// buildFromWAD uses an original retail WAD as the recipe source. Paid WiiWare
// and Virtual Console tickets are not published on NUS (/cetk returns 404), so
// their WAD ticket is the reliable source of the title key. The unpatched WAD
// is never cached; only the resulting split contents are published.
func buildFromWAD(ctx context.Context, client HTTPDoer, recipe Recipe) (*Title, error) {
	raw, err := getBounded(ctx, client, recipe.WADURL, maxTitleContents)
	if err != nil {
		return nil, fmt.Errorf("download source WAD: %w", err)
	}
	title, err := LoadWAD(raw)
	if err != nil {
		return nil, fmt.Errorf("parse source WAD: %w", err)
	}
	tid := strings.ToLower(recipe.TitleID)
	if title.TMD.TitleIDHex() != tid || title.Ticket.TitleIDHex() != tid {
		return nil, errors.New("source WAD title ID does not match recipe")
	}
	// The WAD is the release: its own version is the right one, whatever the
	// catalog says. Regions number their releases separately, and refusing a
	// good WAD over the number kept European and Japanese games from being
	// prepared at all.
	title.SourceURL = recipe.WADURL
	if err := normalizeSourceTicket(title); err != nil {
		return nil, err
	}
	if len(title.CertChain) == 0 {
		// Some dumped WADs drop the chain; use NUS's, as the NUS path does.
		nusBase := strings.TrimRight(recipe.NUSBase, "/")
		if nusBase == "" {
			nusBase = DefaultNUSBase
		}
		certs, err := downloadCertChain(ctx, client, nusBase)
		if err != nil {
			return nil, fmt.Errorf("download certificate chain: %w", err)
		}
		title.CertChain = certs
	}
	switch recipe.BuildKind {
	case "wiimmfi-wad-game":
		if err := patchWiimmfiWADGame(title); err != nil {
			return nil, err
		}
	case "revivemii-youtube":
		if err := patchReviveMiiYouTube(title, recipe.ReplaceHost); err != nil {
			return nil, err
		}
	}
	tmdChanged := recipe.BuildKind != ""
	if recipe.Region != nil {
		title.TMD.Region = *recipe.Region
		tmdChanged = true
	}
	if tmdChanged && !recipe.TMDFromPatcher {
		if err := title.TMD.Fakesign(); err != nil {
			return nil, err
		}
	}
	if recipe.Fakesign {
		if err := title.TMD.Fakesign(); err != nil {
			return nil, err
		}
		if err := title.Ticket.Fakesign(); err != nil {
			return nil, err
		}
	}
	if err := ensureTicketAccepted(title); err != nil {
		return nil, err
	}
	return title, nil
}

// normalizeSourceTicket repairs tickets from dumped WADs. Some fakesigning
// tools brute-force bytes 0x1F1-0x1F2, overwriting the common-key index
// (e.g. 0xF4). IOS refuses such a ticket on import (ES_INVALID_TICKET, shown
// by the Shop as a transaction failure), even though libWiiPy-style readers
// fall back to the retail key and decrypt it. The real index is the one whose
// key decrypts a content to its TMD hash; the ticket is then re-fakesigned.
// A ticket that is already valid and Nintendo-signed is left untouched.
func normalizeSourceTicket(title *Title) error {
	if len(title.TMD.Records) == 0 || len(title.Contents) == 0 {
		return errors.New("source WAD has no contents")
	}
	probe := 0
	for i, record := range title.TMD.Records {
		if record.Size < title.TMD.Records[probe].Size {
			probe = i
		}
	}
	original := title.Ticket.CommonKeyIndex
	candidates := []byte{0, 1, 2}
	if original <= 2 {
		candidates = append([]byte{original}, candidates...)
	}
	found := false
	for _, index := range candidates {
		title.Ticket.CommonKeyIndex = index
		if _, err := title.ContentPlain(probe); err == nil {
			found = true
			break
		}
	}
	if !found {
		title.Ticket.CommonKeyIndex = original
		return errors.New("source WAD ticket does not decrypt its contents with any common key")
	}
	if title.Ticket.CommonKeyIndex == original && title.Ticket.Signature != ([256]byte{}) {
		return nil // untouched retail ticket
	}
	return title.Ticket.Fakesign()
}

// patchWiimmfiWADGame mirrors WiiWare-Patcher's selection of 00000001.app:
// Sharpii names unpacked contents by their TMD content index, so this is the
// record whose Index is 1, not the record whose content ID is 1.
func patchWiimmfiWADGame(title *Title) error {
	if title == nil {
		return errors.New("nil WAD game title")
	}
	position := -1
	for i, record := range title.TMD.Records {
		if record.Index != 1 {
			continue
		}
		if position >= 0 {
			return errors.New("WAD game has multiple content index 1 records")
		}
		position = i
	}
	if position < 0 {
		return errors.New("WAD game is missing 00000001.app (content index 1)")
	}
	plain, err := title.ContentPlain(position)
	if err != nil {
		return fmt.Errorf("read 00000001.app: %w", err)
	}
	patched, err := PatchWiiWare(plain)
	if err != nil {
		return fmt.Errorf("apply Wiimmfi WAD-game patch: %w", err)
	}
	if err := title.SetContent(position, patched); err != nil {
		return fmt.Errorf("store patched 00000001.app: %w", err)
	}
	return nil
}

func contentPosition(title *Title, recordIndex uint16) (int, error) {
	for i, record := range title.TMD.Records {
		if record.Index == recordIndex {
			return i, nil
		}
	}
	return 0, fmt.Errorf("content record index %d not found", recordIndex)
}

func patchReviveMiiYouTube(title *Title, replacementHost string) error {
	if replacementHost == "" {
		replacementHost = "http://ytv2.nossl.revivemii.xyz"
	}
	appPosition, err := contentPosition(title, 1)
	if err != nil {
		return err
	}
	appData, err := title.ContentPlain(appPosition)
	if err != nil {
		return fmt.Errorf("read YouTube app content: %w", err)
	}
	patchedApp, err := PatchWiiWare(appData)
	if err != nil {
		return fmt.Errorf("patch YouTube app content: %w", err)
	}
	if err := title.SetContent(appPosition, patchedApp); err != nil {
		return err
	}

	archivePosition, err := contentPosition(title, 2)
	if err != nil {
		return err
	}
	archiveData, err := title.ContentPlain(archivePosition)
	if err != nil {
		return fmt.Errorf("read YouTube U8 content: %w", err)
	}
	archive, err := LoadU8(archiveData)
	if err != nil {
		return fmt.Errorf("parse YouTube U8 content: %w", err)
	}
	pcf, err := archive.OpenFile("config/common.pcf")
	if err != nil {
		return err
	}
	oldPCF := []byte("dummy=1")
	if !bytes.Contains(pcf.Data, oldPCF) {
		return errors.New("YouTube common.pcf marker not found")
	}
	// ReviveMii's original Python patcher opens the config in text mode; its
	// universal-newline handling converts CRLF input to LF before writing.
	pcf.Data = bytes.ReplaceAll(pcf.Data, []byte("\r\n"), []byte("\n"))
	pcf.Data = bytes.ReplaceAll(pcf.Data, oldPCF, []byte("relax=2"))

	swf, err := archive.OpenFile("trusted/wii_shim.swf")
	if err != nil {
		return err
	}
	patchedSWF, err := ReplaceInSWF(swf.Data, "https://www.youtube.com", replacementHost)
	if err != nil {
		return fmt.Errorf("patch YouTube SWF: %w", err)
	}
	swf.Data = patchedSWF
	patchedArchive, err := archive.Dump()
	if err != nil {
		return fmt.Errorf("repack YouTube U8: %w", err)
	}
	if err := title.SetContent(archivePosition, patchedArchive); err != nil {
		return err
	}
	return nil
}

func sha1Sum(data []byte) [20]byte { return sha1.Sum(data) }

func downloadCertChain(ctx context.Context, client HTTPDoer, nusBase string) ([]byte, error) {
	menuURL := strings.TrimRight(nusBase, "/") + "/0000000100000002"
	tmd, err := getBounded(ctx, client, menuURL+"/tmd.513", 4<<20)
	if err != nil {
		return nil, err
	}
	cetk, err := getBounded(ctx, client, menuURL+"/cetk", 1<<20)
	if err != nil {
		return nil, err
	}
	const (
		ticketSize = 0x2a4
		certSize   = 768
	)
	if len(cetk) < ticketSize+certSize+1024 || len(tmd) < 0x328+certSize {
		return nil, errors.New("NUS certificate source is truncated")
	}
	chain := make([]byte, 0, 2560)
	chain = append(chain, cetk[ticketSize+certSize:]...) // CA (1024)
	chain = append(chain, tmd[0x328:0x328+certSize]...)  // CP/TMD (768)
	chain = append(chain, cetk[ticketSize:ticketSize+certSize]...)
	if len(chain) != 2560 {
		return nil, errors.New("unexpected NUS certificate-chain size")
	}
	return chain, nil
}

// SourceError is a failed download. Status is the HTTP status, or 0 when the
// connection itself failed.
type SourceError struct {
	Status int
	Err    error
}

func (e *SourceError) Error() string { return e.Err.Error() }
func (e *SourceError) Unwrap() error { return e.Err }

// Gone reports whether the source answered that the file does not exist.
func (e *SourceError) Gone() bool {
	return e.Status == http.StatusNotFound || e.Status == http.StatusGone
}

// RetryDelay is the pause before a dropped download is tried again.
var RetryDelay = 2 * time.Second

// Retry runs a download up to three times. A dropped connection or a busy
// source is tried again; a file that is not there is not.
func Retry(ctx context.Context, fetch func() ([]byte, error)) ([]byte, error) {
	for attempt := 1; ; attempt++ {
		data, err := fetch()
		if err == nil {
			return data, nil
		}
		var source *SourceError
		again := errors.As(err, &source) && (source.Status == 0 || source.Status == http.StatusTooManyRequests || source.Status >= 500)
		if !again || attempt == 3 {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(time.Duration(attempt) * RetryDelay):
		}
	}
}

func getBounded(ctx context.Context, client HTTPDoer, address string, limit int64) ([]byte, error) {
	return Retry(ctx, func() ([]byte, error) { return getOnce(ctx, client, address, limit) })
}

func getOnce(ctx context.Context, client HTTPDoer, address string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "wii libnup/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, &SourceError{Err: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &SourceError{Status: resp.StatusCode, Err: fmt.Errorf("source returned %s", resp.Status)}
	}
	if resp.ContentLength > limit {
		return nil, errors.New("source response exceeds size limit")
	}
	data, err := ReadSized(resp.Body, resp.ContentLength, limit)
	if err != nil {
		return nil, &SourceError{Err: err}
	}
	if int64(len(data)) > limit {
		return nil, errors.New("source response exceeds size limit")
	}
	return data, nil
}

// ReadSized reads a response body of a known length into one buffer of that
// size. io.ReadAll grows its buffer as it goes, which needs over twice the
// package's size in memory at the end.
func ReadSized(body io.Reader, length, limit int64) ([]byte, error) {
	if length <= 0 || length > limit {
		return io.ReadAll(io.LimitReader(body, limit+1))
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(body, data); err != nil {
		return nil, err
	}
	return data, nil
}
