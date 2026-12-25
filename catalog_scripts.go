package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
)

// The archived catalogue pages ask their relative games.js for /oss/serv/games.js,
// which used to answer with the whole catalogue (about 1.2 MB). On the console
// that, with the special-day effects loaded, runs Wii Opera out of memory
// (209592, WWW_EVT_OUT_OF_MEMORY). Each page only reads a few fields from the
// list, so the page's script tag names the page and its query and the server
// sends the rows and fields that page actually uses.
var classicCatalogPages = map[string]string{
	"/oss/serv/B_03.html": "B_03",
	"/oss/serv/B_04.html": "B_04",
	"/oss/serv/B_05.html": "B_05",
	"/oss/serv/B_06.html": "B_06",
	"/oss/serv/B_08.html": "B_08",
	"/oss/serv/B_09.html": "B_09",
	"/oss/serv/B_10.html": "B_10",
	"/oss/serv/B_16.html": "B_16",
	"/oss/serv/B_17.html": "B_17",
}

var classicCatalogPageNames = map[string]bool{
	"B_03": true, "B_04": true, "B_05": true, "B_06": true, "B_08": true,
	"B_09": true, "B_10": true, "B_16": true, "B_17": true,
}

// classicCatalogPageForPath returns the page key ("B_04") for an archived shop
// page path. The site stores some pages without the .html suffix.
func classicCatalogPageForPath(p string) string {
	clean := path.Clean(p)
	if page, ok := classicCatalogPages[clean]; ok {
		return page
	}
	if !strings.HasSuffix(clean, ".html") {
		if page, ok := classicCatalogPages[clean+".html"]; ok {
			return page
		}
	}
	return ""
}

// classicCatalogScriptURL is the games.js URL for one catalogue page: it keeps
// the page's query (so the list can filter exactly as before) and marks which
// page is loading it, so the response can be tailored to that page and cached
// safely by URL.
func classicCatalogScriptURL(page string, q url.Values) string {
	out := url.Values{}
	for k, values := range q {
		for _, v := range values {
			out.Add(k, v)
		}
	}
	out.Set("_for", page)
	return "/oss/serv/games.js?" + out.Encode()
}

func classicCatalogRequest(r *http.Request) (string, url.Values) {
	q := r.URL.Query()
	if page := q.Get("_for"); classicCatalogPageNames[page] {
		q.Del("_for")
		return page, q
	}
	// Older cached pages (and direct requests from a console page) still ask
	// for bare /oss/serv/games.js; the Referer names the page and its query.
	if ref, err := url.Parse(r.Referer()); err == nil && ref.Host != "" {
		if page := classicCatalogPageForPath(ref.Path); page != "" {
			return page, ref.Query()
		}
	}
	return "", nil
}

// classicCatalogRow is the B_04 catalogue renderer's projection: only the
// fields classicCatalogFallbackJS reads from each title.
type classicCatalogRow struct {
	ID           string `json:"id"`
	Title1       string `json:"title1,omitempty"`
	Title2       string `json:"title2,omitempty"`
	Console      string `json:"console,omitempty"`
	Publisher    string `json:"publisher,omitempty"`
	Genre        string `json:"genre,omitempty"`
	DisplayGenre string `json:"displayGenre,omitempty"`
	Rating       string `json:"rating,omitempty"`
	ReleaseUnix  int64  `json:"releaseUnix,omitempty"`
	Points       string `json:"points"`
	Link         string `json:"link,omitempty"`
	Thumbnail    string `json:"thumbnail,omitempty"`
	IsNew        bool   `json:"isNew,omitempty"`
	Demo         bool   `json:"demo,omitempty"`
	NotAvailable bool   `json:"notAvailable,omitempty"`
	TitleVersion int    `json:"titleVersion,omitempty"`
}

// classicConsoleRow is what B_03's console-banner counter reads: one row
// per console, region and whether the titles have a link, with how many
// titles it stands for. B_03 filters only on those three fields, so the
// counts come out the same as one row per title, which (1633 rows) ran the
// console browser out of memory (209592) once B_03 drew its banners.
type classicConsoleRow struct {
	Console string `json:"console"`
	Region  string `json:"region"`
	Link    string `json:"link"`
	Count   int    `json:"count"`
}

