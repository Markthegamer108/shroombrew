package main

import (
	"archive/zip"
	"bytes"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// The CCS folders include the original operations guides as ZIP archives of
// HTML, images and page scripts. The shop opened them in the same Opera view.
// This serves the archive directly, so relative image and page links keep
// working under /manual/<titleId>/....

type manualRef struct {
	zip   string
	entry string // path relative to the archive's html/ directory
}

var manualCache = struct {
	sync.Mutex
	m map[string]manualRef
}{m: map[string]manualRef{}}

var manualZips = struct {
	sync.Mutex
	m map[string]*zip.ReadCloser
}{m: map[string]*zip.ReadCloser{}}

func manualLang(lang string) string {
	switch lang {
	case "ja":
		return "ja"
	case "ko":
		return "ko"
	case "de", "fr", "es", "it", "nl":
		return lang
	}
	return "en"
}

// findManual picks an archive and entry for a title and language. The entry is
// index.html when the archive has one, otherwise the first page in the wanted
// language, otherwise any page.
// validTitleID accepts exactly 16 hex digits, so a title ID can be used as a
// directory name.
func validTitleID(id string) bool {
	if len(id) != 16 {
		return false
	}
	for _, c := range id {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'F' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func findManual(titleID, lang string) (manualRef, bool) {
	if !validTitleID(titleID) {
		return manualRef{}, false
	}
	key := titleID + "|" + manualLang(lang)
	manualCache.Lock()
	if ref, ok := manualCache.m[key]; ok {
		manualCache.Unlock()
		return ref, ref.zip != ""
	}
	manualCache.Unlock()

	dir := filepath.Join(nathanSiteRoot, "oss", "ccs", titleID)
	files, err := os.ReadDir(dir)
	if err != nil {
		return manualRef{}, false
	}
	want := "/" + manualLang(lang) + "/"
	var best manualRef
	for _, file := range files {
		if file.IsDir() || !strings.HasPrefix(file.Name(), "FFFD") {
			continue
		}
		zipPath := filepath.Join(dir, file.Name())
		zr, err := zip.OpenReader(zipPath)
		if err != nil {
			continue
		}
		var rootIndex, langIndex, langPage, anyPage string
		for _, f := range zr.File {
			name := f.Name
			lower := strings.ToLower(name)
			if !strings.HasSuffix(lower, ".html") && !strings.HasSuffix(lower, ".htm") {
				continue
			}
			rel := strings.TrimPrefix(name, "html/")
			if rel == name {
				continue
			}
			base := strings.ToLower(path.Base(rel))
			isIndex := base == "index.html" || base == "index.htm"
			if isIndex && strings.EqualFold(rel, base) {
				rootIndex = rel
			}
			if isIndex && strings.Contains(strings.ToLower(rel), want) && langIndex == "" {
				langIndex = rel
			}
			if strings.Contains(strings.ToLower(rel), want) && langPage == "" {
				langPage = rel
			}
			if anyPage == "" {
				anyPage = rel
			}
		}
		zr.Close()
		switch {
		case langIndex != "":
			best = manualRef{zip: zipPath, entry: langIndex}
		case rootIndex != "":
			best = manualRef{zip: zipPath, entry: rootIndex}
		case langPage != "":
			best = manualRef{zip: zipPath, entry: langPage}
		case anyPage != "":
			best = manualRef{zip: zipPath, entry: anyPage}
		}
		if best.zip != "" {
			break
		}
	}
	manualCache.Lock()
	manualCache.m[key] = best
	manualCache.Unlock()
	return best, best.zip != ""
}

func manualZip(path string) (*zip.ReadCloser, error) {
	manualZips.Lock()
	defer manualZips.Unlock()
	if zr, ok := manualZips.m[path]; ok {
		return zr, nil
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	manualZips.m[path] = zr
	return zr, nil
}

// shopManualTitle is the Wii Shop Channel itself. Its Shopping Guide is the
// archived Nintendo manual (ccs FFFD1AA9, the July 2016 build: English,
// French, Spanish, German, Dutch, Italian, Japanese). The Korean shop
// (HABK) had its own guide (ccs FFFD000C, August 2016).
const (
	shopManualTitle   = "0001000248414241"
	shopManualTitleKR = "000100024841424B"
)

func isShopManual(id string) bool { return id == shopManualTitle || id == shopManualTitleKR }

// shopManualEntry picks the Shopping Guide's start page the way the guide's
// own html/index.html does from country, language and region (that page
// needs query.js/index.js helpers that were never archived).
func shopManualEntry(r *http.Request) (string, string) {
	lang, country := langFor(r), countryFor(r)
	region := nativeV2Region(r)
	if region == "KR" || lang == "ko" {
		if _, ok := findManual(shopManualTitleKR, "ko"); ok {
			return shopManualTitleKR, "manual/NOK/index/index_Frameset.html"
		}
	}
	return shopManualTitle, shopManualEntryWorld(lang, country, region)
}

func shopManualEntryWorld(lang, country, region string) string {
	switch region {
	case "JP", "KR":
		return "manual/NCL/index/index_Frameset.html"
	case "EU":
		switch {
		case country == "AU":
			return "manual/NOE/startup_aus.html"
		case country == "NZ":
			return "manual/NOE/startup_nze.html"
		case country == "DE":
			return "manual/NOE/startup_noe.html"
		}
		switch lang {
		case "es":
			return "manual/NOE/startup_esp.html"
		case "fr":
			return "manual/NOE/startup_fra.html"
		case "de":
			return "manual/NOE/startup_ger.html"
		case "nl":
			return "manual/NOE/startup_hol.html"
		case "it":
			return "manual/NOE/startup_ita.html"
		}
		return "manual/NOE/startup.html"
	}
	switch lang {
	case "es":
		return "manual/NOA/startup_esp.html"
	case "fr":
		return "manual/NOA/startup_fra.html"
	}
	return "manual/NOA/startup.html"
}

// shopManualHelper supplies, on the console, the one function the archived
// guide needs from the shop around it: showBack, used by its Back bar and by
// wiiCloseManual. It returns to the page the guide was opened from (the
// sbManRet cookie set by showHelp). Sounds, wallpaper and HOME stay native.
const shopManualHelper = `<script type="text/javascript">function showBack(){var m=document.cookie.match(/(?:^|; )sbManRet=([^;]*)/),u=m?decodeURIComponent(m[1]):'';if(!/^\/[A-Za-z0-9_\/.?=&%-]*$/.test(u)||u.indexOf('//')===0)u='/oss/serv/W_03.html';location.href=u;}</script>`

// manualPage redirects /manual?titleId=... to the archive's entry page.
func (s *storefront) manualPage(w http.ResponseWriter, r *http.Request) {
	id := strings.ToUpper(r.URL.Query().Get("titleId"))
	if !validTitleID(id) {
		http.NotFound(w, r)
		return
	}
	if isShopManual(id) {
		if gid, entry := shopManualEntry(r); gid != "" {
			if _, ok := findManual(gid, langFor(r)); ok {
				http.Redirect(w, r, "/manual/"+gid+"/"+entry, http.StatusFound)
				return
			}
		}
	}
	ref, ok := findManual(id, langFor(r))
	if !ok {
		// A Flash title's HOME Menu has "View Detailed Instructions", which
		// opens this address: its shop page has the controls.
		if app, found := s.appByTitleID(id); found && app.Flash {
			http.Redirect(w, r, "/oss/serv/B_06.html?titleId="+id, http.StatusFound)
			return
		}
		http.Error(w, "No operations guide is available for this title.", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, "/manual/"+id+"/"+ref.entry, http.StatusFound)
}

// manualFile serves one file from the first archive that contains it. Pages
// reference their images and other pages relatively, so the URL path mirrors
// the archive's html/ tree.
func (s *storefront) manualFile(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/manual/")
	slash := strings.Index(rest, "/")
	if slash != 16 {
		// Manual pages load ../../../../js/* from the shop's common JS folder.
		// Serve the archived helpers; an optional missing index.js gets an empty
		// ES3 file instead of a noisy 404.
		rel := path.Clean(rest)
		if rel == "images/spacer.png" { // Nintendo's guides use it to keep space free
			file := filepath.Join(nathanSiteRoot, "oss", "oss", "common", "images", "spacer.gif")
			if _, err := os.Stat(file); err == nil {
				w.Header().Set("Content-Type", "image/gif")
				w.Header().Set("Cache-Control", "public, max-age=86400")
				http.ServeFile(w, r, file)
				return
			}
		}
		if strings.HasPrefix(rel, "js/") && !strings.Contains(rel, "..") {
			name := path.Base(rel)
			if name != "" && name != "." && name != "/" {
				file := filepath.Join(nathanSiteRoot, "oss", "oss", "common", "js", name)
				if info, err := os.Stat(file); err == nil && !info.IsDir() {
					w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
					w.Header().Set("Cache-Control", "no-cache")
					http.ServeFile(w, r, file)
					return
				}
				w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
				w.Header().Set("Cache-Control", "no-cache")
				w.Write([]byte("/* archived manual helper unavailable */\n"))
				return
			}
		}
		http.NotFound(w, r)
		return
	}
	id := strings.ToUpper(rest[:slash])
	if !validTitleID(id) {
		http.NotFound(w, r)
		return
	}
	rel := path.Clean(rest[slash+1:])
	if strings.HasPrefix(rel, "..") || strings.Contains(rel, "\\") {
		http.NotFound(w, r)
		return
	}
	dir := filepath.Join(nathanSiteRoot, "oss", "ccs", id)
	files, err := os.ReadDir(dir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	for _, file := range files {
		if file.IsDir() || !strings.HasPrefix(file.Name(), "FFFD") {
			continue
		}
		zipPath := filepath.Join(dir, file.Name())
		zr, err := manualZip(zipPath)
		if err != nil {
			continue
		}
		for _, f := range zr.File {
			name := f.Name
			if !strings.EqualFold(name, "html/"+rel) {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				continue
			}
			data := new(bytes.Buffer)
			_, _ = data.ReadFrom(rc)
			rc.Close()
			body := data.Bytes()
			if strings.HasSuffix(strings.ToLower(rel), ".html") || strings.HasSuffix(strings.ToLower(rel), ".htm") {
				// Manuals call the shop's native helpers for their Back button.
				// The browser viewer supplies small ES3 stand-ins.
				helper := []byte(`<script type="text/javascript">var shop=null;function wiiCloseManual(){history.back();}function wiiFocusSound(){}function wiiSelectSound(){}function wiiCancelSound(){}function trace(){}var snd={playSE:function(){},playBGM:function(){}};</script>`)
				if isShopManual(id) && isWiiClient(r) {
					// Inside the Shop Channel the guide's scripts reach the
					// real shop and sound objects; it only lacks showBack.
					helper = []byte(shopManualHelper)
				} else if isShopManual(id) {
					helper = append(helper, []byte(shopManualHelper)...)
				}
				if publicPreview(r) && !isWiiClient(r) {
					// The guides name the console's own font; a PC gets the
					// shop's copy instead of its default serif.
					helper = append(helper, []byte(`<style type="text/css">@font-face{font-family:'Wii NTLG PGothic Regular';src:url(/oss/serv/font2.ttf)}@font-face{font-family:'PW-RodinNTLG TT M';src:url(/oss/serv/font2.ttf)}</style>`)...)
				}
				if i := bytes.LastIndex(bytes.ToLower(body), []byte("</body>")); i >= 0 {
					body = append(append(append([]byte{}, body[:i]...), helper...), body[i:]...)
				} else {
					body = append(body, helper...)
				}
			}
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Content-Type", manualContentType(rel))
			http.ServeContent(w, r, path.Base(rel), time.Time{}, bytes.NewReader(body))
			return
		}
	}
	http.NotFound(w, r)
}

func manualContentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".gif":
		return "image/gif"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".css":
		return "text/css"
	case ".js":
		return "application/javascript"
	case ".swf":
		return "application/x-shockwave-flash"
	case ".txt":
		return "text/plain; charset=utf-8"
	}
	return "application/octet-stream"
}
