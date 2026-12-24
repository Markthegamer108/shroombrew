package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testAPI(t *testing.T) *storefront {
	t.Helper()
	p := filepath.Join(t.TempDir(), "catalog.json")
	err := os.WriteFile(p, []byte(`[{"slug":"WiiDonut","name":"Wii Donut","author":"jornmann","category":"demos","version":"1.0.0","description":{"short":"Spinning donut","long":"A very tasty rotating torus of dough."},"url":{"icon":"https://hbb1.oscwii.org/api/contents/WiiDonut/icon.png","zip":"https://hbb1.oscwii.org/api/contents/WiiDonut/WiiDonut.zip"},"shop":{"title_id":"000100014E2278D0","title_version":1}},{"slug":"snes9xgx","name":"Snes9x GX","author":"Tantric","category":"emulators","version":"4.3.2","description":{"short":"SNES emu","long":"Super Nintendo emulator."},"url":{"icon":"https://hbb1.oscwii.org/api/contents/snes9xgx/icon.png","zip":"https://hbb1.oscwii.org/api/contents/snes9xgx/snes9xgx.zip"},"shop":{"title_id":"000100014E44334A","title_version":2}}]`), 0600)
	if err != nil {
		t.Fatal(err)
	}
	s, err := newStorefront(p)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAPIV1Apps(t *testing.T) {
	s := testAPI(t)
	h := s.apiV1Handler(http.NotFoundHandler())
	get := func(path string) (int, map[string]interface{}) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		var v map[string]interface{}
		_ = json.Unmarshal(w.Body.Bytes(), &v)
		return w.Code, v
	}
	code, v := get("/api/v1/apps")
	if code != 200 || int(v["total"].(float64)) != 2 {
		t.Fatalf("list: %d %v", code, v)
	}
	code, v = get("/api/v1/apps?section=vc")
	if code != 200 || int(v["total"].(float64)) != 1 {
		t.Fatalf("vc filter: %d %v", code, v)
	}
	code, v = get("/api/v1/apps?q=donut")
	if code != 200 || int(v["total"].(float64)) != 1 {
		t.Fatalf("search: %d %v", code, v)
	}
	code, v = get("/api/v1/apps?per=1&page=2")
	if code != 200 || int(v["page"].(float64)) != 2 || len(v["apps"].([]interface{})) != 1 {
		t.Fatalf("paging: %d %v", code, v)
	}
	app := v["apps"].([]interface{})[0].(map[string]interface{})
	for _, k := range []string{"slug", "name", "author", "category", "version", "short", "title_id"} {
		if _, ok := app[k]; !ok {
			t.Fatalf("app missing %q", k)
		}
	}
	// WiiDonut's catalogue ID (4E2278D0) cannot name an SD folder, so the
	// API reports the SD-safe ID it is offered under (sd_title_ids.go).
	if id, _ := app["title_id"].(string); !strings.HasPrefix(id, "00010001") || !sdSafeTitleID(strings.ToUpper(id)) {
		t.Fatalf("bad title id %v", app["title_id"])
	}
	code, v = get("/api/v1/apps/WiiDonut")
	if code != 200 || v["slug"] != "WiiDonut" || !strings.Contains(v["long"].(string), "torus") {
		t.Fatalf("detail: %d %v", code, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/apps/nope", nil))
	if w.Code != 404 {
		t.Fatalf("missing app: %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/icon/WiiDonut.png", nil))
	if w.Code != 404 && w.Code != 200 {
		t.Fatalf("icon route: %d", w.Code)
	}
}
