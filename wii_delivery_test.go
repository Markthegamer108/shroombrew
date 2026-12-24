package main

import (
	"compress/gzip"
	"crypto/sha1"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

const testWiiUA = "Opera/9.30 (Nintendo Wii; U; ; 2077-4; Wii Shop Channel/21.0(A); en)"

func wiiGet(h http.Handler, target string, header ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu"+target, nil)
	r.Header.Set("User-Agent", testWiiUA)
	for i := 0; i+1 < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// shop/min must come from the scripts as they are now; the server falls back
// to the full ones otherwise. Run tools/minify.sh.
func TestSmallScriptsAreCurrent(t *testing.T) {
	compat, _ := shopFiles.ReadFile("shop/compat.js")
	for name, full := range map[string][]byte{"wiifx": wiifxBuiltin(), "compat": compat} {
		data, err := shopFiles.ReadFile("shop/min/" + name + ".js")
		if err != nil {
			t.Fatal(err)
		}
		sum := sha1.Sum(full)
		if !strings.HasPrefix(string(data), "// from "+hex.EncodeToString(sum[:])+"\n") {
			t.Errorf("shop/min/%s.js is out of date: run tools/minify.sh", name)
		}
		if small := smallScript(full); len(small) >= len(full) {
			t.Errorf("%s is sent in full", name)
		}
	}
}

func TestWiiDelivery(t *testing.T) {
	page := `<head><script src="/shroombrew-compat.js?v=0123abcd"></script><link href="/oss/oss/common/css/oss.css"><SCRIPT src='/oss/oss/common/js//oss.js'></SCRIPT><script src="/shroombrew-balance.js"></script></head>`
	oss := "var a=1;"
	h := wiiDelivery(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page.html":
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, page)
		case "/oss/oss/common/js//oss.js":
			w.Header().Set("Content-Type", "application/javascript")
			io.WriteString(w, oss)
		case "/oss/oss/common/css/oss.css":
			w.Header().Set("Content-Type", "text/css")
			io.WriteString(w, strings.Repeat("a{b:c}", 200))
		case "/shroombrew-compat.js":
			data, _ := shopFiles.ReadFile("shop/compat.js")
			w.Header().Set("Content-Type", "application/javascript")
			w.Write(data)
		case "/shroombrew-wiifx.js":
			w.Header().Set("Content-Type", "application/javascript")
			w.Write(wiifxBuiltin())
		case "/x.png":
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "public, max-age=3600")
			io.WriteString(w, "png")
		case "/go":
			http.Redirect(w, r, "/page.html", http.StatusFound)
		case "/private.html":
			w.Header().Set("Content-Type", "text/html")
			w.Header().Set("Cache-Control", "no-store")
			io.WriteString(w, "x")
		default:
			http.NotFound(w, r)
		}
	}))
	w := wiiGet(h, "/page.html")
	body := w.Body.String()
	urls := regexp.MustCompile(`(?:src|href)=["']([^"']*)["']`).FindAllStringSubmatch(body, -1)
	if len(urls) != 4 || strings.Contains(body, "0123abcd") || !strings.Contains(body, `src="/shroombrew-balance.js"`) {
		t.Fatalf("page: %s", body)
	}
	for _, u := range urls[:3] {
		s := wiiGet(h, u[1])
		if s.Code != 200 || s.Header().Get("Cache-Control") != wiiKeepScript {
			t.Errorf("%s: %d, %q", u[1], s.Code, s.Header().Get("Cache-Control"))
		}
	}
	// the bridge script names the effects script the same way
	compat := wiiGet(h, urls[0][1]).Body.String()
	fx := regexp.MustCompile(`/shroombrew-wiifx\.js\?v=[0-9a-f]{10}`).FindString(compat)
	if fx == "" {
		t.Fatal("compat.js loads the effects without a version")
	}
	if s := wiiGet(h, fx, "Accept-Encoding", "gzip"); s.Header().Get("Cache-Control") != wiiKeepScript || s.Header().Get("Content-Encoding") != "gzip" || s.Body.Len() > 20000 {
		t.Errorf("effects: %v, %d bytes", s.Header(), s.Body.Len())
	} else if z, err := gzip.NewReader(s.Body); err != nil {
		t.Error(err)
	} else if full, _ := io.ReadAll(z); !strings.Contains(string(full), "/shroombrew-bgm?t=") {
		t.Error("effects script did not survive packing")
	}
	// an old version is answered with the current script, but not kept
	if s := wiiGet(h, "/oss/oss/common/js//oss.js?v=0000000000"); strings.Contains(s.Header().Get("Cache-Control"), "31536000") || s.Body.String() != oss {
		t.Errorf("old version: %v", s.Header())
	}
	if s := wiiGet(h, "/page.html", "If-None-Match", w.Header().Get("ETag")); s.Code != http.StatusNotModified || s.Body.Len() != 0 {
		t.Errorf("unchanged page: %d", s.Code)
	}
	if s := wiiGet(h, "/x.png"); s.Header().Get("Cache-Control") != wiiKeepImage {
		t.Errorf("picture: %v", s.Header())
	}
	if s := wiiGet(h, "/go"); s.Code != http.StatusFound {
		t.Errorf("redirect: %d", s.Code)
	}
	if s := wiiGet(h, "/private.html"); s.Header().Get("Cache-Control") != "no-store" || s.Header().Get("ETag") != "" {
		t.Errorf("private page: %v", s.Header())
	}
	if s := wiiGet(h, "/nothing.html"); s.Code != http.StatusNotFound {
		t.Errorf("missing page: %d", s.Code)
	}
	// browsers get exactly what they got before
	r := httptest.NewRequest("GET", "https://shop.shroombrew.org/page.html", nil)
	r.Header.Set("User-Agent", "Mozilla/5.0")
	b := httptest.NewRecorder()
	h.ServeHTTP(b, r)
	if b.Body.String() != page {
		t.Error("a browser's page was changed")
	}
}

