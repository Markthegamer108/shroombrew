package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const nativeV2Agent = "Wii Shop Channel/21.0(S)"

func (s *storefront) nativeV2Games(page, region string) []byte {
	token := nativeV2RegionToken(region)
	if token == "" {
		token = "US"
	}
	group := normalizeRegionGroup(token)
	if group == "" {
		group = regionGroupForCountry(token)
	}
	if group == "" {
		group = "US"
	}
	var titles []classicTitle
	if page == "W_01" {
		// W_01 builds its tiles by matching homedata (from home.js) against
		// gameslist, so the welcome page's list must contain exactly those
		// featured titles in the same list order, not the first rows of the
		// full catalog.
		titles = s.featuredTitles(group)
	} else {
		titles = s.classicTitles()
	}
	for i := 1; i < len(titles); i++ {
		g := &titles[i]
		g.Region = token
		g.Thumbnail = "FFFD0001"
		// Licensed titles keep the real Wii Shop platform (NES, Super NES,
		// Virtual Console, ...). Only homebrew sections use the copied
		// frontend's coarse category names.
		switch strings.ToLower(g.Genre) {
		case "games":
			g.Console = "WiiWare"
		case "emulators":
			g.Console = "Homebrew"
		case "utilities", "demos", "media":
			g.Console = "Wii Channels"
		}
		if i <= 20 {
			g.Attributes = "popular"
		}
		if g.ReleaseUnix > 0 {
			g.Date = time.Unix(g.ReleaseUnix, 0).UTC().Format("01/02/2006")
			g.Added = g.Date
		}
	}
	b, _ := json.Marshal(titles)
	return append([]byte("var gameslist="), append(b, ';')...)
}

// nativeV2RegionToken normalizes a native frontend region selection. Settings
// stores the console's country (CA, DE, JP, ...) in nativev2_region and the
// page scripts compare game.region to that same value; older requests may
// carry a coarse group code (US/EU/JP/KR) instead.
func nativeV2RegionToken(region string) string {
	v := strings.ToUpper(strings.TrimSpace(region))
	if v == "" {
		return ""
	}
	if rg := normalizeRegionGroup(v); rg != "" {
		return rg
	}
	if regionGroupForCountry(v) != "" {
		return v
	}
	return ""
}

// nativeV2ClientRegion is the value the native pages keep in parent.region.
// It mirrors bridge.js: an explicit Settings choice (nativev2_region) wins,
// then the console's registered country, then its region group, then US.
func nativeV2ClientRegion(r *http.Request) string {
	if c, err := r.Cookie("nativev2_region"); err == nil {
		if v, err := url.QueryUnescape(c.Value); err == nil {
			if token := nativeV2RegionToken(v); token != "" {
				return token
			}
		}
	}
	if token := nativeV2RegionToken(countryFor(r)); token != "" {
		return token
	}
	if c, err := r.Cookie("shroombrew_region"); err == nil {
		if rg := normalizeRegionGroup(c.Value); rg != "" {
			return rg
		}
	}
	return "US"
}

// nativeV2Region picks the coarse region group for the native frontend's
// catalogue lists and recipes.
func nativeV2Region(r *http.Request) string {
	token := nativeV2ClientRegion(r)
	if rg := normalizeRegionGroup(token); rg != "" {
		return rg
	}
	if rg := regionGroupForCountry(token); rg != "" {
		return rg
	}
	return "US"
}

// nativeV2FXLoader loads the special-day effects and BGM pump before the
// page's bridge.js/oss.js. The S-marker shop user agent may not include
// "Nintendo Wii", so match the Shop Channel marker as well.
const nativeV2FXLoader = `<script>if(!window.shroomFX)document.write('<script src="'+(/Nintendo Wii/.test(navigator.userAgent)||/Wii Shop Channel\//.test(navigator.userAgent)?'/shroombrew-wiifx.js':'/shroombrew-fx.js')+'"><\/script>');</script>`

func nativeV2InjectFX(text string) string {
	if strings.Contains(text, "shroombrew-wiifx.js") || strings.Contains(text, "shroombrew-fx.js") {
		return text
	}
	i := strings.Index(strings.ToLower(text), "<head>")
	if i < 0 {
		return text
	}
	const tag = "<head>"
	return text[:i+len(tag)] + nativeV2FXLoader + text[i+len(tag):]
}

// nativeV2MoreDetailsPage replaces B_06's captured Urbanix paragraph and
// screenshots with the selected title's. It leaves the page's own initPage
// and the nativeV2Install bridge untouched.
func nativeV2MoreDetailsPage(text string, app catalogApp, lang string) string {
	titleID := classicTitleIDForApp(app)
	desc := moreDetailsDescription(titleID, app, lang)
	if start := strings.Index(text, `<div id="text" class="buttonTextBlackM">`); start >= 0 {
		if end := strings.Index(text[start:], `<div id="image02">`); end > 0 {
			text = text[:start] + `<div id="text" class="buttonTextBlackM">` + desc + "</div>\n  " + text[start+end:]
		}
	}
	shots := moreDetailsScreenshotURLs(titleID, lang)
	if len(shots) > 0 {
		text = strings.Replace(text, `src="/oss/ccs/0001000158494745/FFFD0005"`, `src="`+shots[0]+`"`, 1)
	} else {
		text = strings.Replace(text, `src="/oss/ccs/0001000158494745/FFFD0005"`, `src="/oss/oss/common/images/spacer.gif"`, 1)
		text = strings.Replace(text, `<div id="image02">`, `<div id="image02" style="display:none">`, 1)
	}
	if len(shots) > 1 {
		text = strings.Replace(text, `src="/oss/ccs/0001000158494745/FFFD0006"`, `src="`+shots[1]+`"`, 1)
	} else {
		text = strings.Replace(text, `src="/oss/ccs/0001000158494745/FFFD0006"`, `src="/oss/oss/common/images/spacer.gif"`, 1)
		text = strings.Replace(text, `<div id="image01">`, `<div id="image01" style="display:none">`, 1)
	}
	return text
}

