package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
)

// Homebrew goes to the SD Card: its Wii System Memory button is grayed out
// with the original's point_gray.png and has no link. The SD Card button
// stays live, and its page script grays it out without IOS80 or a card.
func TestHomebrewDestinationGraysOutSystemMemory(t *testing.T) {
	w := httptest.NewRecorder()
	writeDestinationChoice(w, httptest.NewRequest("GET", "/native-ec/title/0001000154455354", nil), catalogApp{Name: "Demo"}, "0001000154455354", 1)
	body := w.Body.String()
	for _, want := range []string{`id="dlNandGray"`, "point_gray.png", `id="dlSdA"`, "?destination=sd", `id="reasonText"`,
		"getTitleInfo('0000000100000050')", "new wiiSDCard()", tl("en", "w_need_ios80")} {
		if !strings.Contains(body, want) {
			t.Errorf("homebrew destination missing %s", want)
		}
	}
	if strings.Contains(body, "destination=nand") || strings.Contains(body, `id="dlNandA"`) {
		t.Error("homebrew destination still links Wii System Memory")
	}
	if strings.Contains(body, `id="dlNandGray" src="/oss/oss/common/images//banner/point_gray.png" alt="" style="display:none"`) {
		t.Error("homebrew Wii System Memory overlay is hidden")
	}

	// Licensed software keeps both choices; only the SD check applies.
	w = httptest.NewRecorder()
	writeDestinationChoice(w, httptest.NewRequest("GET", "/native-ec/title/0001000154455354", nil), catalogApp{Name: "Demo", Licensed: true}, "0001000154455354", 1)
	body = w.Body.String()
	for _, want := range []string{`id="dlNandA"`, "?destination=nand", `id="dlSdA"`, "?destination=sd"} {
		if !strings.Contains(body, want) {
			t.Errorf("licensed destination missing %s", want)
		}
	}
	if !strings.Contains(body, `id="dlNandGray" src="/oss/oss/common/images//banner/point_gray.png" alt="" style="display:none"`) {
		t.Error("licensed Wii System Memory is grayed out")
	}

	// Flash games keep both choices and do not show the homebrew IOS80 notice.
	w = httptest.NewRecorder()
	writeDestinationChoice(w, httptest.NewRequest("GET", "/native-ec/title/0001000153465848", nil), catalogApp{Name: "Hammerfest", Flash: true}, "0001000153465848", 1)
	body = w.Body.String()
	for _, want := range []string{`id="dlNandA"`, "?destination=nand", `id="dlSdA"`, "?destination=sd", "window.shroomIOS80=true"} {
		if !strings.Contains(body, want) {
			t.Errorf("flash destination missing %s", want)
		}
	}
	for _, forbid := range []string{"getTitleInfo('0000000100000050')", tl("en", "w_need_ios80")} {
		if strings.Contains(body, forbid) {
			t.Errorf("flash destination must not contain %s", forbid)
		}
	}
}

// After SD Card, homebrew with a channel asks about the Wii Menu; the answer
// reaches the download page, and a hand-made nand link goes back to the
// choice instead of installing.
func TestHomebrewSDAsksAboutWiiMenu(t *testing.T) {
	p := filepath.Join(t.TempDir(), "catalog.json")
	catalog := `[{"slug":"demo-app","name":"Demo App","category":"utilities","author":"x","url":{"zip":"https://hbb1.oscwii.org/demo.zip"},"shop":{"title_id":"0001000154455354","title_version":1}}]`
	if err := os.WriteFile(p, []byte(catalog), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := newStorefront(p)
	if err != nil {
		t.Fatal(err)
	}
	s.channelsRoot = t.TempDir()
	if _, err := channelpkg.ImportChannel(retailWAD(t, 0x0001000154455354, 1), s.channelsRoot, "0001000154455354"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHROOMBREW_DIRECT_SD", "1")
	t.Setenv("SHROOMBREW_NATIVE_EC", "1")
	s.ownsTitle = func(*http.Request, string) bool { return true }
	h := s.nativeECHandler(http.NotFoundHandler())
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu"+path, nil)
		r.Header.Set("User-Agent", "Opera/9.30 (Nintendo Wii; U; ; 2077-4; Wii Shop Channel/21.0(A); en)")
		h.ServeHTTP(w, r)
		return w
	}
	const base = "/native-ec/title/0001000154455354"

	w := get(base)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `id="dlNandGray"`) {
		t.Fatalf("destination: %d", w.Code)
	}
	w = get(base + "?destination=nand")
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != base {
		t.Errorf("homebrew nand: %d %q", w.Code, w.Header().Get("Location"))
	}
	w = get(base + "?destination=sd")
	body := w.Body.String()
	for _, want := range []string{tl("en", "w_home_q"), "destination=sd", "home=1\\\")", "home=0\\\")",
		`setUnderButtonL(true,"` + tl("en", "w_yes") + `"`, `setUnderButtonR(true,"` + tl("en", "w_no") + `"`, "cSE_Cancel"} {
		if !strings.Contains(body, want) {
			t.Errorf("Wii Menu question missing %s", want)
		}
	}
	// The download page reads the wallet balance.
	if pool == nil {
		if os.Getenv("SHOP_INTEGRATION_CONFIG") == "" {
			return
		}
		openTestDB(t)
	}
	for _, tc := range []struct {
		query string
		home  string
	}{{"&home=1", `"HomeMenu":true`}, {"&home=0", `"HomeMenu":false`}} {
		w = get(base + "?destination=sd" + tc.query)
		body = w.Body.String()
		if w.Code != 200 || !strings.Contains(body, `"Page":"B_10"`) || !strings.Contains(body, `"Destination":"sd"`) || !strings.Contains(body, tc.home) {
			t.Errorf("%s: %d, want B_10 with %s", tc.query, w.Code, tc.home)
		}
	}
}

