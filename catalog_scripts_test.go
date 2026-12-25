package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func parseClassicGames(t *testing.T, body []byte) []map[string]any {
	t.Helper()
	const prefix = "// Generated from Shroombrew's homebrew catalog.\nvar gameslist = "
	s := string(body)
	if !strings.HasPrefix(s, prefix) || !strings.HasSuffix(s, ";") {
		t.Fatalf("unexpected games.js envelope: %.120q", s)
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(s[len(prefix):len(s)-1]), &rows); err != nil {
		t.Fatalf("games.js JSON: %v", err)
	}
	return rows
}

func TestClassicPageGamesProjectsPerPage(t *testing.T) {
	s := testShop(t)
	titles := s.classicTitles()
	if len(titles) < 3 {
		t.Fatalf("test catalog has %d titles", len(titles))
	}
	selected := titles[1]
	req := func(page, query string) *http.Request {
		target := "/oss/serv/games.js?_for=" + page
		if query != "" {
			target += "&" + query
		}
		return httptest.NewRequest("GET", target, nil)
	}

	// B_04: every row stays, with exactly the fields its renderer reads.
	rows := parseClassicGames(t, s.classicPageGamesJS(req("B_04", "p=1")))
	if len(rows) != len(titles) {
		t.Fatalf("B_04 rows = %d, want %d", len(rows), len(titles))
	}
	allowed := map[string]bool{
		"id": true, "title1": true, "title2": true, "console": true, "publisher": true,
		"genre": true, "displayGenre": true, "rating": true, "releaseUnix": true,
		"points": true, "link": true, "thumbnail": true, "isNew": true, "demo": true,
		"notAvailable": true, "titleVersion": true,
	}
	for i, row := range rows[1:] {
		if row["id"] != titles[i+1].ID || row["title1"] != titles[i+1].Title1 {
			t.Errorf("B_04 row %d changed order or title: %v", i+1, row)
		}
		for k := range row {
			if !allowed[k] {
				t.Errorf("B_04 row %d leaks unused field %q", i+1, k)
			}
		}
	}
	if _, ok := rows[0]["description"]; !ok {
		t.Error("B_04 placeholder lost its zero-value fields")
	}

	// B_03: counted rows per console, region and has-link; the counts add up
	// to the same totals as one row per title.
	rows = parseClassicGames(t, s.classicPageGamesJS(req("B_03", "")))
	want := map[string]int{}
	for _, tt := range titles[1:] {
		want[tt.Console+"|"+tt.Region+"|"+fmt.Sprint(tt.Link != "")]++
	}
	got := map[string]int{}
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Errorf("B_03 row has other fields: %v", row)
		}
		got[row["console"].(string)+"|"+row["region"].(string)+"|"+fmt.Sprint(row["link"] != "")] += int(row["count"].(float64))
	}
	if fmt.Sprint(got) != fmt.Sprint(want) || len(rows)-1 != len(want) {
		t.Errorf("B_03 counts %v, want %v (%d rows)", got, want, len(rows)-1)
	}

	// B_16/B_17: browse rows, keeping id, genre, displayGenre and publisher.
	for _, page := range []string{"B_16", "B_17"} {
		rows = parseClassicGames(t, s.classicPageGamesJS(req(page, "")))
		if len(rows) != len(titles) {
			t.Fatalf("%s rows = %d, want %d", page, len(rows), len(titles))
		}
		for i, row := range rows[1:] {
			want := titles[i+1]
			publisher, _ := row["publisher"].(string)
			if row["id"] != want.ID || row["genre"] != want.Genre || publisher != want.Publisher {
				t.Errorf("%s row %d = %v", page, i+1, row)
			}
		}
	}

	// B_05/B_09/B_10: the selected title keeps every field; the other rows
	// are only id/region/size for the ownedgames block calculation.
	for _, page := range []string{"B_05", "B_09", "B_10"} {
		rows = parseClassicGames(t, s.classicPageGamesJS(req(page, "titleId="+selected.ID)))
		if len(rows) != len(titles) {
			t.Fatalf("%s rows = %d, want %d", page, len(rows), len(titles))
		}
		found := 0
		for i, row := range rows[1:] {
			want := titles[i+1]
			if want.ID == selected.ID {
				found++
				if row["description"] != want.Description || row["attributes"] != want.Attributes {
					t.Errorf("%s selected row lost detail fields: %v", page, row)
				}
			} else {
				if row["id"] != want.ID || row["size"] != float64(want.Size) {
					t.Errorf("%s size row %d = %v", page, i+1, row)
				}
				if len(row) != 3 {
					t.Errorf("%s size row %d has extra fields: %v", page, i+1, row)
				}
			}
		}
		if found != 1 {
			t.Errorf("%s found selected title %d times", page, found)
		}
	}

	// B_06/B_08: just the selected title.
	for _, page := range []string{"B_06", "B_08"} {
		rows = parseClassicGames(t, s.classicPageGamesJS(req(page, "titleId="+selected.ID)))
		if len(rows) != 2 || rows[1]["id"] != selected.ID || rows[1]["controllers"] != selected.Controllers {
			t.Fatalf("%s = %v", page, rows)
		}
	}

	// No marker and no catalogue Referer still gives the full catalogue for
	// direct consumers.
	full := parseClassicGames(t, s.classicPageGamesJS(httptest.NewRequest("GET", "/oss/serv/games.js", nil)))
	if len(full) != len(titles) || full[1]["description"] != titles[1].Description {
		t.Fatalf("direct games.js is not the full catalogue: %d rows", len(full))
	}
	// An old cached page asking for bare games.js is still projected by Referer.
	old := httptest.NewRequest("GET", "/oss/serv/games.js", nil)
	old.Header.Set("Referer", "https://oss-auth.wiirw.bot.nu/oss/serv/B_04.html?p=2")
	rows = parseClassicGames(t, s.classicPageGamesJS(old))
	if len(rows) != len(titles) {
		t.Fatalf("Referer projection rows = %d", len(rows))
	}
	if _, leaked := rows[1]["description"]; leaked {
		t.Error("Referer projection returned the full catalogue")
	}
}

