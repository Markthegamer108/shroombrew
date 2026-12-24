package main

import (
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSDSafeTitleID(t *testing.T) {
	for id, want := range map[string]bool{
		"000100014EB9B936": true,  // Korbo's Donut Shop: its SD copy worked in Dolphin
		"0001000157523945": true,  // WR9E, a retail ID
		"000100014E2A66D2": false, // WiiEAS: '*', SD copy failed with 209654
		"000100014E2278D0": false, // '"'
		"000100014E097ECA": false, // control character
		"000100014E2E4142": false, // '.' needs a long file name
		"000100014E616263": false, // lowercase
		"bogus":            false,
	} {
		if got := sdSafeTitleID(id); got != want {
			t.Errorf("%s: %v, want %v", id, got, want)
		}
	}
}

func TestHomebrewGetsSDSafeTitleIDs(t *testing.T) {
	apps := []catalogApp{
		{Slug: "WiiEAS"}, {Slug: "korbo"}, {Slug: "WiiDonut"}, {Slug: "game", Licensed: true},
	}
	apps[0].Shop.TitleId = "000100014E2A66D2"
	apps[1].Shop.TitleId = "000100014EB9B936"
	apps[2].Shop.TitleId = "000100014E2278D0"
	apps[3].Shop.TitleId = "000100014E2A2A2A" // licensed: never touched
	moved := sdSafeHomebrewIDs(apps)
	if len(moved) != 2 || apps[1].Shop.TitleId != "000100014EB9B936" || apps[3].Shop.TitleId != "000100014E2A2A2A" {
		t.Fatalf("moved %v, apps %v", moved, apps)
	}
	seen := map[string]bool{}
	for _, a := range apps[:3] {
		id := a.Shop.TitleId
		if !sdSafeTitleID(id) || seen[id] {
			t.Errorf("%s: %s is not a unique SD-safe ID", a.Slug, id)
		}
		seen[id] = true
	}
	for old, id := range moved {
		raw, _ := hex.DecodeString(id)
		// N + two letters/digits + a digit: never a retail ID, which ends in
		// a region letter.
		if raw[4] != 'N' || raw[7] < '0' || raw[7] > '9' || !strings.HasPrefix(id, "00010001") {
			t.Errorf("%s -> %s does not follow N??<digit>", old, id)
		}
	}
	// The same catalogue always gives the same IDs.
	again := []catalogApp{{Slug: "WiiEAS"}, {Slug: "korbo"}, {Slug: "WiiDonut"}, {Slug: "game", Licensed: true}}
	again[0].Shop.TitleId, again[1].Shop.TitleId, again[2].Shop.TitleId, again[3].Shop.TitleId = "000100014E2A66D2", "000100014EB9B936", "000100014E2278D0", "000100014E2A2A2A"
	sdSafeHomebrewIDs(again)
	for i := range apps {
		if apps[i].Shop.TitleId != again[i].Shop.TitleId {
			t.Errorf("%s: %s then %s", apps[i].Slug, apps[i].Shop.TitleId, again[i].Shop.TitleId)
		}
	}
}

// A moved app answers to its old ID too, and its old title page link goes
// to the new one.
func TestMovedTitleIDStillFindsTheApp(t *testing.T) {
	p := filepath.Join(t.TempDir(), "catalog.json")
	catalog := `[{"slug":"WiiEAS","name":"WiiEAS","category":"utilities","url":{"zip":"https://hbb1.oscwii.org/a.zip"},"shop":{"title_id":"000100014E2A66D2","title_version":1}}]`
	if err := os.WriteFile(p, []byte(catalog), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := newStorefront(p)
	if err != nil {
		t.Fatal(err)
	}
	id := classicTitleIDForApp(s.bySlug["WiiEAS"])
	if id == "000100014E2A66D2" || !sdSafeTitleID(id) {
		t.Fatalf("WiiEAS kept an unsafe ID: %s", id)
	}
	if app, ok := s.appByTitleID("000100014e2a66d2"); !ok || app.Slug != "WiiEAS" {
		t.Fatal("old ID no longer finds WiiEAS")
	}
	h := s.featureHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(299) }))
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu/oss/serv/B_05.html?titleId=000100014E2A66D2", nil)
	r.Header.Set("User-Agent", "Opera/9.30 (Nintendo Wii; U; ; 2077-4; Wii Shop Channel/21.0(A); en)")
	h.ServeHTTP(w, r)
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/oss/serv/B_05.html?titleId="+id {
		t.Errorf("old title page: %d %q", w.Code, w.Header().Get("Location"))
	}
}

// An app keeps the SD-safe ID recorded for it (sd_title_id) when a new app
// that sorts before it joins the catalogue and would otherwise take that ID.
func TestRecordedSDTitleIDIsKept(t *testing.T) {
	one := []catalogApp{{Slug: "WiiEAS"}}
	one[0].Shop.TitleId = "000100014E2A66D2"
	sdSafeHomebrewIDs(one)
	given := one[0].Shop.TitleId

	two := []catalogApp{{Slug: "aaa-new"}, {Slug: "WiiEAS", SDTitleID: strings.ToLower(given)}}
	two[0].Shop.TitleId = "000100014E2A66D2" // the same hashed ID, so it wants the same new one
	two[1].Shop.TitleId = "000100014E2A66D2"
	sdSafeHomebrewIDs(two)
	if two[1].Shop.TitleId != given {
		t.Fatalf("WiiEAS moved from %s to %s", given, two[1].Shop.TitleId)
	}
	if two[0].Shop.TitleId == given || !sdSafeTitleID(two[0].Shop.TitleId) {
		t.Fatalf("new app got %s", two[0].Shop.TitleId)
	}
	// A recorded ID that is not SD-safe is ignored.
	bad := []catalogApp{{Slug: "WiiEAS", SDTitleID: "000100014E2A66D2"}}
	bad[0].Shop.TitleId = "000100014E2A66D2"
	sdSafeHomebrewIDs(bad)
	if bad[0].Shop.TitleId != given {
		t.Fatalf("unsafe recorded ID gave %s", bad[0].Shop.TitleId)
	}
}
