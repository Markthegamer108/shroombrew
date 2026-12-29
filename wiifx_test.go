package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The console runs the browser's own shop/fx.js, so the special days can't
// drift apart: the shim goes before it, the console's drawing and music
// after it, and none keeps its own copy of the days.
func TestWiiFXRunsBrowserCode(t *testing.T) {
	read := func(p string) string {
		b, err := shopFiles.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	shim, fx, console, music, all := read("shop/wiifx-shim.js"), read("shop/fx.js"), read("shop/wiifx.js"), read("shop/wiifx-bgm.js"), string(wiifxBuiltin())
	if all != shim+"\n"+fx+"\n"+console+"\n"+music+"\n" {
		t.Fatal("the console script must be wiifx-shim.js, fx.js, wiifx.js and wiifx-bgm.js, in that order")
	}
	days := regexp.MustCompile(`\{ name: "([a-z]+)", key: "[a-z]"`).FindAllStringSubmatch(fx, -1)
	if len(days) != 24 {
		t.Fatalf("fx.js has %d days", len(days))
	}
	for _, d := range days {
		for name, src := range map[string]string{"wiifx-shim.js": shim, "wiifx.js": console} {
			if strings.Contains(src, `"`+d[1]+`"`) {
				t.Errorf("%s names the %q day: read it from fx.js instead", name, d[1])
			}
		}
	}
	// The console's Opera throws when addEventListener misses its third
	// argument, which stopped fx.js before it started.
	for _, m := range regexp.MustCompile(`(?m)^.*\.(?:add|remove)EventListener\("(?:DOMContentLoaded|load|resize)",.*$`).FindAllString(fx, -1) {
		if !strings.Contains(m, ", false)") {
			t.Errorf("give the console all three arguments: %s", m)
		}
	}
	if _, err := shopFiles.ReadFile("shop/wiifx/notes.png"); err != nil {
		t.Error("missing shop/wiifx/notes.png (the shim's fillText)")
	}
	if !strings.Contains(read("shop/compat.js"), "/shroombrew-wiifx.js") {
		t.Error("compat.js must load the console effects")
	}
}

// Every special day has its own tab icon, and the shop serves it.
func TestDayIcons(t *testing.T) {
	fx, _ := shopFiles.ReadFile("shop/fx.js")
	h := testShop(t).featureHandler(http.NotFoundHandler())
	days := regexp.MustCompile(`\{ name: "([a-z]+)", key: "[a-z]"`).FindAllStringSubmatch(string(fx), -1)
	files, _ := shopFiles.ReadDir("shop/day-icons")
	if len(files) != len(days) {
		t.Errorf("%d icons for %d days", len(files), len(days))
	}
	for _, d := range days {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/day-icons/"+d[1]+".png", nil))
		if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || !strings.HasPrefix(w.Body.String(), "\x89PNG") {
			t.Errorf("%s: %d %s", d[1], w.Code, w.Header().Get("Content-Type"))
		}
	}
	w := httptest.NewRecorder()
	if h.ServeHTTP(w, httptest.NewRequest("GET", "/day-icons/none.png", nil)); w.Code != 404 {
		t.Errorf("unknown icon: %d", w.Code)
	}
}

// A second function declaration with the same name in the same scope replaces
// the first everywhere in it (wiifx.js once had two "mul"s: the colour one
// became the transform one and every filtered colour came out NaN).
func TestWiiFXNoRedeclaredFunctions(t *testing.T) {
	decl := regexp.MustCompile(`(?m)^  function (\w+)\(`)
	for _, p := range []string{"shop/wiifx-shim.js", "shop/fx.js", "shop/wiifx.js"} {
		src, err := shopFiles.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, m := range decl.FindAllStringSubmatch(string(src), -1) {
			if seen[m[1]] {
				t.Errorf("%s declares function %s twice", p, m[1])
			}
			seen[m[1]] = true
		}
		if len(seen) == 0 {
			t.Errorf("%s: no functions found; the check is reading the wrong indent", p)
		}
	}
}

// Particle cleanup can run after a partial detach, and native sprites must
// survive throttled browser timers until an explicit empty P| frame arrives.
func TestWiiFXParticleLifecycleRecovery(t *testing.T) {
	read := func(p string) string {
		b, err := shopFiles.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	fx, console, shim := read("shop/fx.js"), read("shop/wiifx.js"), read("shop/wiifx-shim.js")
	b, err := os.ReadFile("tools-src/channelfx/fx.c")
	if err != nil {
		t.Fatal(err)
	}
	native := string(b)
	for _, want := range []string{"if (pTimer) clearInterval(pTimer);", "pTimer = null;", "if (pCanvas && pCanvas.parentNode)"} {
		if !strings.Contains(fx, want) {
			t.Errorf("particle cleanup is missing %q", want)
		}
	}
	if !strings.Contains(fx, "z-index:\" + (wii ? 1 : 2147483000)") {
		t.Error("console particle canvas must remain above the opaque page")
	}
	if !strings.Contains(console, `if (c && !c.parentNode) { send("P|"); window.shroomFXRecording = null; }`) {
		t.Error("detached recorder canvas must clear native sprites")
	}
	if !strings.Contains(shim, `ctx.clearRect = function () { window.shroomFXNative("P|" + out.join(";")); out = []; };`) {
		t.Error("recorder must submit a complete sprite frame on each clear")
	}
	if strings.Contains(native, "frame - sprAt > STALE") {
		t.Error("native sprites must not expire while a browser timer is throttled")
	}
}

// Only the consoles in ./wiifx-test get the candidate effects and test date;
// everyone else keeps the built-in ones.
func TestWiiFXStaging(t *testing.T) {
	t.Chdir(t.TempDir())
	builtin := wiifxBuiltin()
	write := func(name, data string) {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := wiifxScript("10.0.0.1"); string(got) != string(builtin) {
		t.Error("without a test list everyone gets the built-in effects")
	}
	write("wiifx-test", "10.0.0.2\n\n")
	write("wiifx-date", "2027-01-27\n")
	write("wiifx-candidate/wiifx.js", "candidate();")
	write("wiifx-candidate/notes.png", "candidate-notes")
	if got := wiifxScript("10.0.0.1"); string(got) != string(builtin) {
		t.Error("a console not on the list got the candidate or the test date")
	}
	if got := string(wiifxScript("10.0.0.2")); got != "var shroomFXDate = \"2027-01-27\";\ncandidate();" {
		t.Errorf("tester got %q", got)
	}
	if wiifxTester("") {
		t.Error("an empty address must not match the blank line")
	}
	if b, err := wiifxPicture("10.0.0.2", "notes.png"); err != nil || string(b) != "candidate-notes" {
		t.Errorf("tester picture: %q %v", b, err)
	}
	if b, err := wiifxPicture("10.0.0.1", "notes.png"); err != nil || string(b) == "candidate-notes" {
		t.Errorf("public picture: %q %v", b, err)
	}
	write("wiifx-candidate/date.js", "helper();")
	if b, err := wiifxPicture("10.0.0.2", "date.js"); err != nil || string(b) != "helper();" {
		t.Errorf("tester helper: %q %v", b, err)
	}
	if _, err := wiifxPicture("10.0.0.1", "date.js"); err == nil {
		t.Error("candidate scripts must not reach other consoles")
	}
	for _, bad := range []string{"../wiifx-test", "..%2fx.png", "a/b.png", ".png", "x.PNG", "wiifx-test"} {
		if _, err := wiifxPicture("10.0.0.2", bad); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}

// Every console page keeps the special-day effects, including the catalogue
// pages that used to load the whole catalogue.
func TestWiiFXServesCatalogPages(t *testing.T) {
	s := testShop(t)
	h := s.featureHandler(http.NotFoundHandler())
	want := string(wiifxBuiltin())
	for _, ref := range []string{
		"https://oss-auth.wiirw.bot.nu/oss/serv/B_03.html",
		"https://oss-auth.wiirw.bot.nu/oss/serv/B_04.html?popular=true&p=1&category=Virtual%20Console&hb=1",
		"https://oss-auth.wiirw.bot.nu/oss/serv/B_05.html?titleId=0001000157414945",
		"https://oss-auth.wiirw.bot.nu/oss/serv/B_17.html",
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu/shroombrew-wiifx.js", nil)
		req.Header.Set("Referer", ref)
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK || w.Body.String() != want {
			t.Errorf("%s: effects were not served (status %d, %d bytes, want %d)", ref, w.Code, w.Body.Len(), len(want))
		}
	}
}

// The install flow and Add Wii Points screens are rendered from
// shop/archive, not the classic pages that load compat.js; they load the
// special-day effects themselves.
func TestArchivedShopPagesLoadEffects(t *testing.T) {
	for _, name := range []string{"B_08", "B_09", "B_10", "P_01", "P_02", "chrome"} {
		data, err := archivedShopFiles.ReadFile("shop/archive/" + name + ".html")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "/shroombrew-wiifx.js") || !strings.Contains(string(data), "/shroombrew-fx.js") {
			t.Errorf("%s does not load the special-day effects", name)
		}
		// The S-marker native user agent may not include "Nintendo Wii".
		if !strings.Contains(string(data), "/Wii Shop Channel\\//.test(navigator.userAgent)") {
			t.Errorf("%s only loads console effects for the classic user agent", name)
		}
	}
}

// B_09's Download Location step: the two pictures side by side on the page
// (46,169 and 326,169), not stacked in a scrolling panel.
func TestDestinationChoiceSideBySide(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/native-ec/title/0001000148435845", nil)
	writeDestinationChoice(rec, req, catalogApp{Name: "YouTube", Licensed: true}, "0001000148435845", 1)
	body := rec.Body.String()
	for _, want := range []string{`id="dlNand"`, `id="dlSd"`, "#dlNand{left:46px}#dlSd{left:326px}", "destination=nand", "destination=sd", "B_05.html?titleId=0001000148435845"} {
		if !strings.Contains(body, want) {
			t.Errorf("destination page lacks %q", want)
		}
	}
	if strings.Contains(body, `id="shopPanel"`) {
		t.Errorf("destination page still uses the scrolling panel")
	}
	if strings.Contains(body, "W_03.html") && strings.Count(body, "setUnderButtonR(true") > 0 {
		t.Errorf("destination page shows a second button; the original only has Back")
	}
}

// Mario-series titles always get one of the special download scenes
// (Star, Bullet Bill or Fire Mario) instead of the everyday coin run.
func TestMarioTitlesGetSpecialDownloadScene(t *testing.T) {
	for _, f := range []string{"shop/archive/native-download.js", "shop/archive/checkout.js"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if !strings.Contains(s, "/mario|") || !strings.Contains(s, "1+Math.floor(Math.random()*3)") {
			t.Errorf("%s: Mario titles do not pick a special scene", f)
		}
	}
	b, err := os.ReadFile("shop/archive/checkout.js")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, line := range strings.Split(string(b), "\n") {
		if strings.Contains(line, "var animation=new ShroomMarioDownload(document.body,animPick),finished=false;") && !strings.Contains(line, "//") {
			found = true
		}
	}
	if !found {
		t.Error("checkout.js: B_10 Mario animation initialization is missing or commented out")
	}
	if !strings.Contains(string(b), "Preparing software for your Wii System Memory.") {
		t.Error("checkout.js: System Memory preparation text is missing")
	}
}