func TestCatalogPageScriptTagCarriesPageAndQuery(t *testing.T) {
	oldRoot := nathanSiteRoot
	root := t.TempDir()
	nathanSiteRoot = root
	t.Cleanup(func() { nathanSiteRoot = oldRoot })
	pageDir := filepath.Join(root, "oss", "serv")
	if err := os.MkdirAll(pageDir, 0o755); err != nil {
		t.Fatal(err)
	}
	html := `<html><head><script type="text/javascript" src="games.js"></script></head><body onload="initPage()"></body></html>`
	if err := os.WriteFile(filepath.Join(pageDir, "B_04.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	s := testShop(t)
	h := s.classicSiteHandler(http.NotFoundHandler())
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/oss/serv/B_04.html?category=Virtual%20Console&p=2", nil)
	req.Header.Set("User-Agent", "Wii Shop Channel/21.0(A)")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `src="/oss/serv/games.js?_for=B_04&amp;category=Virtual+Console&amp;p=2"`) {
		t.Fatalf("B_04 script tag was not rewritten: %s", body)
	}
	if strings.Contains(body, `src="games.js"`) {
		t.Fatal("B_04 still loads the unmarked games.js")
	}
}

func TestClassicCatalogScriptURL(t *testing.T) {
	u := classicCatalogScriptURL("B_04", map[string][]string{
		"category": {"Virtual Console"}, "p": {"1"}, "hb": {"1"},
	})
	if u != "/oss/serv/games.js?_for=B_04&category=Virtual+Console&hb=1&p=1" {
		t.Fatalf("URL = %q", u)
	}
	page, q := classicCatalogRequest(httptest.NewRequest("GET", u, nil))
	if page != "B_04" || q.Get("category") != "Virtual Console" || q.Get("_for") != "" {
		t.Fatalf("parsed page=%q q=%v", page, q)
	}
}

func b04FilterTitles() []classicTitle {
	return []classicTitle{
		{}, // placeholder
		{ID: "00010001AAAAAAAA", Title1: "Mega", Title2: "Demo", Console: "WiiWare", Publisher: "Studio", Genre: "games", DisplayGenre: "Platformer, Demo", Rating: "E", Link: "/download/mega"},
		{ID: "00010001BBBBBBBB", Title1: "Brain", Title2: "", Console: "WiiWare", Publisher: "Puzzle Co", Genre: "utilities", DisplayGenre: "Puzzle", Rating: "T", Link: "/download/brain"},
		{ID: "00010001CCCCCCCC", Title1: "Retro", Title2: "Classic", Console: "NES", Publisher: "Studio", Genre: "Virtual Console", DisplayGenre: "Platformer, Adventure", Rating: "E10", Link: "/download/retro"},
		{ID: "00010001DDDDDDDD", Title1: "Emu", Title2: "", Console: "WiiWare", Publisher: "Homebrew", Genre: "emulators", DisplayGenre: "Emulator", Rating: "E", Link: "/download/emu"},
		{ID: "00010001EEEEEEEE", Title1: "Channel", Title2: "", Console: "Wii Channels", Publisher: "Nintendo", Genre: "Channels", DisplayGenre: "", Rating: "", Link: "/download/chan"},
		{ID: "00010001FFFFFFFF", Title1: "Flash", Title2: "", Console: "WiiWare", Publisher: "Studio", Genre: "flash", DisplayGenre: "", Rating: "M", Link: "/download/flash"},
	}
}

func matchB04IDs(q map[string][]string, cookie string) []string {
	req := httptest.NewRequest("GET", "/oss/serv/games.js", nil)
	if cookie != "" {
		req.Header.Set("Cookie", "other=1; shroomPC="+cookie+"; extra=2")
	}
	f := newClassicB04Filter(map[string][]string(q), req)
	var out []string
	for _, t := range b04FilterTitles()[1:] {
		if f.match(t) {
			out = append(out, t.ID[len(t.ID)-4:])
		}
	}
	return out
}

func TestClassicB04FilterMatchesRenderer(t *testing.T) {
	cases := []struct {
		name   string
		q      map[string][]string
		cookie string
		want   string
	}{
		{"all", nil, "", "AAAA BBBB CCCC DDDD EEEE FFFF"},
		{"section games", map[string][]string{"category": {"games"}}, "", "AAAA"},
		{"section vc", map[string][]string{"category": {"Virtual Console"}}, "", "CCCC"},
		{"section channels", map[string][]string{"platform": {"Wii Channels"}}, "", "EEEE"},
		{"platform channel alias", map[string][]string{"platform": {"Wii-Kanal"}}, "", "EEEE"},
		{"vc=true", map[string][]string{"vc": {"true"}}, "", "CCCC"},
		{"wiiware homebrew", map[string][]string{"category": {"WiiWare"}, "hb": {"1"}}, "", "AAAA BBBB"},
		{"vc homebrew", map[string][]string{"category": {"Virtual Console"}, "hb": {"1"}}, "", "DDDD"},
		{"all homebrew", map[string][]string{"category": {"Homebrew"}, "hb": {"1"}}, "", "AAAA BBBB DDDD FFFF"},
		{"all homebrew emulators", map[string][]string{"category": {"Homebrew"}, "hb": {"1"}, "genre": {"emulators"}}, "", "DDDD"},
		{"genre utilities-or-so", map[string][]string{"genre": {"utilities-or-so"}}, "", "BBBB"},
		{"genre display match", map[string][]string{"genre": {"adventure"}}, "", "CCCC"},
		{"genre flash bypasses section", map[string][]string{"category": {"Virtual Console"}, "genre": {"flash"}}, "", "FFFF"},
		{"title across fields", map[string][]string{"title": {"studio"}}, "", "AAAA CCCC FFFF"},
		{"title demo in title2", map[string][]string{"title": {"dem"}}, "", "AAAA"},
		{"publisher", map[string][]string{"publisher": {"puzzle"}}, "", "BBBB"},
		{"console only", map[string][]string{"platform": {"nes"}}, "", "CCCC"},
		{"console only homebrew", map[string][]string{"platform": {"Homebrew"}}, "", ""},
		{"pc none", nil, "", "AAAA BBBB CCCC DDDD EEEE FFFF"},
		{"pc everyone hides T/M", nil, "e10", "AAAA CCCC DDDD EEEE"},
		{"pc teen hides M", nil, "t", "AAAA BBBB CCCC DDDD EEEE"},
		{"pc mature", nil, "m", "AAAA BBBB CCCC DDDD EEEE FFFF"},
		{"pc unknown level", nil, "zzz", "AAAA BBBB CCCC DDDD EEEE FFFF"},
	}
	for _, tc := range cases {
		got := matchB04IDs(tc.q, tc.cookie)
		gotS := strings.Join(got, " ")
		if gotS != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, gotS, tc.want)
		}
	}
}

