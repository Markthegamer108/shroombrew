package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeV2BuildSelection(t *testing.T) {
	if _, err := os.Stat("wii-site/oss/serv/W_01.html"); err != nil {
		t.Skip("generated native frontend not in this checkout")
	}
	s := &storefront{}
	h := s.nativeV2Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(418) }))
	for _, tc := range []struct {
		agent, soap string
		want        int
	}{{nativeV2Agent, "", 200}, {"Wii Shop Channel/21.0(A)", "", 418}, {"Mozilla/5.0", "", 418}, {nativeV2Agent, "GetECConfig", 418}} {
		r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu/", nil)
		r.Header.Set("User-Agent", tc.agent)
		r.Header.Set("SOAPAction", tc.soap)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatalf("agent=%s SOAP=%s: got %d", tc.agent, tc.soap, w.Code)
		}
		if tc.want == 200 {
			if !strings.Contains(w.Body.String(), "/native-v2/bridge.js") || w.Header().Get("Location") != "" {
				t.Fatal("new client must receive the welcome HTML directly")
			}
		}
	}
}

func TestNativeV2CheckoutPagesUseSelectedTitle(t *testing.T) {
	for _, name := range []string{"B_05.html", "B_08.html", "B_09.html", "B_10.html"} {
		data, err := os.ReadFile(filepath.Join("wii-site", "oss", "serv", name))
		if err != nil {
			t.Skip("generated native frontend not in this checkout")
		}
		text := string(data)
		for _, demo := range []string{"000100014A414A45", "0001000577585245", "0001000157414945"} {
			if strings.Contains(text, demo) {
				t.Errorf("%s still hardcodes demo title ID %s", name, demo)
			}
		}
		if name == "B_05.html" || name == "B_09.html" || name == "B_10.html" {
			if !strings.Contains(text, "titleId = game.id") {
				t.Errorf("%s does not take titleId from the selected catalogue title", name)
			}
		}
		if strings.Contains(text, "parent.download(") && !strings.Contains(text, "typeof parent.download === 'function'") {
			t.Errorf("%s calls parent.download without a guard", name)
		}
	}
}

func TestNativeV2CatalogSizeAndFields(t *testing.T) {
	// catalog.json only exists on the server; skip if missing.
	if _, err := os.Stat("catalog.json"); err != nil {
		t.Skip("catalog.json not found")
	}
	s, err := newStorefront("catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		page, region string
		max          int
	}{{"W_01", "US", 21}, {"B_04", "EU", len(s.apps) + 1}} {
		body := s.nativeV2Games(tc.page, tc.region)
		var titles []classicTitle
		if err := json.Unmarshal(body[len("var gameslist="):len(body)-1], &titles); err != nil {
			t.Fatal(err)
		}
		if len(titles) < 2 || len(titles) > tc.max {
			t.Fatalf("unexpected %d titles", len(titles))
		}
		for _, g := range titles[1:] {
			if g.Region != tc.region || g.Thumbnail != "FFFD0001" {
				t.Fatal("invalid native title fields")
			}
		}
	}
}

func nativeV2TestTitles(t *testing.T, body []byte) []classicTitle {
	t.Helper()
	if !strings.HasPrefix(string(body), "var gameslist=") || !strings.HasSuffix(string(body), ";") {
		t.Fatalf("unexpected gameslist body: %.80q", body)
	}
	var titles []classicTitle
	if err := json.Unmarshal(body[len("var gameslist="):len(body)-1], &titles); err != nil {
		t.Fatal(err)
	}
	return titles
}

func nativeV2TestHomeIDs(t *testing.T, body []byte) [][]string {
	t.Helper()
	text := string(body)
	start := strings.Index(text, "var homedata = ")
	end := strings.Index(text, ";\nvar homeNew = ")
	if start < 0 || end < 0 || end <= start {
		t.Fatalf("unexpected home.js body: %.120q", body)
	}
	var data [][]string
	if err := json.Unmarshal([]byte(text[start+len("var homedata = "):end]), &data); err != nil {
		t.Fatal(err)
	}
	return data
}

