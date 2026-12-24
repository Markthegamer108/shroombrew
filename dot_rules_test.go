package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The authentic shop pages from the oss-auth dump draw 75-dot rules
// (75 x 8px = 600px), except line01 on pages with Top/Help, which is the
// 59-dot + 19&nbsp; + 2-dot gap row, and they include a hidden upperLineLong
// row. CSS geometry is left:4px with width 473px/600px, and .dot has no
// nowrap/!important override. Pages that deliberately have no rules keep none.
func TestAuthenticDotRulesAndCSS(t *testing.T) {
	wantGap := strings.Repeat("･", 59) + strings.Repeat("&nbsp;", 19) + strings.Repeat("･", 2)
	if len([]rune(shellDots)) != 75 || strings.Trim(shellDots, "･") != "" {
		t.Fatalf("shellDots must be exactly 75 U+FF65 dots, got %d runes", len([]rune(shellDots)))
	}
	if shellDotsGap != wantGap {
		t.Fatalf("shellDotsGap must be 59 dots + 19 &nbsp; + 2 dots, got %d dots and %d nbsp",
			strings.Count(shellDotsGap, "･"), strings.Count(shellDotsGap, "&nbsp;"))
	}

	rowRe := regexp.MustCompile(`(?s)<div\b[^>]*\bid="(line01|line02|upperLineLong|line03)"[^>]*>(.*?)</div>`)
	cssRe := regexp.MustCompile(`(?s)\.dot\s*\{[^}]*\}`)
	ruleRe := regexp.MustCompile(`(?s)#(line01|line02|upperLineLong)\s*\{[^}]*\}`)

	checkRows := func(name, s string) {
		topHelp := dotTopHelpRe.MatchString(s)
		counts := map[string]int{}
		for _, m := range rowRe.FindAllStringSubmatch(s, -1) {
			id, content := m[1], m[2]
			counts[id]++
			want := shellDots
			if id == "line01" && topHelp {
				want = shellDotsGap
			}
			if content != want {
				t.Errorf("%s: dot row %s has %d dots and %d nbsp, want authentic %q",
					name, id, strings.Count(content, "･"), strings.Count(content, "&nbsp;"), want)
			}
		}
		if counts["line01"] != 1 || counts["line02"] != 1 {
			t.Errorf("%s: want exactly one line01 and one line02, got %v", name, counts)
		}
		if topHelp && counts["upperLineLong"] != 1 {
			t.Errorf("%s: top/help page must have one hidden upperLineLong, got %v", name, counts)
		}
		if !topHelp && counts["upperLineLong"] != 0 {
			t.Errorf("%s: page without top/help must not have upperLineLong, got %v", name, counts)
		}
		wantLine03 := 0
		if name == "wii-site/oss/serv/S_01.html" || name == "rendered S_01.html" {
			wantLine03 = 1
		}
		if counts["line03"] != wantLine03 {
			t.Errorf("%s: want %d line03 row(s), got %v", name, wantLine03, counts)
		}
	}

	noRules := map[string]bool{
		"wii-site/oss/serv/B_13.html": true, "wii-site/oss/serv/W_01.html": true,
		"wii-site/oss/serv/S_16_1.html": true, "wii-site/oss/serv/S_16_2.html": true,
		"wii-site/oss/serv/S_16_3.html": true, "wii-site/oss/serv/S_16_4.html": true,
		"wii-site/oss/serv/S_16_5.html": true,
	}
	chromeOnly := map[string]bool{
		"shop/archive/P_04.html": true, "shop/archive/P_06.html": true,
		"shop/archive/P_07.html": true, "shop/archive/P_08.html": true,
		"shop/archive/P_12.html": true, "shop/archive/P_15.html": true,
	}

	for _, root := range []string{"wii-site/oss/serv", "shop/archive"} {
		files, err := filepath.Glob(filepath.Join(root, "*.html"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			slash := filepath.ToSlash(f)
			s := string(data)
			if noRules[slash] {
				if rows := rowRe.FindAllStringSubmatch(s, -1); len(rows) != 0 {
					t.Errorf("%s: expected no dotted rules, got %d", slash, len(rows))
				}
				continue
			}
			if chromeOnly[slash] {
				if rows := rowRe.FindAllStringSubmatch(s, -1); len(rows) != 0 {
					t.Errorf("%s: chrome template page should get rows from chrome.html, not itself", slash)
				}
				if !strings.Contains(s, `{{template "chromeTop" .}}`) || !strings.Contains(s, `{{template "chromeBody" .}}`) {
					t.Errorf("%s: expected chromeTop/chromeBody templates", slash)
				}
				continue
			}
			checkRows(slash, s)
		}
	}

	// The archived checkout pages are templates; verify the rendered output,
	// including chrome.html's contribution to P_04/P_06/P_07/P_08/P_12/P_15.
	for _, name := range []string{"B_08", "B_09", "B_10", "P_01", "P_02", "P_04", "P_06", "P_07", "P_08", "P_12", "P_15"} {
		var b bytes.Buffer
		if err := archivedShopTemplates.ExecuteTemplate(&b, name+".html", archivedCheckoutData{
			T: map[string]string{}, D: map[string]string{},
		}); err != nil {
			t.Fatalf("render %s.html: %v", name, err)
		}
		checkRows("rendered "+name+".html", b.String())
	}

	// CSS geometry: shared stylesheets and the Wii index inline rules.
	for _, p := range []string{
		"wii-site/oss/oss/common/css/oss.css",
		"reference-site/oss/oss/common/css/oss.css",
		"shop/archive/assets/css/oss.css",
		"wii-site/oss/serv/index.html",
	} {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Skipf("%s not present in this checkout: %v", p, err)
			continue
		}
		s := string(data)
		for _, m := range cssRe.FindAllString(s, -1) {
			if !strings.Contains(m, `font-family: "Wii NTLG PGothic JPN Regular";`) ||
				!strings.Contains(m, "font-size: 16px;") || !strings.Contains(m, "color: #8C8C8C;") {
				t.Errorf("%s: .dot is not the authentic Wii font/size/color: %q", p, m)
			}
			if strings.Contains(m, "white-space") || strings.Contains(m, "!important") {
				t.Errorf("%s: .dot still has non-authentic nowrap/!important: %q", p, m)
			}
		}
		wantGeometry := map[string][]string{
			"line01":        {"left:4px;", "top:59px;", "width:473px;"},
			"line02":        {"left:4px;", "top:363px;", "width:600px;"},
			"upperLineLong": {"left:4px;", "top:59px;", "width:600px;"},
		}
		seen := map[string]bool{}
		for _, m := range ruleRe.FindAllStringSubmatch(s, -1) {
			seen[m[1]] = true
			flat := strings.NewReplacer("\t", "", "\n", "", "\r", "", " ", "").Replace(m[0])
			for _, prop := range wantGeometry[m[1]] {
				if !strings.Contains(flat, prop) {
					t.Errorf("%s: #%s lacks %s: %q", p, m[1], prop, m[0])
				}
			}
		}
		for id := range wantGeometry {
			if !seen[id] {
				t.Errorf("%s: missing #%s rule", p, id)
			}
		}
	}

	// S_01 has the authentic hidden #line03 rule and row.
	if data, err := os.ReadFile("wii-site/oss/serv/S_01.html"); err == nil {
		s := string(data)
		m := regexp.MustCompile(`(?s)#line03\s*\{[^}]*\}`).FindString(s)
		flat := strings.NewReplacer("\t", "", "\n", "", "\r", "", " ", "").Replace(m)
		for _, prop := range []string{"left:4px;", "top:217px;", "width:600px;", "display:none;"} {
			if !strings.Contains(flat, prop) {
				t.Errorf("S_01.html: #line03 lacks %s: %q", prop, m)
			}
		}
	}

	normal := shopShell("T", `<div class="panel"><p>x</p></div>`)
	for _, want := range []string{
		`<div class="dot" id="line01">` + shellDotsGap + `</div>`,
		`<div class="dot" id="line02">` + shellDots + `</div>`,
		`<div class="dot" id="upperLineLong" style="display:none">` + shellDots + `</div>`,
		`#line01{position:absolute;left:4px;top:59px;width:473px;`,
		`#line02{position:absolute;left:4px;top:363px;width:600px;`,
		`#upperLineLong{position:absolute;left:4px;top:59px;width:600px;`,
		`.dot{font-family:'Wii NTLG PGothic JPN Regular';font-size:16px;color:#8C8C8C}`,
	} {
		if !strings.Contains(normal, want) {
			t.Errorf("generated shop shell missing %q", want)
		}
	}
	notice := shopShellOpts("Notice", `<div class="panel"><p>x</p></div>`, false)
	if strings.Contains(notice, `id="upperLineLong"`) {
		t.Error("startup notice must not render upperLineLong, matching L_03")
	}
	for _, want := range []string{
		`<div class="dot" id="line01">` + shellDots + `</div>`,
		`<div class="dot" id="line02">` + shellDots + `</div>`,
	} {
		if !strings.Contains(notice, want) {
			t.Errorf("startup notice missing %q", want)
		}
	}
}