// classicBrowseRow is what B_16/B_17's genre and publisher banners read.
type classicBrowseRow struct {
	ID           string `json:"id"`
	Genre        string `json:"genre"`
	DisplayGenre string `json:"displayGenre,omitempty"`
	Publisher    string `json:"publisher,omitempty"`
}

// classicSizeRow lets B_05, B_09 and B_10 add up the blocks of titles already
// owned on the console (ownedgames is client-side, so every id/size/region
// must remain).
type classicSizeRow struct {
	ID     string `json:"id"`
	Region string `json:"region"`
	Size   int64  `json:"size"`
}

func classicGamesJSON(rows []any) []byte {
	all := make([]any, 0, len(rows)+1)
	all = append(all, classicTitle{}) // The imported catalog UI begins at index one.
	all = append(all, rows...)
	b, _ := json.Marshal(all)
	return append([]byte("// Generated from Shroombrew's homebrew catalog.\nvar gameslist = "), append(b, ';')...)
}

// classicPageGamesJS answers a catalogue page's games.js with only the titles
// and fields that page reads, keeping every visible list and calculation the
// same as with the full catalogue.
func (s *storefront) classicPageGamesJS(r *http.Request) []byte {
	page, q := classicCatalogRequest(r)
	if page == "" {
		return s.classicGamesJS()
	}
	titles := s.classicTitles()
	rows := make([]any, 0, len(titles)-1)
	switch page {
	case "B_03":
		index := make(map[classicConsoleRow]int)
		for _, t := range titles[1:] {
			key := classicConsoleRow{Console: t.Console, Region: t.Region}
			if t.Link != "" {
				key.Link = "1"
			}
			i, ok := index[key]
			if !ok {
				i = len(rows)
				index[key] = i
				key.Count = 0
				rows = append(rows, key)
			}
			row := rows[i].(classicConsoleRow)
			row.Count++
			rows[i] = row
		}
	case "B_04":
		filter := newClassicB04Filter(q, r)
		for _, t := range titles[1:] {
			if !filter.match(t) {
				continue
			}
			t = s.markForConsole(r, t)
			rows = append(rows, classicCatalogRow{
				ID: t.ID, Title1: t.Title1, Title2: t.Title2, Console: t.Console,
				Publisher: t.Publisher, Genre: t.Genre, DisplayGenre: t.DisplayGenre,
				Rating: t.Rating, ReleaseUnix: t.ReleaseUnix, Points: t.Points,
				Link: t.Link, Thumbnail: t.Thumbnail, IsNew: t.IsNew, Demo: t.Demo,
				NotAvailable: t.NotAvailable, TitleVersion: t.TitleVersion,
			})
		}
	case "B_05", "B_09", "B_10":
		selected := q.Get("titleId")
		for _, t := range titles[1:] {
			if t.ID == selected {
				rows = append(rows, s.markForConsole(r, t))
			} else {
				rows = append(rows, classicSizeRow{ID: t.ID, Region: t.Region, Size: t.Size})
			}
		}
	case "B_06", "B_08":
		selected := q.Get("titleId")
		for _, t := range titles[1:] {
			if t.ID == selected {
				rows = append(rows, s.markForConsole(r, t))
			}
		}
	case "B_16", "B_17":
		for _, t := range titles[1:] {
			rows = append(rows, classicBrowseRow{ID: t.ID, Genre: t.Genre, DisplayGenre: t.DisplayGenre, Publisher: t.Publisher})
		}
	default:
		return s.classicGamesJS()
	}
	return classicGamesJSON(rows)
}

// classicB04Filter mirrors the filtering in classicCatalogFallbackJS. The
// B_04 page used to fetch every catalogue row and narrow it in the console's
// ES3 renderer; on a special-day page the whole list no longer fits in the
// console's memory. The page's games.js URL carries its own query (and the
// console sends its shroomPC cookie), so rows that the renderer would discard
// need not be sent at all. The renderer still receives every row it would
// have shown and still sorts and paginates them itself.
type classicB04Filter struct {
	cat         string
	hb          bool
	title       string
	genre       string
	publisher   string
	consoleOnly bool
	platform    string
	platformLow string
	pcAge       int
}

var (
	classicB04ChannelRe = regexp.MustCompile(`channel|kanal|cha.ne|canal`)
	classicB04ConsoleRe = regexp.MustCompile(`(?i)^(nes|super nes|nintendo 64|turbografx-?16|sega genesis|neo ?geo|master system|virtual console arcade|commodore 64|msx|dlc|homebrew)$`)
)