// The seven original scripts travel as one file, in the pages' order, and the
// one-line scripts are part of the page once the console is known.
func TestWiiDeliveryJoinsScripts(t *testing.T) {
	var tags string
	for _, n := range wiiOssScripts {
		tags += `<SCRIPT language="JavaScript" src='/oss/oss/common/js//` + n + `.js'></SCRIPT>` + "\r\n"
	}
	h := wiiDelivery(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".html") {
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, tags+`<script type="text/javascript" src="/shroombrew-navigation.js"></script><script src="/shroombrew-balance.js"></script>`)
			return
		}
		w.Header().Set("Content-Type", "text/javascript")
		io.WriteString(w, "/*"+strings.TrimSuffix(r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:], ".js")+"*/")
	}))
	page := wiiGet(h, "/oss/serv/x.html").Body.String()
	m := regexp.MustCompile(`^<script type="text/javascript" src="(/shroombrew-oss\.js\?v=[0-9a-f]{10})"></script>\s*<script type="text/javascript">/\*shroombrew-navigation\*/</script><script src="/shroombrew-balance.js"></script>$`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("page: %q", page)
	}
	s := wiiGet(h, m[1])
	if got := strings.Join(regexp.MustCompile(`\w+`).FindAllString(s.Body.String(), -1), " "); got != "ec error buttons images sound shop oss" || s.Header().Get("Cache-Control") != wiiKeepScript {
		t.Errorf("joined script: %q, %v", got, s.Header())
	}
	page = wiiGet(h, "/oss/serv/x.html", "Cookie", "shroombrew_reg=1; shroombrew_wallet="+strings.Repeat("a", 32)).Body.String()
	if !strings.Contains(page, "/*shroombrew-balance*/") {
		t.Errorf("known console's page: %q", page)
	}
}

// The balance on a console's first pages must not hand out a wallet: it would
// race the console's own report and could replace its real one.
func TestBalanceKeepsConsoleWallet(t *testing.T) {
	r := httptest.NewRequest("GET", "/shroombrew-balance.js", nil)
	r.Header.Set("User-Agent", testWiiUA)
	w := httptest.NewRecorder()
	if id, ask := balanceWallet(w, r); id != "" || ask || w.Header().Get("Set-Cookie") != "" {
		t.Errorf("unknown console: %q %v %v", id, ask, w.Header())
	}
	wallet := strings.Repeat("b", 32)
	r.Header.Set("Cookie", "shroombrew_wallet="+wallet)
	if id, ask := balanceWallet(w, r); id != wallet || !ask || w.Header().Get("Set-Cookie") != "" {
		t.Errorf("console before its report: %q %v %v", id, ask, w.Header())
	}
	r.Header.Set("Cookie", "shroombrew_reg=1; shroombrew_wallet="+wallet)
	if id, ask := balanceWallet(w, r); id != wallet || !ask || w.Header().Get("Set-Cookie") == "" {
		t.Errorf("known console: %q %v %v", id, ask, w.Header())
	}
}