func TestNativeV2WelcomeGamesMatchHome(t *testing.T) {
	if _, err := os.Stat("catalog.json"); err != nil {
		t.Skip("catalog.json not found")
	}
	if _, err := os.Stat("wii-site/oss/serv/W_01.html"); err != nil {
		t.Skip("generated native frontend not in this checkout")
	}
	s, err := newStorefront("catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	h := s.nativeV2Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(418) }))
	for _, tc := range []struct{ cookie, region string }{
		{"US", "US"}, {"CA", "US"}, {"DE", "EU"}, {"GB", "EU"}, {"JP", "JP"}, {"EU", "EU"},
	} {
		req := func(path string) *httptest.ResponseRecorder {
			r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu"+path, nil)
			r.Header.Set("User-Agent", nativeV2Agent)
			r.AddCookie(&http.Cookie{Name: "nativev2_region", Value: tc.cookie})
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 200 {
				t.Fatalf("cookie=%s %s: got %d", tc.cookie, path, w.Code)
			}
			return w
		}
		home := nativeV2TestHomeIDs(t, req("/native-v2/home.js").Body.Bytes())
		titles := nativeV2TestTitles(t, req("/native-v2/games.js?page=W_01").Body.Bytes())
		inList := map[string]bool{}
		for _, g := range titles[1:] {
			inList[g.ID] = true
			if g.Region != tc.cookie {
				t.Fatalf("cookie=%s: title %s region=%q, want %q", tc.cookie, g.ID, g.Region, tc.cookie)
			}
		}
		featured := s.featuredTitles(tc.region)
		if len(titles) != len(featured) {
			t.Fatalf("cookie=%s: gameslist has %d titles, featured has %d", tc.cookie, len(titles), len(featured))
		}
		for i := range featured {
			if titles[i].ID != featured[i].ID {
				t.Fatalf("cookie=%s: gameslist[%d]=%s, featured[%d]=%s", tc.cookie, i, titles[i].ID, i, featured[i].ID)
			}
		}
		for l := 2; l < len(home); l++ {
			for h := 0; h < 4 && h < len(home[l]); h++ {
				id := home[l][h]
				if id != "" && id != "0000000000000000" && !inList[id] {
					t.Fatalf("cookie=%s: homedata[%d][%d]=%s missing from W_01 gameslist", tc.cookie, l, h, id)
				}
			}
		}
	}
	src, err := os.ReadFile(filepath.Join("wii-site", "oss", "serv", "W_01.html"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	for _, want := range []string{"shroomRecommendedList(0)", "shroomRecommendedList(4)", "shroomRecommendedList(8)", "shroomRecommendedList(12)", "shroomRecommendedList(16)"} {
		if !strings.Contains(text, want) {
			t.Errorf("W_01.html lost dynamic welcome list %s", want)
		}
	}
	for _, demo := range []string{"0001000158484145", "000100014E414245", "Mario Kart 64", "Pokémon Rumble"} {
		if strings.Contains(text, demo) {
			t.Errorf("W_01.html still hardcodes demo welcome title %s", demo)
		}
	}
}

func TestNativeV2GamesPreservesLicensedPlatforms(t *testing.T) {
	s := &storefront{apps: []catalogApp{
		{Slug: "vc-snes", Name: "VC SNES", Category: "Virtual Console", Platform: "Super NES", Licensed: true, Shop: Shop{TitleId: "0001000154455331"}},
		{Slug: "licensed-wiiware", Name: "Licensed WiiWare", Category: "WiiWare", Licensed: true, Shop: Shop{TitleId: "0001000154455332"}},
		{Slug: "homebrew-game", Name: "Homebrew Game", Category: "games", Shop: Shop{TitleId: "0001000154455333"}},
		{Slug: "homebrew-emu", Name: "Homebrew Emu", Category: "emulators", Shop: Shop{TitleId: "0001000154455334"}},
		{Slug: "homebrew-tool", Name: "Homebrew Tool", Category: "utilities", Shop: Shop{TitleId: "0001000154455335"}},
	}}
	want := map[string]string{
		"0001000154455331": "Super NES",
		"0001000154455332": "WiiWare",
		"0001000154455333": "WiiWare",
		"0001000154455334": "Homebrew",
		"0001000154455335": "Wii Channels",
	}
	titles := nativeV2TestTitles(t, s.nativeV2Games("B_04", "US"))
	seen := map[string]string{}
	for _, g := range titles[1:] {
		seen[g.ID] = g.Console
	}
	for id, console := range want {
		if seen[id] != console {
			t.Errorf("title %s console=%q, want %q", id, seen[id], console)
		}
	}
}

func TestNativeV2MoreDetailsUsesSelectedTitle(t *testing.T) {
	if _, err := os.Stat("wii-site/oss/serv/B_06.html"); err != nil {
		t.Skip("generated native frontend not in this checkout")
	}
	app := catalogApp{
		Slug: "test-game", Name: "Test Game", Subtitle: "Test Subtitle",
		Category: "games", Shop: Shop{TitleId: "0001000154455354"},
	}
	app.Description.Short = "Short description."
	app.Description.Long = "First paragraph.\n\nSecond paragraph."
	s := &storefront{apps: []catalogApp{app}}
	h := s.nativeV2Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(418) }))
	r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu/oss/serv/B_06.html?titleId=0001000154455354", nil)
	r.Header.Set("User-Agent", nativeV2Agent)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("B_06 status %d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"First paragraph.", "<p>Second paragraph.", `id="image02" style="display:none"`, `id="image01" style="display:none"`, "nativeV2Install()", "function initPage()"} {
		if !strings.Contains(body, want) {
			t.Errorf("native B_06 missing %q", want)
		}
	}
	for _, unwanted := range []string{"Urbanix", `0001000158494745/FFFD0005`, `0001000158494745/FFFD0006`} {
		if strings.Contains(body, unwanted) {
			t.Errorf("native B_06 still contains demo placeholder %q", unwanted)
		}
	}
}

