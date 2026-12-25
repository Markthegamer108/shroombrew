package main

// What a console downloads per page. Opera 9.30 has a small memory cache, no
// disk cache and one slow connection, and every page used to fetch the
// effects script (91 KB) and the bridge script (21 KB) again and to ask, one
// after another, whether nine more had changed (it asks even for files it may
// keep, once a session has gone on for a while). For console requests this
// handler
//   - names the shop's scripts by their content (?v=), so the browser keeps
//     them for the whole session without asking again,
//   - joins Nintendo's seven scripts, which every page loads in the same order
//     and which share no names, into one file,
//   - writes the two one-line scripts at a page's end into the page,
//   - sends the shop's own two big scripts without comments and spacing
//     (shop/min, made by tools/minify.sh),
//   - compresses pages, scripts, styles and the special-day music.
// Browsers and downloads pass through untouched.

import (
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	wiifxPath     = "/shroombrew-wiifx.js"
	wiiKeepScript = "private, max-age=31536000" // private: Cloudflare must not hand it to browsers
	wiiKeepImage  = "private, max-age=86400"
	wiiOssPath    = "/shroombrew-oss.js" // the seven scripts of wiiOssScripts in one
)

var (
	wiiOssScripts = []string{"ec", "error", "buttons", "images", "sound", "shop", "oss"}
	wiiOssRunRe   = regexp.MustCompile(func() string {
		out := `(?i)`
		for i, name := range wiiOssScripts {
			if i > 0 {
				out += `\s*`
			}
			out += `<script[^>]*\ssrc=["']/oss/oss/common/js/+` + name + `\.js["'][^>]*>\s*</script>`
		}
		return out
	}())
	wiiTinyRe = regexp.MustCompile(`<script[^>]*\ssrc="(/shroombrew-(?:navigation|balance)\.js)"[^>]*></script>`)
	// scripts and styles that are the same on every page
	wiiSharedRe = regexp.MustCompile(`^(/oss/oss/common/js/+[A-Za-z0-9_.-]+\.js|/oss/oss/common/css/+[A-Za-z0-9_.-]+\.css|/shroombrew-(oss|compat|wiifx|navigation|detail|catalog|browse|welcome|popular)\.js)$`)
	wiiRefRe    = regexp.MustCompile(`((?:src|href)=["'])(/[^"'?#]+\.(?:js|css))(?:\?v=[0-9a-f]*)?(["'])`)
	wiifxRefRe  = regexp.MustCompile(`/shroombrew-wiifx\.js(\\?["'])`)
)

func wiiDelivery(next http.Handler) http.Handler {
	d := &wiiDeliverer{next: next}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Two registration pages are asked for with POST.
		page := r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/oss/serv/") && strings.HasSuffix(r.URL.Path, ".html")
		if r.Method != http.MethodGet && !page || !isWiiClient(r) || r.Header.Get("SOAPAction") != "" || r.Header.Get("Range") != "" {
			next.ServeHTTP(w, r)
			return
		}
		d.serve(w, r)
	})
}

type wiiDeliverer struct {
	next   http.Handler
	mu     sync.Mutex
	shared map[string]wiiShared // host + path (+ the tester's address)
	packed map[string][]byte    // tag -> gzip of a shared script
}

type wiiShared struct {
	tag  string
	made time.Time
}