// Only the new WAD's explicit user-agent marker selects this frontend.
// Unmodified and earlier clients continue to use their existing route.
func (s *storefront) nativeV2Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := path.Clean("/" + r.URL.Path)
		if r.Header.Get("SOAPAction") != "" || (!strings.Contains(r.UserAgent(), nativeV2Agent) && !strings.HasPrefix(cleanPath, "/native-v2/")) {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("X-Shroombrew-Frontend", "native-v2-20261017")
		w.Header().Set("Cache-Control", "no-store, max-age=0")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Add("Vary", "User-Agent")
		switch cleanPath {
		case "/native-v2/state.js":
			id, err := walletID(w, r)
			if err != nil {
				http.Error(w, "Wallet unavailable", 500)
				return
			}
			balance, err := walletBalance(id)
			if err != nil {
				http.Error(w, "Wallet unavailable", 500)
				return
			}
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			token, _ := json.Marshal(csrfToken(id))
			fmt.Fprintf(w, "points=%d;var nativeV2CSRF=%s;", balance, token)
			return
		case "/native-v2/points":
			id, err := walletID(w, r)
			if err != nil {
				http.Error(w, "Wallet unavailable", 500)
				return
			}
			if !validShopPost(r, id) {
				http.Error(w, "Reload the page and try again", 403)
				return
			}
			balance, err := walletAdd(id)
			if err != nil {
				http.Error(w, "Wallet unavailable", 500)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprint(w, balance)
			return
		case "/native-v2/games.js", "/oss/serv/games.js":
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Write(s.nativeV2Games(r.URL.Query().Get("page"), nativeV2ClientRegion(r)))
			return
		case "/native-v2/home.js", "/oss/serv/home.js":
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Write(s.classicHomeJSForRegion(r, nativeV2Region(r)))
			return
		case "/native-v2/sound.js", "/oss/oss/common/js/sound.js":
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Write(classicSoundJS())
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		name := cleanPath
		switch name {
		case "/font2.ttf":
			name = "/oss/serv/font2.ttf"
		case "/", "/startup":
			name = "/oss/serv/W_01.html"
		case "/main":
			name = "/oss/serv/W_03.html"
		case "/settings":
			name = "/oss/serv/S_01.html"
		case "/news":
			name = "/oss/serv/W_02.html"
		case "/browse", "/catalog", "/search":
			name = "/oss/serv/B_04.html"
		case "/categories":
			name = "/oss/serv/B_23.html"
		case "/native-v2/bridge.js":
			name = "/bridge.js"
		}
		if strings.HasPrefix(name, "/oss/ccs/") {
			next.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(name, "/oss/serv/") {
			if strings.HasSuffix(name, ".jsp") {
				name = strings.TrimSuffix(name, ".jsp") + ".html"
			}
			if filepath.Ext(name) == "" {
				name += ".html"
			}
		}
		local := filepath.Join("./wii-site", filepath.FromSlash(strings.TrimPrefix(name, "/")))
		info, err := os.Stat(local)
		if err != nil || info.IsDir() {
			// Art and fonts retain the downloaded reference bytes. The native
			// homebrew title-icon route continues to resolve through the catalog.
			local = filepath.Join("./reference-site", filepath.FromSlash(strings.TrimPrefix(name, "/")))
			info, err = os.Stat(local)
		}
		if err != nil || info.IsDir() {
			next.ServeHTTP(w, r)
			return
		}
		ext := strings.ToLower(filepath.Ext(local))
		if ext == ".html" || ext == ".js" || ext == ".css" {
			b, err := os.ReadFile(local)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			text := string(b)
			for _, origin := range []string{"https://wiishopchannel.net", "http://wiishopchannel.net", "https://wiishopchannel.neocities.org", "http://wiishopchannel.neocities.org"} {
				text = strings.ReplaceAll(text, origin, "")
			}
			text = shopServiceHosts(text, shopBaseDomain(r.Host))
			if name == "/oss/serv/B_06.html" {
				if id := strings.ToUpper(r.URL.Query().Get("titleId")); id != "" {
					if app, ok := s.appByTitleID(id); ok {
						text = nativeV2MoreDetailsPage(text, app, langFor(r))
					}
				}
			}
			if ext == ".html" {
				text = nativeV2InjectFX(text)
			}
			w.Header().Set("Content-Type", mime.TypeByExtension(ext))
			http.ServeContent(w, r, filepath.Base(local), info.ModTime(), bytes.NewReader([]byte(text)))
			return
		}
		http.ServeFile(w, r, local)
	})
}