// normalizeDotRows must produce the authentic per-row contents: gap line01 on
// top/help pages, 75-dot line01 elsewhere, 75-dot line02/upperLineLong/line03,
// and drop duplicate rows while preserving each row's opening tag.
func TestNormalizeDotRowsAuthenticLayout(t *testing.T) {
	topHelpSrc := `<html><body><div id="top"></div>` +
		`<div class="dot" id="line01">` + strings.Repeat("･", 62) + strings.Repeat("&nbsp;", 19) + `･･･</div>` +
		`<div class="dot" id="line02">` + strings.Repeat("･", 75) + `</div>` +
		`<div class="dot" id="line01">` + strings.Repeat("･", 75) + `</div>` +
		`<div class="dot" id="upperLineLong" style="display:none">` + strings.Repeat("･", 61) + `</div>` +
		`<div class="dot" id="line03">` + strings.Repeat("･", 60) + `</div></body></html>`
	got := normalizeDotRows(topHelpSrc)
	if strings.Count(got, `id="line01"`) != 1 || strings.Count(got, `id="line02"`) != 1 ||
		strings.Count(got, `id="upperLineLong"`) != 1 || strings.Count(got, `id="line03"`) != 1 {
		t.Errorf("normalizeDotRows must keep exactly one row per id: %s", got)
	}
	for _, want := range []string{
		`<div class="dot" id="line01">` + shellDotsGap + `</div>`,
		`<div class="dot" id="line02">` + shellDots + `</div>`,
		`<div class="dot" id="upperLineLong" style="display:none">` + shellDots + `</div>`,
		`<div class="dot" id="line03">` + shellDots + `</div>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("normalizeDotRows top/help page missing %q", want)
		}
	}
	if n := strings.Count(got, "&nbsp;"); n != 19 {
		t.Errorf("normalizeDotRows top/help page has %d nbsp, want 19", n)
	}
	if n := strings.Count(got, "･"); n != 61+75*3 {
		t.Errorf("normalizeDotRows top/help page has %d dots, want %d", n, 61+75*3)
	}

	noTopSrc := `<html><body><div class="dot" id="line01">` + strings.Repeat("･", 61) + strings.Repeat("&nbsp;", 19) + `･･</div>` +
		`<div class="dot" id="line02">` + strings.Repeat("･", 75) + `</div></body></html>`
	got = normalizeDotRows(noTopSrc)
	if !strings.Contains(got, `<div class="dot" id="line01">`+shellDots+`</div>`) {
		t.Errorf("normalizeDotRows page without top/help must have 75-dot line01: %s", got)
	}
	if strings.Contains(got, "&nbsp;") {
		t.Error("normalizeDotRows left &nbsp; filler on a page without top/help")
	}
	if n := strings.Count(got, "･"); n != 75*2 {
		t.Errorf("normalizeDotRows no-top/help page has %d dots, want %d", n, 75*2)
	}
}

// The classic site on the server serves the captured pages through
// classicSiteHandler, which normalizes rows and injects missing ones at
// request time. Exercise that path with a temporary site tree: top/help pages
// get the gap line01 and hidden upperLineLong, no-top/help pages get 75-dot
// line01, duplicates are removed, M_01 gets rules, and the deliberately bare
// pages keep none.
func TestClassicSiteServesAuthenticDotRules(t *testing.T) {
	oldRoot := nathanSiteRoot
	root := t.TempDir()
	nathanSiteRoot = root
	t.Cleanup(func() { nathanSiteRoot = oldRoot })
	pageDir := filepath.Join(root, "oss", "serv")
	if err := os.MkdirAll(pageDir, 0o755); err != nil {
		t.Fatal(err)
	}
	short := strings.Repeat("･", 61) + strings.Repeat("&nbsp;", 19) + "･･"
	shortRow := func(id string) string {
		return `<div class="dot" id="` + id + `">` + short + `</div>`
	}
	pages := map[string]string{
		"B_04.html": `<html><head></head><body><div id="top"></div><div id="help"></div>` +
			shortRow("line01") + shortRow("line02") +
			`<div class="dot" id="upperLineLong" style="display:none">` + short + `</div>` +
			shortRow("line02") + shortRow("line01") + `</body></html>`,
		"B_10.html":   `<html><head></head><body>` + shortRow("line02") + shortRow("line01") + `</body></html>`,
		"M_01.html":   `<html><head><title>M_01.title</title></head><body><div id="goodsfree2"></div></body></html>`,
		"B_13.html":   `<html><head></head><body><div>Health warning</div></body></html>`,
		"S_16_1.html": `<html><head></head><body><div>Settings frame</div></body></html>`,
	}
	for name, html := range pages {
		if err := os.WriteFile(filepath.Join(pageDir, name), []byte(html), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := testShop(t)
	h := s.classicSiteHandler(http.NotFoundHandler())
	fetch := func(path string) string {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("User-Agent", "Wii Shop Channel/21.0(A)")
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: status %d: %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}

	rowRe := regexp.MustCompile(`(?s)<div\b[^>]*\bid="(line01|line02|upperLineLong|line03)"[^>]*>(.*?)</div>`)
	checkServed := func(name string) {
		body := fetch("/oss/serv/" + name)
		counts := map[string]int{}
		for _, m := range rowRe.FindAllStringSubmatch(body, -1) {
			id, content := m[1], m[2]
			counts[id]++
			want := shellDots
			if id == "line01" && dotTopHelpRe.MatchString(body) {
				want = shellDotsGap
			}
			if content != want {
				t.Errorf("%s served %s row has %d dots and %d nbsp, want %q",
					name, id, strings.Count(content, "･"), strings.Count(content, "&nbsp;"), want)
			}
		}
		want := map[string]int{"line01": 1, "line02": 1}
		if dotTopHelpRe.MatchString(body) {
			want["upperLineLong"] = 1
		}
		if counts["line03"] != 0 {
			want["line03"] = 0
		}
		for id, n := range want {
			if counts[id] != n {
				t.Errorf("%s served: %s count = %d, want %d (all=%v)", name, id, counts[id], n, counts)
			}
		}
		for id, n := range counts {
			if _, ok := want[id]; !ok && n != 0 {
				t.Errorf("%s served: unexpected %s rows: %v", name, id, counts)
			}
		}
	}
	for _, name := range []string{"B_04.html", "B_10.html", "M_01.html"} {
		checkServed(name)
	}
	for _, name := range []string{"B_13.html", "S_16_1.html"} {
		body := fetch("/oss/serv/" + name)
		if rows := rowRe.FindAllStringSubmatch(body, -1); len(rows) != 0 {
			t.Errorf("%s served: expected no dotted rules, got %d", name, len(rows))
		}
	}
}
