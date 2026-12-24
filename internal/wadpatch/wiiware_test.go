package wadpatch

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPatchWiiWareRewritesURLsAndMarksUserAgent(t *testing.T) {
	input := []byte("https://api.nintendowifi.net/service\x00http://nintendowifi.net/other\x00User-Agent\x00\x00RVL SDK/")
	patched, err := PatchWiiWare(input)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(patched, []byte("nintendowifi.net")) || bytes.Contains(patched, []byte("https://")) {
		t.Fatalf("Nintendo URL was not fully rewritten: %q", patched)
	}
	for _, want := range [][]byte{
		[]byte("http://api.wiimmfi.de/service"),
		[]byte("http://wiimmfi.de/other"),
		[]byte("User-Agent\x00\x00J-3-0\x00"),
	} {
		if !bytes.Contains(patched, want) {
			t.Errorf("patched app does not contain %q", want)
		}
	}
}

func TestPatchWiiWareLZXAndGT2Failure(t *testing.T) {
	input := []byte("https://service.nintendowifi.net/path\x00RVL SDK/GT2 test")
	compressed, err := encodeLZX11(input)
	if err != nil {
		t.Fatal(err)
	}
	patched, err := PatchWiiWare(compressed)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := decodeLZX(patched)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(plain, []byte("http://service.wiimmfi.de/path")) {
		t.Fatalf("compressed app URL was not patched: %q", plain)
	}

	_, err = PatchWiiWare([]byte("<GT2> RECV-0x%02x <- [--------:-----] [pid=%u]"))
	if err == nil || !strings.Contains(err.Error(), "security patch pattern not found") {
		t.Fatalf("unsupported GT2 marker error = %v", err)
	}
}

func TestPatchWiiWareGT2SecurityPattern(t *testing.T) {
	data := make([]byte, 0x40+0x64)
	copy(data, []byte("<GT2> RECV-0x%02x <- [--------:-----] [pid=%u]"))
	at := 0x40
	copy(data[at:], []byte{0x38, 0x61, 0x00, 0x08, 0x38, 0xa0, 0x00, 0x14})
	for i, opcode := range p2pOpcodesV1 {
		writeInstruction(data, at+12+i*4, uint32(opcode)<<26)
	}
	writeInstruction(data, at+0x14, uint32(p2pOpcodesV1[2])<<26|7<<21|3<<16)
	for offset, value := range map[int]uint32{
		0x0c: uint32(p2pOpcodesV1[0])<<26 | 0x0c,
		0x10: uint32(p2pOpcodesV1[1])<<26 | 0x18,
		0x30: uint32(p2pOpcodesV1[9])<<26 | 0x12,
		0x48: uint32(p2pOpcodesV1[15])<<26 | 6<<16 | 0x5a,
		0x50: uint32(p2pOpcodesV1[17])<<26 | 0x0c,
		0x58: uint32(p2pOpcodesV1[19])<<26 | 0x12,
		0x5c: uint32(p2pOpcodesV1[20])<<26 | 0x18,
		0x60: uint32(p2pOpcodesV1[21])<<26 | 0x18,
	} {
		writeInstruction(data, at+offset, value)
	}

	if err := patchWiimmfiSecurity(data); err != nil {
		t.Fatal(err)
	}
	if got, want := readInstruction(data, at+0x24), uint32(0x41810064); got != want {
		t.Errorf("patched branch = %#08x, want %#08x", got, want)
	}
	if got, want := readInstruction(data, at+0x48), uint32(0x7c000000|6<<16|7<<11); got != want {
		t.Errorf("patched compare = %#08x, want %#08x", got, want)
	}
}

