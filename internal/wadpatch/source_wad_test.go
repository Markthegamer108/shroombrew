package wadpatch

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Paid WiiWare/VC tickets are not on NUS, so a source WAD supplies the title
// key. Its TMD pins the version, including the real version 0.
func TestBuildFromSourceWADTakesWADVersionAndPatchesIndexOne(t *testing.T) {
	var tid [8]byte
	binary.BigEndian.PutUint64(tid[:], 0x000100014a444445)
	key := []byte("test-title-key!!")
	boot := []byte("boot content")
	main := []byte("https://naswii.nintendowifi.net/ac\x00")
	bootHash, mainHash := sha1.Sum(boot), sha1.Sum(main)
	ticket := Ticket{TitleID: tid}
	if err := ticket.SetTitleKey(key); err != nil {
		t.Fatal(err)
	}
	src := NewTitle()
	src.Ticket = ticket
	src.CertChain = bytes.Repeat([]byte{1}, 2560)
	src.TMD = TMD{TitleID: tid, TitleVersion: 0, NumContents: 2, BootIndex: 0, Records: []ContentRecord{
		{ID: 4, Index: 0, Type: 1, Size: uint64(len(boot)), Hash: bootHash},
		{ID: 2, Index: 1, Type: 1, Size: uint64(len(main)), Hash: mainHash},
	}}
	src.Contents = make([][]byte, 2)
	src.Contents[0], _ = EncryptContent(boot, key, 0)
	src.Contents[1], _ = EncryptContent(main, key, 1)
	raw, err := src.DumpWAD()
	if err != nil {
		t.Fatal(err)
	}
	const url = "https://wads.test/game.wad"
	client := recipeTestClient(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != url {
			t.Errorf("unexpected request %s (NUS must not be used when the WAD has a chain)", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(raw)), ContentLength: int64(len(raw)), Header: http.Header{}}, nil
	})
	recipe := Recipe{ID: "w", TitleID: "000100014a444445", Version: 0, BuildKind: "wiimmfi-wad-game", WADURL: url}
	title, err := Build(context.Background(), client, recipe)
	if err != nil {
		t.Fatal(err)
	}
	got, err := title.ContentPlain(1)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got, []byte("http://naswii.wiimmfi.de/ac")) {
		t.Fatalf("content index 1 not patched: %q", got)
	}
	if b, _ := title.ContentPlain(0); !bytes.Equal(b, boot) {
		t.Fatalf("content index 0 changed: %q", b)
	}

	// A catalog with another version number still gets the WAD's release.
	recipe.Version = 3
	title, err = Build(context.Background(), client, recipe)
	if err != nil || title.TMD.TitleVersion != 0 || title.SourceURL != url {
		t.Fatalf("WAD refused over its version: %v", err)
	}
	// A WAD of another title is never accepted.
	recipe.TitleID = "000100014a444446"
	if _, err := Build(context.Background(), client, recipe); err == nil || !strings.Contains(err.Error(), "title ID") {
		t.Fatalf("WAD of another title accepted: %v", err)
	}
	if err := (Recipe{ID: "n", TitleID: "000100014a444445", BuildKind: "wiimmfi-wad-game"}).validate(); err == nil {
		t.Fatal("NUS recipe without a pinned version was accepted")
	}
}

// Some WAD dumps were fakesigned by tools that overwrite the common-key index
// (Bomberman Blast's has 0xF4). IOS rejects that ticket, so the build must
// restore the real index and re-fakesign it.
func TestBuildFromSourceWADRepairsCommonKeyIndex(t *testing.T) {
	var tid [8]byte
	binary.BigEndian.PutUint64(tid[:], 0x00010001574d3845)
	key := []byte("test-title-key!!")
	main := []byte("http://nintendowifi.net/x\x00")
	ticket := Ticket{TitleID: tid}
	if err := ticket.SetTitleKey(key); err != nil {
		t.Fatal(err)
	}
	ticket.CommonKeyIndex = 0xf4
	src := NewTitle()
	src.Ticket = ticket
	src.CertChain = bytes.Repeat([]byte{1}, 2560)
	src.TMD = TMD{TitleID: tid, TitleVersion: 1, NumContents: 1, BootIndex: 1, Records: []ContentRecord{
		{ID: 8, Index: 1, Type: 1, Size: uint64(len(main)), Hash: sha1.Sum(main)},
	}}
	enc, _ := EncryptContent(main, key, 1)
	src.Contents = [][]byte{enc}
	raw, err := src.DumpWAD()
	if err != nil {
		t.Fatal(err)
	}
	client := recipeTestClient(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(raw)), ContentLength: int64(len(raw)), Header: http.Header{}}, nil
	})
	title, err := Build(context.Background(), client, Recipe{ID: "b", TitleID: "00010001574d3845", Version: 1, BuildKind: "wiimmfi-wad-game", WADURL: "https://wads.test/b.wad"})
	if err != nil {
		t.Fatal(err)
	}
	if title.Ticket.CommonKeyIndex != 0 {
		t.Fatalf("common key index = %#x, want 0", title.Ticket.CommonKeyIndex)
	}
	if !title.Ticket.IsFakesigned() {
		t.Fatal("repaired ticket is not fakesigned")
	}
	dumped, err := LoadWAD(mustDumpWAD(t, title))
	if err != nil {
		t.Fatal(err)
	}
	if dumped.Ticket.Dump()[0x1f1] != 0 {
		t.Fatalf("serialized ticket index = %#x", dumped.Ticket.Dump()[0x1f1])
	}
	if _, err := dumped.ContentPlain(0); err != nil {
		t.Fatalf("repaired ticket cannot decrypt content: %v", err)
	}
}

func mustDumpWAD(t *testing.T, title *Title) []byte {
	t.Helper()
	b, err := title.DumpWAD()
	if err != nil {
		t.Fatal(err)
	}
	return b
}
