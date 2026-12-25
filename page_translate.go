package main

// Nintendo's original shop pages in the console's language. The pages are
// English; the shop's dictionary (shop/pages-i18n.json, made by
// tools/make-pages-i18n.py) translates their texts on the way out, and
// shroombrew-lang.js does the same for texts a page writes later.

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"html"
	"net/http"
	"regexp"
	"strings"
	"time"
)

//go:embed shop/pages-i18n.json
var pageTextsJSON []byte

//go:embed shop/lang.js
var pageLangScript string

type pagePattern struct {
	re   *regexp.Regexp
	with string
}

type pageDict struct {
	Texts    map[string]string `json:"t"`
	Pairs    [][2]string       `json:"p"`
	patterns []pagePattern
	script   []byte
	ref      []byte
}

var pageDicts = loadPageDicts()

func loadPageDicts() map[string]*pageDict {
	m := map[string]*pageDict{}
	checkError(json.Unmarshal(pageTextsJSON, &m))
	for lang, d := range m {
		for _, p := range d.Pairs {
			re := regexp.QuoteMeta(p[0])
			re = strings.ReplaceAll(strings.ReplaceAll(re, `\{n\}`, `(?P<n>[\d,.\-]+)`), `\{m\}`, `(?P<m>[\d,.\-]+)`)
			re = strings.ReplaceAll(re, `\{date\}`, `(?P<mon>[A-Z][a-z]{2}) (?P<d>\d{1,2}), (?P<y>\d{4})`)
			d.patterns = append(d.patterns, pagePattern{regexp.MustCompile("^" + re + "$"), p[1]})
		}
		raw, _ := json.Marshal(map[string]interface{}{"t": d.Texts, "p": d.Pairs})
		d.script = []byte("var shroomLangData=" + string(raw) + ";\n" + pageLangScript)
		d.ref = []byte(`<script type="text/javascript" src="/shroombrew-lang.js?l=` + lang + `&amp;v=` + wiiTag(d.script) + `"></script>`)
	}
	return m
}

var pageMonths = map[string]string{"Jan": "01", "Feb": "02", "Mar": "03", "Apr": "04", "May": "05", "Jun": "06",
	"Jul": "07", "Aug": "08", "Sep": "09", "Oct": "10", "Nov": "11", "Dec": "12"}

// lookup translates one text; ok is false if the dictionary doesn't have it.
func (d *pageDict) lookup(s string) (string, bool) {
	s = strings.ReplaceAll(strings.Join(strings.Fields(s), " "), "\u2019", "'")
	if t, ok := d.Texts[s]; ok {
		return t, true
	}
	if !strings.ContainsAny(s, "0123456789") {
		return d.list(s)
	}
	for _, p := range d.patterns {
		m := p.re.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		t := p.with
		for i, name := range p.re.SubexpNames() {
			switch v := m[i]; name {
			case "":
			case "mon":
				t = strings.ReplaceAll(t, "{m}", pageMonths[v])
			case "d":
				if len(v) == 1 {
					v = "0" + v
				}
				t = strings.ReplaceAll(t, "{d}", v)
			default:
				t = strings.ReplaceAll(t, "{"+name+"}", v)
			}
		}
		return t, true
	}
	return "", false
}

// list translates "Action, Puzzle" (genres) if it knows every part.
func (d *pageDict) list(s string) (string, bool) {
	sep := ", "
	if !strings.Contains(s, sep) {
		if sep = "/"; !strings.Contains(s, sep) || strings.Contains(s, "://") {
			return "", false
		}
	}
	parts := strings.Split(s, sep)
	for i, p := range parts {
		t, ok := d.Texts[strings.TrimSpace(p)]
		if !ok {
			return "", false
		}
		parts[i] = t
	}
	return strings.Join(parts, ", "), true
}

// A script, style or comment as a whole, any other tag, or a text between tags.
var pagePieceRe = regexp.MustCompile(`(?is)<script\b.*?</script\s*>|<style\b.*?</style\s*>|<textarea\b.*?</textarea\s*>|<!--.*?-->|<[^>]*>|[^<]+`)
var pageHeadRe = regexp.MustCompile(`(?i)<head[^>]*>`)

// Nintendo's main menu is built as Wii<script>…</script> Shop Channel (a joke for
// 1 April splits it); other languages need the name in one piece.
var pageSplitNameRe = regexp.MustCompile(`>Wii<script>[^<]*'zer'[^<]*</script> `)

func (d *pageDict) page(body []byte) []byte {
	body = pageSplitNameRe.ReplaceAll(body, []byte(">Wii "))
	out := pagePieceRe.ReplaceAllFunc(body, func(piece []byte) []byte {
		if piece[0] == '<' {
			return piece
		}
		text := string(piece)
		core := strings.TrimSpace(text)
		if core == "" {
			return piece
		}
		t, ok := d.lookup(html.UnescapeString(core))
		if !ok {
			return piece
		}
		i := strings.Index(text, core)
		return []byte(text[:i] + html.EscapeString(t) + text[i+len(core):])
	})
	if at := pageHeadRe.FindIndex(out); at != nil && !bytes.Contains(out, d.ref) {
		out = append(append(append([]byte{}, out[:at[1]]...), d.ref...), out[at[1]:]...)
	}
	return out
}

func translatePages(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/shroombrew-lang.js" {
			d := pageDicts[r.URL.Query().Get("l")]
			if d == nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", "public, max-age=2592000")
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(d.script))
			return
		}
		d := pageDicts[langFor(r)]
		if d == nil || r.Header.Get("SOAPAction") != "" || r.Header.Get("Range") != "" {
			next.ServeHTTP(w, r)
			return
		}
		c := &pageCapture{ResponseWriter: w}
		next.ServeHTTP(c, r)
		if c.hold {
			w.WriteHeader(c.code)
			w.Write(d.page(c.body.Bytes()))
		}
	})
}

// pageCapture holds back web pages and lets everything else through.
type pageCapture struct {
	http.ResponseWriter
	decided, hold bool
	code          int
	body          bytes.Buffer
}

func (c *pageCapture) WriteHeader(code int) {
	if c.decided {
		return
	}
	c.decided, c.code = true, code
	h := c.Header()
	c.hold = strings.HasPrefix(h.Get("Content-Type"), "text/html") && h.Get("Content-Encoding") == "" && code != http.StatusNotModified
	if c.hold {
		h.Del("Content-Length")
		if tag := h.Get("ETag"); tag != "" { // another text than the English page
			h.Set("ETag", strings.TrimSuffix(tag, `"`)+`-l"`)
		}
		return
	}
	c.ResponseWriter.WriteHeader(code)
}

func (c *pageCapture) Write(b []byte) (int, error) {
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

func (c *pageCapture) Flush() {
	if f, ok := c.ResponseWriter.(http.Flusher); ok && c.decided && !c.hold {
		f.Flush()
	}
}