// The new destination-screen sentences are translated in every Wii language.
func TestDestinationStringsTranslated(t *testing.T) {
	dir := os.Getenv("SHROOMBREW_LANG_DIR")
	if dir == "" {
		t.Skip("set SHROOMBREW_LANG_DIR")
	}
	before := langDir
	langDir = dir
	t.Cleanup(func() { langDir = before })
	for _, code := range langOrder {
		for _, key := range []string{"w_need_ios80", "w_home_q", "w_yes", "w_no"} {
			if s, ok := loadLang(code)[key]; !ok || s == "" {
				t.Errorf("%s: %s missing", code, key)
			}
		}
	}
	if !strings.Contains(tl("en", "w_need_ios80"), "IOS80") || !strings.Contains(tl("en", "w_home_q"), "Wii Menu") {
		t.Error("English destination strings changed")
	}
}

// No download ends on the black Health & Safety screen: OK on B_10 goes back
// to the title page.
func TestDownloadsSkipHealthAndSafety(t *testing.T) {
	for _, f := range []string{"shop/archive/native-download.js", "shop/archive/checkout.js"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "Health") || strings.Contains(string(b), "B_13.html") {
			t.Errorf("%s still sends finished downloads to Health & Safety", f)
		}
	}
	w := httptest.NewRecorder()
	writeArchivedCheckout(w, httptest.NewRequest("GET", "/", nil), archivedCheckoutData{Page: "B_10", Mode: "native", Name: "Game", Back: "/oss/serv/B_05.html?titleId=0001000157523945"})
	if strings.Contains(w.Body.String(), "B_13") {
		t.Error("B_10 data still points at B_13")
	}
}

// A priced title that has not been bought goes through B_08/B_09 even when
// its channel is already built; one that has been bought skips them.
func TestBuiltChannelStillNeedsCheckout(t *testing.T) {
	p := filepath.Join(t.TempDir(), "catalog.json")
	catalog := `[{"slug":"demo-app","name":"Demo App","category":"utilities","author":"x","url":{"zip":"https://hbb1.oscwii.org/demo.zip"},"shop":{"title_id":"0001000154455354","title_version":1}}]`
	if err := os.WriteFile(p, []byte(catalog), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := newStorefront(p)
	if err != nil {
		t.Fatal(err)
	}
	if classicPriceFor(s.bySlug["demo-app"]) == 0 {
		t.Fatal("test app must have a price")
	}
	s.channelsRoot = t.TempDir()
	if _, err := channelpkg.ImportChannel(retailWAD(t, 0x0001000154455354, 1), s.channelsRoot, "0001000154455354"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHROOMBREW_DIRECT_SD", "1")
	t.Setenv("SHROOMBREW_NATIVE_EC", "1")
	const ua = "Opera/9.30 (Nintendo Wii; U; ; 2077-4; Wii Shop Channel/21.0(A); en)"
	for _, owned := range []bool{false, true} {
		owned := owned
		s.ownsTitle = func(*http.Request, string) bool { return owned }
		// /wii-install/title/ skips the checkout only for a bought title.
		if owned {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu/wii-install/title/0001000154455354", nil)
			r.Header.Set("User-Agent", ua)
			s.featureHandler(http.NotFoundHandler()).ServeHTTP(w, r)
			if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/native-ec/title/0001000154455354" {
				t.Errorf("bought: %d %q", w.Code, w.Header().Get("Location"))
			}
		}
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu/native-ec/title/0001000154455354", nil)
		r.Header.Set("User-Agent", ua)
		s.nativeECHandler(http.NotFoundHandler()).ServeHTTP(w, r)
		switch {
		case !owned && (w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/wii-install/title/0001000154455354"):
			t.Errorf("not bought: download page answered %d %q", w.Code, w.Header().Get("Location"))
		case owned && w.Code != 200:
			t.Errorf("bought: download page answered %d", w.Code)
		}
	}
}