func TestPatchWiimmfiSecurityMasterOnlyPattern(t *testing.T) {
	data := make([]byte, 0x40+0x100)
	copy(data, []byte("<GT2> RECV-0x%02x <- [--------:-----] [pid=%u]"))
	at := 0x40
	copy(data[at:], []byte{0x38, 0x61, 0x00, 0x08, 0x38, 0xa0, 0x00, 0x14})
	masterAt := at + 12
	for i, opcode := range masterOpcodesV1 {
		writeInstruction(data, masterAt+i*4, uint32(opcode)<<26)
	}
	// Deliberately leave the P2P sequence nonmatching and build a valid
	// master-only security pattern.
	writeInstruction(data, masterAt, uint32(masterOpcodesV1[0])<<26|5<<21|6<<16)
	for offset, value := range map[int]uint32{
		0x10: uint32(masterOpcodesV1[4])<<26 | 0x12,
		0x2c: uint32(masterOpcodesV1[11])<<26 | 0x04,
		0x3c: uint32(masterOpcodesV1[15])<<26 | 0x12,
		0x44: uint32(masterOpcodesV1[17])<<26 | 0x0c,
		0x48: uint32(masterOpcodesV1[18])<<26 | 0x18,
		0x50: uint32(masterOpcodesV1[20])<<26 | 0,
		0x54: uint32(masterOpcodesV1[21])<<26 | 0x18,
	} {
		writeInstruction(data, masterAt+offset, value)
	}

	if err := patchWiimmfiSecurity(data); err != nil {
		t.Fatal(err)
	}
	if got, want := readInstruction(data, masterAt), uint32(0x38000004|5<<21); got != want {
		t.Errorf("patched master first instruction = %#08x, want %#08x", got, want)
	}
	if got, want := readInstruction(data, masterAt+4), uint32(0x7c00042c|6<<21|3<<16|5<<11); got != want {
		t.Errorf("patched master compare = %#08x, want %#08x", got, want)
	}
}

func TestWiimmfiWADRecipeRejectsAdditionalContentPatch(t *testing.T) {
	err := (Recipe{
		ID:        "wiimmfi-wad-game-00010001abcdef12",
		TitleID:   "00010001abcdef12",
		Version:   1,
		BuildKind: "wiimmfi-wad-game",
		Patches:   []ContentPatch{{ContentIndex: 0, Name: "unexpected"}},
	}).validate()
	if err == nil {
		t.Fatal("Wiimmfi WAD recipe accepted an unrelated content patch")
	}
}

func TestBuildWiimmfiWADRecipePatchesContentIndexOne(t *testing.T) {
	const titleID = "00010001abcdef12"
	var titleIDBytes [8]byte
	decoded, err := hexDecode(titleID)
	if err != nil {
		t.Fatal(err)
	}
	copy(titleIDBytes[:], decoded)

	app := []byte("https://service.nintendowifi.net/path\x00User-Agent\x00\x00RVL SDK/")
	key := []byte("test-title-key!!")
	encrypted, err := EncryptContent(app, key, 1)
	if err != nil {
		t.Fatal(err)
	}
	appHash := sha1.Sum(app)
	titleTMD := TMD{
		TitleID:      titleIDBytes,
		TitleVersion: 7,
		NumContents:  1,
		BootIndex:    1,
		Records: []ContentRecord{{
			ID:    9,
			Index: 1,
			Type:  1,
			Size:  uint64(len(app)),
			Hash:  appHash,
		}},
	}
	titleTicket := Ticket{TitleID: titleIDBytes}
	if err := titleTicket.SetTitleKey(key); err != nil {
		t.Fatal(err)
	}
	menuTMD := append(titleTMD.Dump(), make([]byte, 0x328+768)...)
	menuTicket := append(titleTicket.Dump(), make([]byte, 768+1024)...)

	files := map[string][]byte{
		"https://nus.test/ccs/download/" + titleID + "/tmd.7":    titleTMD.Dump(),
		"https://nus.test/ccs/download/" + titleID + "/cetk":     titleTicket.Dump(),
		"https://nus.test/ccs/download/" + titleID + "/00000009": encrypted,
		"https://nus.test/ccs/download/0000000100000002/tmd.513": menuTMD,
		"https://nus.test/ccs/download/0000000100000002/cetk":    menuTicket,
	}
	client := recipeTestClient(func(r *http.Request) (*http.Response, error) {
		data, ok := files[r.URL.String()]
		if !ok {
			return nil, fmt.Errorf("unexpected request %s", r.URL)
		}
		return &http.Response{
			StatusCode:    http.StatusOK,
			Body:          io.NopCloser(bytes.NewReader(data)),
			ContentLength: int64(len(data)),
			Header:        make(http.Header),
		}, nil
	})
	built, err := Build(context.Background(), client, Recipe{
		ID:        "wiimmfi-wad-game-" + titleID,
		TitleID:   titleID,
		Version:   7,
		BuildKind: "wiimmfi-wad-game",
		NUSBase:   "https://nus.test/ccs/download",
	})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := built.ContentPlain(0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(plain, []byte("http://service.wiimmfi.de/path")) {
		t.Fatalf("built 00000001.app is not patched: %q", plain)
	}
	if built.TMD.TitleVersion != 7 || built.TMD.TitleIDHex() != titleID {
		t.Fatalf("built TMD = %s version %d", built.TMD.TitleIDHex(), built.TMD.TitleVersion)
	}
	if !built.TMD.IsFakesigned() {
		t.Fatal("patched Wiimmfi title TMD is not fakesigned")
	}
}

type recipeTestClient func(*http.Request) (*http.Response, error)

func (f recipeTestClient) Do(r *http.Request) (*http.Response, error) { return f(r) }

func TestBuildRejectsTitleOverMemoryBound(t *testing.T) {
	const titleID = "00010001abcdef12"
	titleIDBytes, err := hexDecode(titleID)
	if err != nil {
		t.Fatal(err)
	}
	var tid [8]byte
	copy(tid[:], titleIDBytes)
	ticket := Ticket{TitleID: tid}
	if err := ticket.SetTitleKey([]byte("test-title-key!!")); err != nil {
		t.Fatal(err)
	}
	largeTMD := TMD{
		TitleID:      tid,
		TitleVersion: 1,
		NumContents:  1,
		BootIndex:    0,
		Records: []ContentRecord{{
			ID:    1,
			Index: 0,
			Size:  uint64(maxTitleContents) + 1,
		}},
	}
	menuTMD := append(largeTMD.Dump(), make([]byte, 0x328+768)...)
	menuTicket := append(ticket.Dump(), make([]byte, 768+1024)...)
	base := DefaultNUSBase
	files := map[string][]byte{
		base + "/" + titleID + "/tmd.1":    largeTMD.Dump(),
		base + "/" + titleID + "/cetk":     ticket.Dump(),
		base + "/0000000100000002/tmd.513": menuTMD,
		base + "/0000000100000002/cetk":    menuTicket,
	}
	contentRequested := false
	client := recipeTestClient(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/00000001") {
			contentRequested = true
		}
		data, ok := files[r.URL.String()]
		if !ok {
			return nil, fmt.Errorf("unexpected request %s", r.URL)
		}
		return &http.Response{
			StatusCode:    http.StatusOK,
			Body:          io.NopCloser(bytes.NewReader(data)),
			ContentLength: int64(len(data)),
			Header:        make(http.Header),
		}, nil
	})
	_, err = Build(context.Background(), client, Recipe{
		ID:        "wiimmfi-wad-game-" + titleID,
		TitleID:   titleID,
		Version:   1,
		BuildKind: "wiimmfi-wad-game",
	})
	if err == nil || !strings.Contains(err.Error(), "512 MiB build limit") {
		t.Fatalf("oversized title error = %v", err)
	}
	if contentRequested {
		t.Fatal("oversized content was requested before the title limit check")
	}
}

