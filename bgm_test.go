package main

import (
	"encoding/base64"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A cached song is handed out from any sample on, wrapping round its end.
func TestServeBGMWrapsAndValidates(t *testing.T) {
	dir := t.TempDir()
	old := bgmCacheDir
	bgmCacheDir = dir
	defer func() { bgmCacheDir = old }()
	pcm := []byte{0, 1, 0, 2, 0, 3, 0, 4, 0, 5} // five samples
	if err := os.WriteFile(filepath.Join(dir, "theme1christmas.pcm"), pcm, 0o644); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	serveBGM(rec, httptest.NewRequest("GET", "/shroombrew-bgm?t=theme1christmas&r=22050&s=13&n=4", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	got, err := base64.StdEncoding.DecodeString(rec.Body.String())
	if err != nil {
		t.Fatal(err)
	}
	// 13 % 5 = 3: samples 3, 4, then 0, 1
	want := []byte{0, 4, 0, 5, 0, 1, 0, 2}
	if string(got) != string(want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("pieces must not stay in the console's browser cache")
	}
	// a= makes the answer the channel's whole "A|start|base64" command.
	rec = httptest.NewRecorder()
	serveBGM(rec, httptest.NewRequest("GET", "/shroombrew-bgm?t=theme1christmas&r=22050&s=13&n=4&a=4000000013", nil))
	if body := rec.Body.String(); rec.Code != 200 || body != "A|4000000013|"+base64.StdEncoding.EncodeToString(want) {
		t.Errorf("with a=: status %d, body %q", rec.Code, body)
	}
	for _, q := range []string{
		"t=theme1christmas&r=22050&s=0&n=4&a=-1",         // not a ring sample number
		"t=theme1christmas&r=22050&s=0&n=4&a=4294967296", // beyond the channel's 32-bit counter
		"t=theme1christmas&r=22050&s=0&n=4&a=1|x",        // no extra commands
		"t=theme1christmas&r=32000&s=0&n=4",              // a rate the channel doesn't play
		"t=../secrets&r=22050&s=0&n=4",                   // not a song name
		"t=theme1christmas&r=22050&s=-1&n=4",             // negative time
		"t=theme1christmas&r=22050&s=0&n=999999",         // too much at once
	} {
		rec = httptest.NewRecorder()
		serveBGM(rec, httptest.NewRequest("GET", "/shroombrew-bgm?"+q, nil))
		if rec.Code != 400 {
			t.Errorf("%s: status %d, want 400", q, rec.Code)
		}
	}
}

// The console bundle carries the music script after fx.js, which exposes
// today's songs to it.
func TestWiiFXBundlePlaysMusic(t *testing.T) {
	js := string(wiifxBuiltin())
	fx := strings.Index(js, "window.shroomFXTracks = function")
	bgm := strings.Index(js, "window.shroomFXMusic = true")
	if fx < 0 || bgm < 0 || bgm < fx {
		t.Fatalf("bundle order: fx.js tracks at %d, music at %d", fx, bgm)
	}
	for _, want := range []string{`setWallpaper("?V") !== 3`, `"M|" + choices[i]`, "/shroombrew-bgm?t=", `"A|" + next + "|"`, `"album1119"`} {
		if !strings.Contains(js, want) {
			t.Errorf("music script lacks %q", want)
		}
	}
}

// The Wii's old browser must recover from a request that never completes and
// must only hand the channel a complete server command, never an error page.
func TestWiiFXBGMRequestGuards(t *testing.T) {
	js := string(wiifxBuiltin())
	for _, want := range []string{
		"time - since > 12000", "x.abort();", "x.onerror = x.onabort = function",
		"ok = x.status === 200", "if (ok && validBody(t, next, n))",
		"Math.ceil(n * 2 / 3) * 4", "failures++;", "setInterval(pump, 700)", "setInterval(pump, 5000)",
		"tracks.join(\",\") === \"theme1,theme2\"", "if (!track) return",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("music request guard lacks %q", want)
		}
	}
	if strings.Contains(js, "failures > 5") || strings.Contains(js, "A|\" + next + \"|\" + t") {
		t.Error("music request must not permanently stop retrying or accept arbitrary response bodies")
	}
}

// Every song fx.js can pick has a name the server accepts.
func TestBGMTrackNamesMatchFX(t *testing.T) {
	for _, n := range append([]string{"theme1wiizer", "theme1christmas", "theme1attention", "theme1reversed", "theme1depressing",
		"remix12", "theme1ss", "theme1sixyearold", "theme1discordant", "remix03", bgmAlbum}, bgmAlbumParts()...) {
		if !bgmTrackRe.MatchString(n) {
			t.Errorf("%s rejected", n)
		}
	}
}

// The archived checkout pages load the console bundle without compat.js; the
// bundle then finds the channel itself, so the effects are drawn by the
// channel and the music keeps getting its song there too.
func TestWiiFXReachesChannelWithoutCompat(t *testing.T) {
	js := string(wiifxBuiltin())
	own := strings.Index(js, "if (!window.shroomNativeAPI) {")
	use := strings.Index(js, "var S = window.shroomNativeAPI && shroomNativeAPI.shop;")
	if own < 0 || use < 0 || own > use {
		t.Fatalf("the bundle must set shroomNativeAPI before it looks for the channel (%d, %d)", own, use)
	}
	for _, page := range []string{"shop/archive/B_08.html", "shop/archive/B_10.html"} {
		b, err := shopFiles.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "/shroombrew-wiifx.js") {
			t.Errorf("%s doesn't load the console bundle", page)
		}
	}
}

// HOME Menu: Nintendo's pages switched it back on after the connecting pages
// (initPageCommon); the captured pages don't, so compat.js and the archived
// checkout do, keeping it off while buying and downloading.
func TestHomeMenuFollowsNintendosPages(t *testing.T) {
	read := func(p string) string {
		b, err := shopFiles.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	compat := read("shop/compat.js")
	for _, want := range []string{"function shroomHomeMenu()", "isHRPDisablePage()", "location.pathname.indexOf('/native-ec/') === 0", "shroomNativeHandle.enableHRP()", "setTimeout(shroomHomeMenu, 0)"} {
		if !strings.Contains(compat, want) {
			t.Errorf("compat.js lacks %q", want)
		}
	}
	checkout := read("shop/archive/checkout.js")
	if !strings.Contains(checkout, "/^(B_09|B_10|B_13|B_19|B_22|B_26|S_02|S_06|S_09|S_10)/.test(d.Page||''))hrp.disableHRP();else hrp.enableHRP();") {
		t.Error("checkout.js must switch HOME off on B_09/B_10 and on elsewhere")
	}
	// before the native download takes over the page
	if strings.Index(checkout, "hrp.disableHRP()") > strings.Index(checkout, "ShroombrewNativeDownload(d)") {
		t.Error("HOME must be off before the download starts")
	}
}
