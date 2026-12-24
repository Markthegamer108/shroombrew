package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBrowsersGetTheirOwnFiles(t *testing.T) {
	before := browserSiteRoot
	browserSiteRoot = t.TempDir()
	t.Cleanup(func() { browserSiteRoot = before })
	for _, name := range []string{"oss/serv/W_03.html", "oss/serv/B_18.html", "oss/oss/common/js/oss.js"} {
		file := filepath.Join(browserSiteRoot, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const pc, wii = "Mozilla/5.0", "Opera/9.30 (Nintendo Wii; U; ; 2077-4; Wii Shop Channel/21.0(A); en)"
	for _, c := range []struct {
		ua, url, file string
		own           bool
	}{
		{pc, "/oss/serv/W_03.html", "/oss/serv/W_03.html", true},
		{wii, "/oss/serv/W_03.html", "/oss/serv/W_03.html", false},
		{wii, "/oss/oss/common/js/oss.js", "/oss/oss/common/js/oss.js", false},
		{pc, "/oss/oss/common/js/oss.js", "/oss/oss/common/js/oss.js", true},
		{pc, "/oss/oss/common/js/oss.js?now=1", "/oss/oss/common/js/oss.js", false},
		{pc, "/oss/serv/B_18.html", "/oss/serv/B_18.html", false},
		{pc, "/oss/serv/W_99.html", "/oss/serv/W_99.html", false},
		{pc, "/oss/serv", "/oss/serv", false},
	} {
		r := httptest.NewRequest("GET", c.url, nil)
		r.Header.Set("User-Agent", c.ua)
		if got := browserSiteFile(r, c.file) != ""; got != c.own {
			t.Errorf("%s as %.12s: own file %v, want %v", c.url, c.ua, got, c.own)
		}
	}
	page := browserPage(`<title>x</title><script src="/oss/oss/common/js//oss.js"></script>`, "/oss/serv/B_18.html")
	if !strings.Contains(page, `js//oss.js?now=1"`) || strings.Count(page, "font2.ttf") != 1 {
		t.Error(page)
	}
}
