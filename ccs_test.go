package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
)

func TestNativeContentRoutes(t *testing.T) {
	root := t.TempDir()
	title := "0001000154455354"
	dir := filepath.Join(root, title)
	os.MkdirAll(dir, 0755)
	files := map[string]string{"manifest.json": `{"title_id":"0001000154455354","version":1,"contents":["0000000a"]}`, "tmd": "binary metadata", "tmd.1": "version one", "0000000a": "encrypted content", "ticket.bin": "private ticket", "certs.bin": "private certs"}
	for n, b := range files {
		if e := os.WriteFile(filepath.Join(dir, n), []byte(b), 0600); e != nil {
			t.Fatal(e)
		}
	}
	h := nativeContentHandler(root, http.NotFoundHandler())
	for _, tc := range []struct {
		path string
		code int
	}{{"tmd", 200}, {"tmd.1", 200}, {"tmd.2", 404}, {"0000000a", 200}, {"0000000b", 404}, {"TMD", 200}, {"0000000A", 200}, {"ticket.bin", 404}, {"certs.bin", 404}, {"manifest.json", 404}, {"../config.xml", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/ccs/download/"+title+"/"+tc.path, nil))
		if w.Code != tc.code {
			t.Errorf("%s got %d", tc.path, w.Code)
		}
	}
	r := httptest.NewRequest("GET", "/ccs/download/"+title+"/0000000a", nil)
	r.Header.Set("Range", "bytes=0-3")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 206 || w.Body.String() != "encr" {
		t.Fatal("resume range failed")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("HEAD", "/ccs/download/"+title+"/tmd", nil))
	if w.Code != 200 || w.Body.Len() != 0 {
		t.Fatal("HEAD failed")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/ccs/download/"+title+"/tmd", nil))
	if w.Code != 405 {
		t.Fatal("write method accepted")
	}
}

func TestNativeContentRecipeRoutes(t *testing.T) {
	root := t.TempDir()
	title := "0001000148435845"
	recipe := "revivemii-youtube-eu"
	dir, err := channelpkg.RecipeDir(root, recipe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := channelpkg.Manifest{TitleID: title, Version: 1536, Contents: []string{"0000000a"}, Kind: "channel", Recipe: recipe}
	data, _ := json.Marshal(manifest)
	files := map[string]string{"manifest.json": string(data), "tmd": "recipe tmd", "tmd.1536": "recipe tmd", "0000000a": "recipe content", "ticket.bin": "private", "certs.bin": "private"}
	for n, b := range files {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(b), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// A legacy recipe manifest in the default title-ID slot must not be served.
	defaultDir := filepath.Join(root, title)
	if err := os.MkdirAll(defaultDir, 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := channelpkg.Manifest{TitleID: title, Version: 1536, Contents: []string{"0000000a"}, Kind: "channel", Recipe: recipe}
	legacyData, _ := json.Marshal(legacy)
	os.WriteFile(filepath.Join(defaultDir, "manifest.json"), legacyData, 0o600)
	os.WriteFile(filepath.Join(defaultDir, "0000000a"), []byte("legacy recipe content"), 0o600)

	h := nativeContentHandler(root, http.NotFoundHandler())
	for _, tc := range []struct {
		path string
		code int
		body string
	}{
		{"/ccs/download/recipe/" + recipe + "/" + title + "/tmd", 200, "recipe tmd"},
		{"/ccs/download/recipe/" + recipe + "/" + title + "/TMD.1536", 200, "recipe tmd"},
		{"/ccs/download/recipe/" + recipe + "/" + title + "/0000000a", 200, "recipe content"},
		{"/ccs/download/recipe/" + recipe + "/" + title + "/ticket.bin", 404, ""},
		{"/ccs/download/recipe/" + recipe + "/0001000148435850/0000000a", 404, ""},
		{"/ccs/download/recipe/unknown-recipe/" + title + "/0000000a", 404, ""},
		{"/ccs/download/recipe/../" + title + "/0000000a", 404, ""},
		{"/ccs/download/" + title + "/0000000a", 404, ""},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.code || (tc.body != "" && w.Body.String() != tc.body) {
			t.Errorf("%s: status %d body %q", tc.path, w.Code, w.Body.String())
		}
	}
}
