package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreviewPages(t *testing.T) {
	h := previewPages(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("page")) }))
	const wii = "Opera/9.30 (Nintendo Wii; U; ; 2077-4; Wii Shop Channel/21.0(A); en)"
	for _, tc := range []struct {
		method, path, ua string
		want             int
	}{
		{"GET", "/oss/serv/P_07.html", "Mozilla/5.0", 303},
		{"POST", "/oss/serv/P_08.jsp", "Mozilla/5.0", 303},
		{"GET", "/oss/serv//P_07.jsp", "Mozilla/5.0", 303},
		{"GET", "/oss/serv/P_07.html", wii, 200},
		{"GET", "/oss/serv/B_05.html", "Mozilla/5.0", 200},
		{"GET", "/points", "Mozilla/5.0", 200},
	} {
		r := httptest.NewRequest(tc.method, "http://shop.shroombrew.org"+tc.path, nil)
		r.Header.Set("User-Agent", tc.ua)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s %s %.12s: %d, want %d", tc.method, tc.path, tc.ua, w.Code, tc.want)
		}
	}
}

// On the public site the shop's scripts are the consoles' own, not the
// reference's altered copies; on the consoles' address nothing changes.
func TestPreviewUsesConsoleFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "oss", "oss", "common", "js")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{filepath.Join(dir, "oss.js"): "reference", filepath.Join(root, "index.html"): "<body></body>"} {
		if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := referenceSiteHandler(root, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("console")) }))
	get := func(u string) string {
		r := httptest.NewRequest("GET", u, nil)
		r.Header.Set("User-Agent", "Mozilla/5.0")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Body.String()
	}
	if got := get("https://shop.shroombrew.org/oss/oss/common/js//oss.js"); got != "console" {
		t.Fatalf("preview script: %q", got)
	}
	if got := get("https://oss-auth.wiirw.bot.nu/oss/oss/common/js//oss.js"); got != "reference" {
		t.Fatalf("console host script: %q", got)
	}
	if !strings.Contains(get("https://shop.shroombrew.org/"), "content_finished_loading") {
		t.Fatal("preview frame script missing")
	}
	// Browsers get the same frame on both addresses; a console never gets one.
	if got := get("https://oss-auth.wiirw.bot.nu/"); got != get("https://shop.shroombrew.org/") {
		t.Fatalf("console host frame differs: %q", got)
	}
}

func TestForgetOldCopiesOnce(t *testing.T) {
	h := publicSiteFresh(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("x"))
	}))
	for _, tc := range []struct {
		host   string
		cookie bool
		want   bool
	}{{"shop.shroombrew.org", false, true}, {"shop.shroombrew.org", true, false}, {"oss-auth.wiirw.bot.nu", false, false}} {
		r := httptest.NewRequest("GET", "http://"+tc.host+"/", nil)
		if tc.cookie {
			r.AddCookie(&http.Cookie{Name: freshCookie, Value: "1"})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if got := w.Header().Get("Clear-Site-Data") != ""; got != tc.want {
			t.Errorf("%s cookie=%v: cleared %v, want %v", tc.host, tc.cookie, got, tc.want)
		}
	}
}

// The consoles' address must stay as it is whatever the preview does.
func TestPreviewLeavesConsoleHostAlone(t *testing.T) {
	r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu/oss/serv/P_07.html", nil)
	r.Header.Set("User-Agent", "Mozilla/5.0")
	w := httptest.NewRecorder()
	previewPages(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("page")) })).ServeHTTP(w, r)
	if w.Code != 200 || publicPreview(r) {
		t.Fatalf("preview reached the console host: %d", w.Code)
	}
	compat, err := shopFiles.ReadFile("shop/compat.js")
	if err != nil || strings.Contains(string(compat), "shroomPreviewEC") {
		t.Fatal("preview code belongs in shop/preview.js, not compat.js")
	}
}