func TestClassicB04MeasurementRows(t *testing.T) {
	// The real catalog stores ratings as E/E10/T/M; make sure those exact
	// values gate like the page's ratingAge.
	for rating, wantAge := range map[string]int{"E": 6, "EC": 6, "E10": 10, "T": 13, "M": 17, "AO": 18, "": 0, "RP": 0, "e10": 10} {
		if got := classicB04RatingAge(rating); got != wantAge {
			t.Errorf("rating %q age = %d, want %d", rating, got, wantAge)
		}
	}
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Cookie", "shroomPC=e; shroomPC=m")
	if got := classicB04PCAge(req); got != 6 {
		t.Errorf("first shroomPC cookie age = %d, want 6", got)
	}
}

func TestClassicB04EndToEndFilter(t *testing.T) {
	s := testShop(t)
	// testShop has a games row and a utilities row, both homebrew.
	req := func(query string) *http.Request {
		return httptest.NewRequest("GET", "/oss/serv/games.js?_for=B_04&"+query, nil)
	}
	rows := parseClassicGames(t, s.classicPageGamesJS(req("category=games&hb=1")))
	if len(rows) != 3 {
		t.Fatalf("homebrew games/hb rows = %d, want 3 (placeholder + 2 homebrew)", len(rows))
	}
	rows = parseClassicGames(t, s.classicPageGamesJS(req("category=WiiWare&hb=1&title=demo")))
	if len(rows) != 2 || rows[1]["title1"] != "Demo <script>" {
		t.Fatalf("homebrew title search rows = %v", rows)
	}
	rows = parseClassicGames(t, s.classicPageGamesJS(req("category=Virtual%20Console&hb=1")))
	if len(rows) != 1 {
		t.Fatalf("VC homebrew rows = %d, want 1 placeholder", len(rows))
	}
}