func TestWADGamePatchUsesContentIndexNotContentID(t *testing.T) {
	const titleID = uint64(0x00010001abcdef12)
	var tid [8]byte
	binary.BigEndian.PutUint64(tid[:], titleID)
	key := []byte("test-title-key!!")
	other := []byte("not the boot content")
	main := []byte("http://nintendowifi.net/service\x00")
	mainHash, otherHash := sha1.Sum(main), sha1.Sum(other)

	ticket := Ticket{TitleID: tid}
	if err := ticket.SetTitleKey(key); err != nil {
		t.Fatal(err)
	}
	title := NewTitle()
	title.Ticket = ticket
	title.TMD = TMD{
		TitleID:   tid,
		BootIndex: 1,
		Records: []ContentRecord{
			{ID: 9, Index: 0, Size: uint64(len(other)), Hash: otherHash},
			{ID: 7, Index: 1, Size: uint64(len(main)), Hash: mainHash},
			{ID: 1, Index: 2, Size: uint64(len(other)), Hash: otherHash},
		},
	}
	title.Contents = make([][]byte, 3)
	title.Contents[0], _ = EncryptContent(other, key, 0)
	title.Contents[1], _ = EncryptContent(main, key, 1)
	title.Contents[2], _ = EncryptContent(other, key, 2)

	if err := patchWiimmfiWADGame(title); err != nil {
		t.Fatal(err)
	}
	patchedMain, err := title.ContentPlain(1)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(patchedMain, []byte("http://wiimmfi.de/service")) {
		t.Fatalf("content index 1 was not patched: %q", patchedMain)
	}
	for _, i := range []int{0, 2} {
		got, err := title.ContentPlain(i)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, other) {
			t.Fatalf("non-boot content %d changed: %q", i, got)
		}
	}
}
