package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
)

func TestWiimmfiWADGameOnDemandBuildAndStream(t *testing.T) {
	const titleID = "00010001abcdef12"
	const version = 7
	t.Setenv("SHROOMBREW_DIRECT_SD", "1")
	t.Setenv("SHROOMBREW_NATIVE_EC", "1")
	var titleIDBytes [8]byte
	id, err := hex.DecodeString(titleID)
	if err != nil {
		t.Fatal(err)
	}
	copy(titleIDBytes[:], id)

	plain := []byte("https://service.nintendowifi.net/path\x00User-Agent\x00\x00RVL SDK/")
	key := []byte("test-title-key!!")
	// Paid WiiWare tickets are not on NUS, so the recipe starts from the
	// catalog's original WAD. Content ID 9 sits at index 1: Sharpii names
	// it 00000001.app, which is what WiiWare-Patcher patches.
	encrypted, err := wadpatch.EncryptContent(plain, key, 1)
	if err != nil {
		t.Fatal(err)
	}
	tmd := wadpatch.TMD{
		TitleID:      titleIDBytes,
		TitleVersion: version,
		NumContents:  1,
		BootIndex:    1,
		Records: []wadpatch.ContentRecord{{
			ID:    9,
			Index: 1,
			Type:  1,
			Size:  uint64(len(plain)),
			Hash:  sha1.Sum(plain),
		}},
	}
	ticket := wadpatch.Ticket{TitleID: titleIDBytes}
	if err := ticket.SetTitleKey(key); err != nil {
		t.Fatal(err)
	}
	source := wadpatch.NewTitle()
	source.TMD = tmd
	source.Ticket = ticket
	source.Contents = [][]byte{encrypted}
	sourceWAD, err := source.DumpWAD()
	if err != nil {
		t.Fatal(err)
	}
	const sourceURL = "https://wads.test/sample-wiiware.wad"
	menuTMD := append(tmd.Dump(), make([]byte, 0x328+768)...)
	menuTicket := append(ticket.Dump(), make([]byte, 768+1024)...)

	base := "http://nus.cdn.shop.wii.com/ccs/download"
	files := map[string][]byte{
		sourceURL:                          sourceWAD,
		base + "/0000000100000002/tmd.513": menuTMD,
		base + "/0000000100000002/cetk":    menuTicket,
	}
	requests := 0
	client := &http.Client{Transport: installRoundTrip(func(r *http.Request) (*http.Response, error) {
		requests++
		body, ok := files[r.URL.String()]
		if !ok {
			return nil, fmt.Errorf("unexpected NUS request %s", r.URL)
		}
		return &http.Response{
			StatusCode:    http.StatusOK,
			Body:          io.NopCloser(bytes.NewReader(body)),
			ContentLength: int64(len(body)),
			Header:        make(http.Header),
		}, nil
	})}

	catalogPath := filepath.Join(t.TempDir(), "catalog.json")
	entry := catalogApp{
		Slug:     "sample-wiiware",
		Name:     "Sample WiiWare",
		Category: "WiiWare",
		Licensed: true,
		Shop:     Shop{TitleId: titleID, Version: version},
	}
	entry.URL.Zip = sourceURL
	catalog, err := json.Marshal([]catalogApp{entry})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(catalogPath, catalog, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := newStorefront(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	s.channelsRoot = t.TempDir()
	s.installs.client = client

	app := s.bySlug["sample-wiiware"]
	if err := s.ensureChannel(context.Background(), app); err != nil {
		t.Fatal(err)
	}
	manifest, err := channelpkg.LoadRecipe(s.channelsRoot, "wiimmfi-wad-game-"+titleID)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Recipe != "wiimmfi-wad-game-"+titleID {
		t.Fatalf("cached recipe = %q", manifest.Recipe)
	}
	if requests == 0 || requests > 3 {
		t.Fatalf("requests = %d, want the source WAD plus bounded metadata", requests)
	}
	built := requests

	response := httptest.NewRecorder()
	s.patchedWADDownload(response, httptest.NewRequest(http.MethodGet, "/download-wad/sample-wiiware", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("download status %d: %s", response.Code, response.Body.String())
	}
	streamed, err := wadpatch.LoadWAD(response.Body.Bytes())
	if err != nil {
		t.Fatalf("streamed WAD is invalid: %v", err)
	}
	if streamed.TMD.TitleIDHex() != titleID || streamed.TMD.TitleVersion != version {
		t.Fatalf("streamed TMD is %s version %d", streamed.TMD.TitleIDHex(), streamed.TMD.TitleVersion)
	}
	patched, err := streamed.ContentPlain(0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(patched, []byte("http://service.wiimmfi.de/path")) {
		t.Fatalf("streamed 00000001.app is not Wiimmfi-patched: %q", patched)
	}
	if requests != built {
		t.Fatalf("cached request fetched sources again: %d requests", requests)
	}
	recipeDir, err := channelpkg.RecipeDir(s.channelsRoot, manifest.Recipe)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range mustReadDir(t, recipeDir) {
		if strings.HasSuffix(strings.ToLower(entry.Name()), ".wad") {
			t.Fatalf("combined WAD was cached: %s", entry.Name())
		}
	}
}

func mustReadDir(t *testing.T, path string) []os.DirEntry {
	t.Helper()
	entries, err := os.ReadDir(path)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}
