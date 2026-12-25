package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSystemIOSList(t *testing.T) {
	// The system software named by the shop's titles, and IOS58 for homebrew.
	for _, id := range []string{"09", "0d", "11", "15", "1f", "21", "23", "24", "25", "29", "35", "37", "38", "39", "3a", "3b", "3d", "3e"} {
		title, ok := systemIOSTitles["00000001000000"+id]
		if !ok || title.Version == 0 || title.Files["tmd"].Size == 0 || title.Files["cetk"].Size == 0 || len(title.Files) < 4 {
			t.Errorf("system title %s is not complete: %+v", id, title)
		}
	}
}

func TestSystemIOSRoutes(t *testing.T) {
	const id = "00000001000000fe"
	good, sum := "listed", sha256.Sum256([]byte("listed"))
	file := iosFile{Size: int64(len(good)), SHA256: hex.EncodeToString(sum[:])}
	systemIOSTitles[id] = systemIOS{Version: 7, Files: map[string]iosFile{"tmd": file, "cetk": file}}
	defer delete(systemIOSTitles, id)

	fetched := 0
	nintendo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetched++
		if r.URL.Path == "/"+id+"/cetk" {
			w.Write([]byte("change")) // same size, other content
			return
		}
		w.Write([]byte(good))
	}))
	defer nintendo.Close()

	root := t.TempDir()
	store := newSystemIOSStore(root)
	store.source = nintendo.URL
	get := func(name string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		store.ServeHTTP(w, httptest.NewRequest("GET", "/", nil), id, name)
		return w
	}
	for i := 0; i < 2; i++ {
		if w := get("TMD"); w.Code != 200 || w.Body.String() != good {
			t.Fatalf("tmd: %d %q", w.Code, w.Body.String())
		}
	}
	if w := get("tmd.7"); w.Code != 200 {
		t.Errorf("tmd.7: %d", w.Code)
	}
	if fetched != 1 {
		t.Errorf("fetched %d times, want once", fetched)
	}
	if w := get("cetk"); w.Code != 502 {
		t.Errorf("a changed file gave %d, want 502", w.Code)
	}
	if _, err := os.Stat(filepath.Join(root, ".ios", id, "cetk")); err == nil {
		t.Error("a changed file was kept")
	}
	if w := get("../../config.xml"); w.Code != 404 {
		t.Errorf("a file that is not listed gave %d", w.Code)
	}

	// Through the shop's own addresses: the plain one and a recipe's.
	h := nativeContentHandler(root, http.NotFoundHandler())
	for path, code := range map[string]int{
		"/ccs/download/00000001000000FE/tmd":                    200,
		"/ccs/download/recipe/some-recipe/00000001000000FE/tmd": 200,
		"/ccs/download/0000000100000001/crl":                    404,
		"/ccs/download/0000000100000002/tmd":                    404,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code {
			t.Errorf("%s: %d, want %d", path, w.Code, code)
		}
	}
}