// The main menu must load the native-v2 bridge/state scripts, use the ES3
// native sound override, and call nativeV2Install() like every other page.
func TestNativeV2MainMenuWiring(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("wii-site", "oss", "serv", "W_03.html"))
	if err != nil {
		t.Skip("generated native frontend not in this checkout")
	}
	text := string(data)
	for _, want := range []string{
		`<head><script src="/native-v2/bridge.js"></script><script src="/native-v2/state.js"></script>`,
		`<SCRIPT language="JavaScript" src="/native-v2/sound.js"></SCRIPT>`,
		`<script>nativeV2Install();</script></body>`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("W_03.html missing %q", want)
		}
	}
	if strings.Contains(text, "/oss/oss/common/js//sound.js") {
		t.Error("W_03.html still loads the desktop ES6 sound script")
	}
	// Every other native page loads bridge.js before its page scripts; W_03
	// must not be the odd one out.
	pages, err := filepath.Glob(filepath.Join("wii-site", "oss", "serv", "*.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		b, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "/native-v2/bridge.js") || !strings.Contains(string(b), "/native-v2/state.js") {
			t.Errorf("%s lacks the native-v2 bridge/state scripts", filepath.Base(page))
		}
		if !strings.Contains(string(b), "nativeV2Install()") {
			t.Errorf("%s does not call nativeV2Install()", filepath.Base(page))
		}
	}
}

// The native handler injects the Wii FX/BGM loader before bridge.js, gated on
// both the classic and S-marker user agents, and serves the ES3 sound script
// even when pages request the double-slash URL.
func TestNativeV2HandlerInjectsFXAndServesNativeSound(t *testing.T) {
	if _, err := os.Stat("wii-site/oss/serv/W_03.html"); err != nil {
		t.Skip("generated native frontend not in this checkout")
	}
	s := &storefront{}
	h := s.nativeV2Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(418) }))
	for _, path := range []string{"/oss/serv/W_03.html", "/main", "/oss/serv/B_05.html"} {
		r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu"+path, nil)
		r.Header.Set("User-Agent", nativeV2Agent)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s: status %d", path, w.Code)
		}
		body := w.Body.String()
		loader := strings.Index(body, "shroombrew-wiifx.js")
		bridge := strings.Index(body, "/native-v2/bridge.js")
		if loader < 0 || bridge < 0 || loader > bridge {
			t.Errorf("%s: FX loader (%d) must precede bridge.js (%d)", path, loader, bridge)
		}
		for _, want := range []string{"Wii Shop Channel\\/", "Nintendo Wii", "shroombrew-fx.js", "!window.shroomFX"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: injected loader missing %q", path, want)
			}
		}
		if strings.Count(body, "shroombrew-wiifx.js") != 1 {
			t.Errorf("%s: FX loader injected %d times", path, strings.Count(body, "shroombrew-wiifx.js"))
		}
	}
	for _, path := range []string{"/native-v2/sound.js", "/oss/oss/common/js/sound.js", "/oss/oss/common/js//sound.js"} {
		r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu"+path, nil)
		r.Header.Set("User-Agent", nativeV2Agent)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s: status %d", path, w.Code)
		}
		body := w.Body.String()
		if !strings.Contains(body, "cSE_Forcus=2") || strings.Contains(body, "class wiiSound") {
			t.Errorf("%s: did not serve the ES3 native sound script", path)
		}
	}
}