func classicB04Value(q url.Values, name string) string {
	return q.Get(name)
}

func classicB04Section(q url.Values) string {
	if c := classicB04Value(q, "category"); c != "" {
		return c
	}
	if strings.EqualFold(classicB04Value(q, "platform"), "dlc") {
		return "DLC" // B_03's tile sends vc=true along
	}
	if classicB04Value(q, "vc") == "true" {
		return "Virtual Console"
	}
	p := strings.ToLower(classicB04Value(q, "platform"))
	switch {
	case strings.Contains(p, "wiiware"):
		return "WiiWare"
	case strings.Contains(p, "virtual"):
		return "Virtual Console"
	case classicB04ChannelRe.MatchString(p):
		return "Channels"
	}
	return ""
}

func classicB04PCAge(r *http.Request) int {
	if r == nil {
		return 0
	}
	// The page reads document.cookie with
	// /(?:^|;\s*)shroomPC=([a-z0-9]+)/.
	raw := r.Header.Get("Cookie")
	level := ""
	for _, field := range strings.Split(raw, ";") {
		field = strings.TrimSpace(field)
		if strings.HasPrefix(field, "shroomPC=") {
			v := field[len("shroomPC="):]
			n := 0
			for n < len(v) && ((v[n] >= 'a' && v[n] <= 'z') || (v[n] >= '0' && v[n] <= '9')) {
				n++
			}
			level = v[:n]
			break
		}
	}
	switch level {
	case "e":
		return 6
	case "e10":
		return 10
	case "t":
		return 13
	case "m":
		return 18
	}
	return 0
}

func classicB04RatingAge(rating string) int {
	switch strings.ToUpper(rating) {
	case "E", "EC":
		return 6
	case "E10":
		return 10
	case "T":
		return 13
	case "M":
		return 17
	case "AO":
		return 18
	}
	return 0
}

func newClassicB04Filter(q url.Values, r *http.Request) classicB04Filter {
	platform := classicB04Value(q, "platform")
	return classicB04Filter{
		cat:         strings.ToLower(classicB04Section(q)),
		hb:          classicB04Value(q, "hb") == "1",
		title:       strings.ToLower(classicB04Value(q, "title")),
		genre:       strings.ToLower(classicB04Value(q, "genre")),
		publisher:   strings.ToLower(classicB04Value(q, "publisher")),
		consoleOnly: classicB04ConsoleRe.MatchString(platform),
		platformLow: strings.ToLower(platform),
		pcAge:       classicB04PCAge(r),
	}
}

func (f classicB04Filter) inSection(g string) bool {
	if f.hb {
		switch f.cat {
		case "virtual console":
			return g == "emulators"
		case "homebrew":
			// W_03's Homebrew banner: every homebrew title and the Flash games.
			return g == "games" || g == "utilities" || g == "media" || g == "demos" || g == "emulators" || g == "flash"
		}
		return g == "games" || g == "utilities" || g == "media" || g == "demos"
	}
	if f.cat != "" {
		return g == f.cat
	}
	return true
}

func (f classicB04Filter) matchGenre(t classicTitle) bool {
	g := strings.ToLower(t.Genre)
	if f.genre == "flash" {
		return g == "flash"
	}
	if !f.inSection(g) {
		return false
	}
	if f.genre == "" {
		return true
	}
	if f.genre == "utilities-or-so" {
		return g == "utilities" || g == "media" || g == "demos"
	}
	if g == f.genre {
		return true
	}
	for _, part := range strings.Split(strings.ToLower(t.DisplayGenre), ",") {
		if strings.TrimSpace(part) == f.genre {
			return true
		}
	}
	return false
}

func (f classicB04Filter) match(t classicTitle) bool {
	if t.ID == "" {
		return false
	}
	if f.title != "" {
		hay := strings.ToLower(t.Title1 + " " + t.Title2 + " " + t.Publisher)
		if !strings.Contains(hay, f.title) {
			return false
		}
	}
	if f.consoleOnly && strings.ToLower(t.Console) != f.platformLow {
		return false
	}
	if !f.matchGenre(t) {
		return false
	}
	if f.publisher != "" && !strings.Contains(strings.ToLower(t.Publisher), f.publisher) {
		return false
	}
	if f.pcAge != 0 {
		ra := classicB04RatingAge(t.Rating)
		if ra != 0 && ra > f.pcAge {
			return false
		}
	}
	return true
}
