package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const updateTestUA = "Opera/9.30 (Nintendo Wii; U; ; 3642; en; Wii Shop Channel/21.0(A))"

func withShopUpdates(t *testing.T, latest string) {
	before := shopUpdateDir
	shopUpdateDir = t.TempDir()
	t.Cleanup(func() { shopUpdateDir = before })
	d := filepath.Join(shopUpdateDir, "0001000248414241", "23")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"list": "signed", "000012e0.app": "content"} {
		if err := os.WriteFile(filepath.Join(d, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if latest != "" {
		if err := os.WriteFile(filepath.Join(shopUpdateDir, "latest.json"), []byte(latest), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestShopUpdateFiles(t *testing.T) {
	withShopUpdates(t, `{"0001000248414241":23}`)
	for path, want := range map[string]int{
		"/shroombrew-update/0001000248414241/23/list":                  200,
		"/shroombrew-update/0001000248414241/23/000012e0.app":          200,
		"/shroombrew-update/0001000248414241/23/00000001.app":          404,
		"/shroombrew-update/0001000248414241/24/list":                  404,
		"/shroombrew-update/latest.json":                               404,
		"/shroombrew-update/0001000248414241/../latest.json":           404,
		"/shroombrew-update/0001000248414241/23/..%2f..%2flatest.json": 404,
	} {
		w := httptest.NewRecorder()
		shopUpdateFiles(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != want {
			t.Errorf("%s: %d, want %d", path, w.Code, want)
		}
		if want == 200 && w.Header().Get("Content-Length") == "" {
			t.Errorf("%s has no length, the start program needs it", path)
		}
	}
}

func TestShopUpdateAsksOnlyConsoles(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/oss/serv/home.js", nil)
	r.Header.Set("User-Agent", updateTestUA)
	withShopUpdates(t, "")
	if shopUpdateJS(r) != "" {
		t.Error("asks without latest.json")
	}
	withShopUpdates(t, `{"0001000248414241":23,"0001000248414A50":9,"vwii":-1}`)
	if js := shopUpdateJS(r); !strings.Contains(js, `{"0001000248414241":23}`) {
		t.Errorf("wrong versions: %s", js)
	}
	r.Header.Set("User-Agent", "Mozilla/5.0")
	if shopUpdateJS(r) != "" {
		t.Error("asks a computer")
	}
}

func TestShopUpdatePage(t *testing.T) {
	withShopUpdates(t, `{"0001000248414241":23}`)
	for query, want := range map[string]int{"id=0001000248414241&v=23": 200, "id=0001000248414241&v=24": 303, "id=0001000154455354&v=23": 303, "": 303, "id=vwii&v=23": 303} {
		w := httptest.NewRecorder()
		(&storefront{}).shopUpdatePage(w, httptest.NewRequest(http.MethodGet, "/shop-update?"+query, nil))
		if w.Code != want {
			t.Errorf("%q: %d, want %d", query, w.Code, want)
		}
	}
}