// Settings stores a country code (DE, GB, CA, ...) in nativev2_region while
// the catalogue server needs a group for recipes and welcome lists. Both sides
// must agree on the country token for game.region, with the console's
// registered country as fallback and an explicit Settings choice winning.
func TestNativeV2RegionSelectionMatchesClient(t *testing.T) {
	req := func(cookies ...string) *http.Request {
		r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu/native-v2/games.js?page=B_04", nil)
		r.Header.Set("User-Agent", nativeV2Agent)
		for i := 0; i+1 < len(cookies); i += 2 {
			r.AddCookie(&http.Cookie{Name: cookies[i], Value: cookies[i+1]})
		}
		return r
	}
	s := &storefront{apps: []catalogApp{
		{Slug: "test", Name: "Test", Category: "games", Shop: Shop{TitleId: "0001000154455339"}},
	}}
	for _, tc := range []struct {
		name, token, group string
		cookies            []string
	}{
		{"default", "US", "US", nil},
		{"settings DE", "DE", "EU", []string{"nativev2_region", "DE"}},
		{"settings CA", "CA", "US", []string{"nativev2_region", "CA"}},
		{"settings GB", "GB", "EU", []string{"nativev2_region", "GB"}},
		{"settings JP", "JP", "JP", []string{"nativev2_region", "JP"}},
		{"group cookie", "EU", "EU", []string{"nativev2_region", "EU"}},
		{"country fallback", "DE", "EU", []string{"shroombrew_country", "DE", "shroombrew_region", "EU"}},
		{"region fallback", "EU", "EU", []string{"shroombrew_region", "EU"}},
		{"settings wins", "GB", "EU", []string{"nativev2_region", "GB", "shroombrew_country", "US", "shroombrew_region", "US"}},
	} {
		r := req(tc.cookies...)
		if got := nativeV2ClientRegion(r); got != tc.token {
			t.Errorf("%s: client region = %q, want %q", tc.name, got, tc.token)
		}
		if got := nativeV2Region(r); got != tc.group {
			t.Errorf("%s: group = %q, want %q", tc.name, got, tc.group)
		}
		titles := nativeV2TestTitles(t, s.nativeV2Games("B_04", nativeV2ClientRegion(r)))
		if len(titles) < 2 {
			t.Fatalf("%s: gameslist has no titles", tc.name)
		}
		if titles[1].Region != tc.token {
			t.Errorf("%s: game region = %q, want %q", tc.name, titles[1].Region, tc.token)
		}
	}
}

// W_03 links to the localized Wii Channels names. B_03/B_04 must map every
// localized name (including the singular German "Wii-Kanal") to the English
// console name the catalogue server emits, or those links show no titles.
func TestNativeV2LocalizedWiiChannelsLinks(t *testing.T) {
	w03, err := os.ReadFile(filepath.Join("wii-site", "oss", "serv", "W_03.html"))
	if err != nil {
		t.Skip("generated native frontend not in this checkout")
	}
	for _, platform := range []string{"Wii-Kanal", "Chaîne Wii", "Wii Channel", "Canale Wii", "Canales Wii", "Wii-kanaal", "Canal de Wii"} {
		if !strings.Contains(string(w03), "platform="+platform) {
			t.Errorf("W_03.html lost the localized Wii Channels link %q", platform)
		}
	}
	for _, page := range []string{"B_03.html", "B_04.html"} {
		b, err := os.ReadFile(filepath.Join("wii-site", "oss", "serv", page))
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		for _, want := range []string{`"Wii-Kanal"`, "wiichannelnames.includes(requestedPlatform)", `requestedPlatform = "Wii Channels"`, "requestedPlatform == game.console"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not normalize localized Wii Channels platforms (%q missing)", page, want)
			}
		}
	}
}

// The native bridge must register the console and mirror the classic flow:
// capture the native EC constructor before oss.js replaces ec, POST device
// info, set the launch marker, and reload once when the server reports a
// language/wallet change.
func TestNativeV2BridgeRegistersConsole(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("wii-site", "bridge.js"))
	if err != nil {
		t.Skip("native frontend bridge not in this checkout")
	}
	text := string(data)
	for _, want := range []string{
		"ECommerceInterface",
		"nativeV2RegisterDevice",
		"/device/register",
		"getDeviceInfo",
		"deviceId", "wirelessMACAddr", "bluetoothMACAddr",
		"shroombrew_reg=1",
		"shroombrew_rl=1",
		"location.reload()",
		"shroombrew_country",
		"shroombrew_region",
		"nativev2_region",
		"nativeV2SyncRegion",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("bridge.js lacks %q", want)
		}
	}
	if !strings.Contains(text, "setTimeout(nativeV2RegisterDevice,30)") {
		t.Error("bridge.js never schedules device registration")
	}
	if strings.Contains(text, "const ") || strings.Contains(text, "=>") || strings.Contains(text, "let ") {
		t.Error("bridge.js must remain ES3-compatible for Wii Opera")
	}
}