func TestClassicMoreDetailsWiresBackByAssignment(t *testing.T) {
	page := `<script>var p = new URLSearchParams(location.search);</script>` +
		`<div id="text" class="buttonTextBlackM">demo</div><div id="image02"></div><div id="image01"></div>` +
		`<span id="Title1"></span><span id="Title2"></span><div id="Console"></div>` +
		`<img src="/oss/ccs/0001000158494745/FFFD0005" /><img src="/oss/ccs/0001000158494745/FFFD0006" /></body>`
	got := classicMoreDetailsPage(page, catalogApp{Name: "Demo"}, "en")
	if !strings.Contains(got, "window.initPage=function(){if(window.shroomB06Ready)return;") || !strings.Contains(got, "addEventListener('load'") {
		t.Fatalf("B_06 page does not assign window.initPage")
	}
	if strings.Contains(got, "function initPage(){if(typeof setUnderButtonL") {
		t.Fatalf("B_06 page still declares initPage instead of assigning it")
	}
}

// The ported B_06 is Nintendo's, whose initPage runs on a console; the
// replacement left the page without Back there.
func TestClassicMoreDetailsKeepsNintendosInitPage(t *testing.T) {
	page := `<script>function initPage()\n{\n\tsetUnderButtonL(true, "Back", "javascript:showBack()", "snd.playSE(cSE_Cancel)");\n}</script>` +
		`<div id="text" class="buttonTextBlackM"></div><div id="image02"></div><span id="Title1"></span></body>`
	got := classicMoreDetailsPage(page, catalogApp{Name: "Demo"}, "en")
	if strings.Contains(got, "window.initPage=") {
		t.Fatal("the ported B_06's own initPage was replaced")
	}
	if !strings.Contains(got, `id="Title1">Demo</span>`) {
		t.Fatalf("B_06 was not filled: %s", got)
	}
}

// The console scrolls B_04's list with the Wii Remote D-pad through the
// page's kdown(); the archived inline one is ES6, so the renderer supplies it
// and focuses the list like the original initPage.
func TestClassicCatalogFallbackScrollsWithRemote(t *testing.T) {
	js := string(classicCatalogFallbackJS())
	for _, want := range []string{"window.kdown=function", "c==175", "c==176", "scrollTop-=30", "scrollTop+=30", "frame.focus()"} {
		if !strings.Contains(js, want) {
			t.Errorf("catalog renderer lacks %q", want)
		}
	}
}

func TestDLCTileOpensTheDLCList(t *testing.T) {
	q := url.Values{"vc": {"true"}, "platform": {"DLC"}, "p": {"1"}}
	f := newClassicB04Filter(q, nil)
	if !f.match(classicTitle{ID: "1", Genre: "DLC", Console: "DLC"}) || f.match(classicTitle{ID: "2", Genre: "Virtual Console", Console: "NES"}) {
		t.Error("B_03's DLC tile does not list the add-ons")
	}
}