func (d *wiiDeliverer) serve(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == wiiOssPath {
		body := d.oss(r)
		if body == nil {
			http.Error(w, "Script unavailable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		d.send(w, r, body)
		return
	}
	switch strings.ToLower(path.Ext(r.URL.Path)) {
	case ".js", ".css", ".html", ".jsp", "":
		// The answer changes below, so its tag is checked here, not inside.
		inner := r.Clone(r.Context())
		inner.Header.Del("If-None-Match")
		inner.Header.Del("If-Modified-Since")
		c := &wiiCapture{ResponseWriter: w}
		d.next.ServeHTTP(c, inner)
		c.finish(func(body []byte) { d.send(w, r, body) })
	default:
		d.next.ServeHTTP(&wiiImages{ResponseWriter: w}, r)
	}
}

// send writes a page, script, style or music piece that was held back.
func (d *wiiDeliverer) send(w http.ResponseWriter, r *http.Request, body []byte) {
	h := w.Header()
	html := strings.HasPrefix(h.Get("Content-Type"), "text/html")
	shared := wiiSharedRe.MatchString(r.URL.Path)
	body = d.prepare(w, r, body, html)
	tag := wiiTag(body)
	store := !strings.Contains(h.Get("Cache-Control"), "no-store")
	if shared && r.URL.Query().Get("v") == tag {
		h.Set("Cache-Control", wiiKeepScript)
		h.Del("Pragma")
	}
	h.Del("Content-Length")
	h.Del("Accept-Ranges")
	h.Del("Last-Modified") // the tag alone decides
	h.Del("ETag")
	if store {
		h.Set("ETag", `"`+tag+`"`)
		if r.Header.Get("If-None-Match") == `"`+tag+`"` {
			h.Del("Content-Type")
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	if len(body) > 400 && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		h.Add("Vary", "Accept-Encoding")
		body = d.pack(tag, body, shared, r.URL.Path == "/shroombrew-bgm")
	}
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}

// prepare is the text a console gets: small scripts, versioned addresses.
func (d *wiiDeliverer) prepare(w http.ResponseWriter, r *http.Request, body []byte, html bool) []byte {
	if r.URL.Path == wiifxPath || r.URL.Path == "/shroombrew-compat.js" {
		body = smallScript(body)
	}
	if !html && r.URL.Path != "/shroombrew-compat.js" {
		return body
	}
	if html {
		if wiiOssRunRe.Match(body) && d.version(r, wiiOssPath) != "" {
			body = wiiOssRunRe.ReplaceAllLiteral(body, []byte(`<script type="text/javascript" src="`+wiiOssPath+`"></script>`))
		}
		body = d.inlineTiny(w, r, body)
		body = wiiRefRe.ReplaceAllFunc(body, func(ref []byte) []byte {
			m := wiiRefRe.FindSubmatch(ref)
			p := string(m[2])
			if !wiiSharedRe.MatchString(p) {
				return ref
			}
			tag := d.version(r, p)
			if tag == "" {
				return ref
			}
			return []byte(string(m[1]) + p + "?v=" + tag + string(m[3]))
		})
	}
	if wiifxRefRe.Match(body) { // written by compat.js and native_v2.go
		if tag := d.version(r, wiifxPath); tag != "" {
			body = wiifxRefRe.ReplaceAll(body, []byte(wiifxPath+"?v="+tag+"$1"))
		}
	}
	return body
}

// version is the tag of a shared script as this console would get it now. It
// is asked again every half minute, so a changed file is noticed.
func (d *wiiDeliverer) version(r *http.Request, p string) string {
	key := r.Host + " " + p
	if ip := clientIP(r); wiifxTester(ip) {
		key += " " + ip
	}
	d.mu.Lock()
	known, ok := d.shared[key]
	d.mu.Unlock()
	if ok && time.Since(known.made) < 30*time.Second {
		return known.tag
	}
	tag := ""
	if p == wiiOssPath {
		if body := d.oss(r); body != nil {
			tag = wiiTag(body)
		}
	} else if body, _ := d.fetch(r, p); body != nil {
		inner := r.Clone(r.Context())
		inner.URL = &url.URL{Path: p}
		tag = wiiTag(d.prepare(nil, inner, body, false))
	}
	d.mu.Lock()
	if d.shared == nil || len(d.shared) > 500 {
		d.shared = map[string]wiiShared{}
	}
	d.shared[key] = wiiShared{tag, time.Now()}
	d.mu.Unlock()
	return tag
}

// fetch is a script's text as this console would get it, and the answer's
// headers; nil if there is none.
func (d *wiiDeliverer) fetch(r *http.Request, p string) ([]byte, http.Header) {
	inner := r.Clone(r.Context())
	inner.Method = http.MethodGet
	inner.Body = http.NoBody
	inner.ContentLength = 0
	inner.Form, inner.PostForm = nil, nil
	inner.URL = &url.URL{Path: p}
	inner.RequestURI = p
	for _, h := range []string{"If-None-Match", "If-Modified-Since", "Referer", "Content-Type", "Content-Length"} {
		inner.Header.Del(h)
	}
	none := &wiiNowhere{h: http.Header{}}
	c := &wiiCapture{ResponseWriter: none}
	d.next.ServeHTTP(c, inner)
	var body []byte
	c.finish(func(b []byte) { body = b })
	return body, none.h
}

// oss joins Nintendo's scripts in the order the pages load them.
func (d *wiiDeliverer) oss(r *http.Request) []byte {
	var out []byte
	for _, name := range wiiOssScripts {
		body, _ := d.fetch(r, "/oss/oss/common/js/"+name+".js")
		if body == nil {
			return nil
		}
		out = append(append(out, body...), "\n;\n"...)
	}
	return out
}

// inlineTiny writes the scripts that are shorter than a request for them into
// the page. The balance needs to know the console: until it has reported
// itself this launch (compat.js sets shroombrew_reg), the page asks later.
func (d *wiiDeliverer) inlineTiny(w http.ResponseWriter, r *http.Request, body []byte) []byte {
	return wiiTinyRe.ReplaceAllFunc(body, func(tag []byte) []byte {
		p := string(wiiTinyRe.FindSubmatch(tag)[1])
		if p == "/shroombrew-balance.js" {
			wallet, err := r.Cookie("shroombrew_wallet")
			if err != nil || !validWalletID(wallet.Value) {
				return tag
			}
			if reg, err := r.Cookie("shroombrew_reg"); err != nil || reg.Value != "1" {
				return tag
			}
		}
		text, h := d.fetch(r, p)
		if len(text) == 0 || len(text) > 600 || bytes.Contains(text, []byte("</")) {
			return tag
		}
		if w != nil && w.Header().Get("Set-Cookie") == "" { // the wallet cookie's renewal
			for _, c := range h.Values("Set-Cookie") {
				w.Header().Add("Set-Cookie", c)
			}
		}
		return append(append([]byte(`<script type="text/javascript">`), text...), "</script>"...)
	})
}

func (d *wiiDeliverer) pack(tag string, body []byte, keep, quick bool) []byte {
	if keep {
		d.mu.Lock()
		z := d.packed[tag]
		d.mu.Unlock()
		if z != nil {
			return z
		}
	}
	level := 6
	if keep {
		level = gzip.BestCompression
	} else if quick {
		level = gzip.BestSpeed
	}
	var out bytes.Buffer
	z, _ := gzip.NewWriterLevel(&out, level)
	z.Write(body)
	z.Close()
	if keep {
		d.mu.Lock()
		if d.packed == nil || len(d.packed) > 100 {
			d.packed = map[string][]byte{}
		}
		d.packed[tag] = out.Bytes()
		d.mu.Unlock()
	}
	return out.Bytes()
}

func wiiTag(body []byte) string {
	sum := sha1.Sum(body)
	return hex.EncodeToString(sum[:5])
}

// smallScript swaps one of the shop's own scripts for its small copy in
// shop/min, as long as that was made from exactly this text.
func smallScript(body []byte) []byte {
	smallOnce.Do(func() {
		small = map[string][]byte{}
		files, _ := shopFiles.ReadDir("shop/min")
		for _, f := range files {
			data, _ := shopFiles.ReadFile("shop/min/" + f.Name())
			// first line: "// from <sha1 of the full script>"
			line, rest, ok := bytes.Cut(data, []byte("\n"))
			if from, is := bytes.CutPrefix(line, []byte("// from ")); ok && is {
				small[string(from)] = rest
			}
		}
	})
	sum := sha1.Sum(body)
	if s, ok := small[hex.EncodeToString(sum[:])]; ok {
		return s
	}
	return body
}

var (
	smallOnce sync.Once
	small     map[string][]byte
)

// wiiCapture holds back pages, scripts, styles and music pieces; anything
// else (redirects, errors, downloads) goes out as it comes.
type wiiCapture struct {
	http.ResponseWriter
	decided, hold bool
	body          bytes.Buffer
}

func (c *wiiCapture) WriteHeader(code int) {
	if c.decided {
		return
	}
	c.decided = true
	h := c.Header()
	switch strings.TrimSpace(strings.Split(h.Get("Content-Type"), ";")[0]) {
	case "text/html", "application/javascript", "text/javascript", "text/css", "text/plain":
		c.hold = code == http.StatusOK && h.Get("Content-Encoding") == "" && h.Get("Content-Disposition") == ""
	}
	if !c.hold {
		c.ResponseWriter.WriteHeader(code)
	}
}

func (c *wiiCapture) Write(b []byte) (int, error) {
	if !c.decided {
		if c.Header().Get("Content-Type") == "" {
			c.Header().Set("Content-Type", http.DetectContentType(b))
		}
		c.WriteHeader(http.StatusOK)
	}
	if c.hold {
		return c.body.Write(b)
	}
	return c.ResponseWriter.Write(b)
}

func (c *wiiCapture) Flush() {
	if f, ok := c.ResponseWriter.(http.Flusher); ok && c.decided && !c.hold {
		f.Flush()
	}
}

func (c *wiiCapture) finish(send func([]byte)) {
	if c.hold {
		send(c.body.Bytes())
	}
}

// wiiImages lets a console keep the shop's pictures for the whole session.
type wiiImages struct {
	http.ResponseWriter
	done bool
}

func (i *wiiImages) WriteHeader(code int) {
	if !i.done {
		i.done = true
		h := i.Header()
		if code == http.StatusOK && h.Get("Cache-Control") == "public, max-age=3600" && strings.HasPrefix(h.Get("Content-Type"), "image/") {
			h.Set("Cache-Control", wiiKeepImage)
		}
		// The console follows Pragma first, and would load the start page's
		// pictures again at every turn of the carousel.
		if strings.Contains(h.Get("Cache-Control"), "max-age") && strings.HasPrefix(h.Get("Content-Type"), "image/") {
			h.Del("Pragma")
		}
	}
	i.ResponseWriter.WriteHeader(code)
}

func (i *wiiImages) Write(b []byte) (int, error) {
	if !i.done {
		i.WriteHeader(http.StatusOK)
	}
	return i.ResponseWriter.Write(b)
}

func (i *wiiImages) Flush() {
	if f, ok := i.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (i *wiiImages) Unwrap() http.ResponseWriter { return i.ResponseWriter }

// wiiNowhere takes an answer that is only looked at.
type wiiNowhere struct{ h http.Header }

func (n *wiiNowhere) Header() http.Header         { return n.h }
func (n *wiiNowhere) WriteHeader(int)             {}
func (n *wiiNowhere) Write(b []byte) (int, error) { return len(b), nil }
