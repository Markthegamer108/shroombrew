package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
	"github.com/wii-tools/wadlib"
)

// retailWAD is a minimal WAD for one title and version (not executable).
func retailWAD(t *testing.T, title uint64, version uint16) []byte {
	t.Helper()
	return retailWADData(t, title, version, []byte("synthetic test data only"))
}

func retailWADData(t *testing.T, title uint64, version uint16, data []byte) []byte {
	t.Helper()
	w := new(wadlib.WAD)
	if err := w.LoadTMD(wadlib.TMDTemplate); err != nil {
		t.Fatal(err)
	}
	if err := w.LoadTicket(wadlib.TicketTemplate); err != nil {
		t.Fatal(err)
	}
	w.TMD.TitleID, w.Ticket.TitleID = title, title
	w.TMD.TitleVersion, w.Ticket.TitleVersion = version, version
	w.TMD.BootIndex, w.TMD.NumberOfContents = 0, 1
	w.TMD.Contents = []wadlib.ContentRecord{{ID: 10, Index: 0, Type: 1}}
	w.Ticket.UpdateTitleKey([16]byte{1, 2, 3})
	w.CertificateChain = wadlib.CertChainTemplate
	w.Data = []wadlib.WADFile{{Record: &w.TMD.Contents[0]}}
	if err := w.UpdateContent(0, data); err != nil {
		t.Fatal(err)
	}
	b, err := w.GetWAD(wadlib.WADType(0x4973))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// installRecipePackage moves a freshly imported package from the title-ID
// slot into the private recipe slot and marks its manifest.
func installRecipePackage(t *testing.T, root, titleID, recipe string) {
	t.Helper()
	titleID = strings.ToLower(titleID)
	manifest, err := channelpkg.Load(root, titleID)
	if err != nil {
		t.Fatal(err)
	}
	manifest.Kind = "channel"
	manifest.SDApp = ""
	manifest.Recipe = recipe
	dir, err := channelpkg.RecipeDir(root, recipe)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(root, titleID), dir); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSameTitleIDRecipesStayIsolated(t *testing.T) {
	catalog := `[
{"slug":"youtube","name":"YouTube","category":"Channels","licensed":true,"shop":{"title_id":"0001000148435845","title_version":1536},
 "variants":[{"region_group":"US","title_id":"0001000148435845"},{"region_group":"EU","title_id":"0001000148435850"}]},
{"slug":"wii-room","name":"Wii Room","category":"Channels","licensed":true,"shop":{"title_id":"000100014843494a","title_version":1025}}
]`
	p := filepath.Join(t.TempDir(), "catalog.json")
	if err := os.WriteFile(p, []byte(catalog), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := newStorefront(p)
	if err != nil {
		t.Fatal(err)
	}
	s.channelsRoot = t.TempDir()

	// Two YouTube releases share the USA title ID and version. Build the USA
	// recipe first, then the European recipe; neither may replace the other.
	if _, err := channelpkg.ImportChannel(retailWADData(t, 0x0001000148435845, 1536, []byte("youtube-usa")), s.channelsRoot, "0001000148435845"); err != nil {
		t.Fatal(err)
	}
	installRecipePackage(t, s.channelsRoot, "0001000148435845", "revivemii-youtube-us")
	if _, err := channelpkg.ImportChannel(retailWADData(t, 0x0001000148435845, 1536, []byte("youtube-europe")), s.channelsRoot, "0001000148435845"); err != nil {
		t.Fatal(err)
	}
	installRecipePackage(t, s.channelsRoot, "0001000148435845", "revivemii-youtube-eu")

	usManifest, err := channelpkg.LoadRecipe(s.channelsRoot, "revivemii-youtube-us")
	if err != nil {
		t.Fatal(err)
	}
	euManifest, err := channelpkg.LoadRecipe(s.channelsRoot, "revivemii-youtube-eu")
	if err != nil {
		t.Fatal(err)
	}
	if usManifest.TitleID != euManifest.TitleID || usManifest.Version != euManifest.Version {
		t.Fatalf("test setup: manifests differ unexpectedly: %+v %+v", usManifest, euManifest)
	}
	usDir, _ := channelpkg.RecipeDir(s.channelsRoot, "revivemii-youtube-us")
	euDir, _ := channelpkg.RecipeDir(s.channelsRoot, "revivemii-youtube-eu")
	usContent, err := os.ReadFile(filepath.Join(usDir, "0000000a"))
	if err != nil {
		t.Fatal(err)
	}
	euContent, err := os.ReadFile(filepath.Join(euDir, "0000000a"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(usContent, euContent) {
		t.Fatal("test setup: US and EU package contents are identical")
	}

	// Region/country selection picks the matching recipe slot.
	usApp := s.regionApp(s.bySlug["youtube"], regionRequest("US", "US"))
	euApp := s.regionApp(s.bySlug["youtube"], regionRequest("EU", "DE"))
	if usApp.recipeID != "revivemii-youtube-us" || euApp.recipeID != "revivemii-youtube-eu" {
		t.Fatalf("region selection recipes = %q / %q", usApp.recipeID, euApp.recipeID)
	}
	if _, err := s.loadAppPackage(usApp); err != nil {
		t.Fatalf("US package: %v", err)
	}
	if _, err := s.loadAppPackage(euApp); err != nil {
		t.Fatalf("EU package: %v", err)
	}
	gotUS, err := s.nativePackageForTitle("0001000148435845", "US", "US")
	if err != nil || gotUS.Recipe != "revivemii-youtube-us" {
		t.Fatalf("ECS US selection = %+v, %v", gotUS, err)
	}
	gotEU, err := s.nativePackageForTitle("0001000148435845", "EU", "DE")
	if err != nil || gotEU.Recipe != "revivemii-youtube-eu" {
		t.Fatalf("ECS EU selection = %+v, %v", gotEU, err)
	}
	// A second catalog app with the same selected title ID makes the ECS
	// request unresolvable: its SOAP payload has no app/recipe selector.
	shared := s.bySlug["youtube"]
	shared.Slug = "dominos"
	shared.Name = "Dominos"
	s.apps = append(s.apps, shared)
	if _, err := s.nativePackageForTitle("0001000148435845", "US", "US"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("ambiguous ECS title was not rejected: %v", err)
	}
	s.apps = s.apps[:len(s.apps)-1]

	// CCS serves each recipe only through its own token and never through
	// the bare title-ID route.
	h := nativeContentHandler(s.channelsRoot, http.NotFoundHandler())
	for _, tc := range []struct {
		path string
		want []byte
		code int
	}{
		{"/ccs/download/recipe/revivemii-youtube-us/0001000148435845/0000000a", usContent, 200},
		{"/ccs/download/recipe/revivemii-youtube-eu/0001000148435845/0000000a", euContent, 200},
		{"/ccs/download/0001000148435845/0000000a", nil, 404},
		{"/ccs/download/recipe/revivemii-youtube-us/0001000148435850/0000000a", nil, 404},
		{"/ccs/download/recipe/revivemii-youtube-eu/0001000148435845/0000000b", nil, 404},
		{"/ccs/download/recipe/../revivemii-youtube-eu/0001000148435845/0000000a", nil, 404},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.code {
			t.Errorf("%s: status %d, want %d", tc.path, w.Code, tc.code)
			continue
		}
		if tc.want != nil && !bytes.Equal(w.Body.Bytes(), tc.want) {
			t.Errorf("%s: served the wrong recipe content", tc.path)
		}
	}

	// Rebuilding one recipe must not touch the other slot.
	if _, err := channelpkg.ImportChannel(retailWADData(t, 0x0001000148435845, 1536, []byte("youtube-europe-rebuilt")), s.channelsRoot, "0001000148435845"); err != nil {
		t.Fatal(err)
	}
	installRecipePackage(t, s.channelsRoot, "0001000148435845", "revivemii-youtube-eu")
	afterUS, err := os.ReadFile(filepath.Join(usDir, "0000000a"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(afterUS, usContent) {
		t.Fatal("rebuilding the EU recipe replaced the US package")
	}
	rebuiltEU, err := os.ReadFile(filepath.Join(euDir, "0000000a"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(rebuiltEU, euContent) {
		t.Fatal("test setup: rebuilt EU package did not change")
	}

	// Wii Room's language releases also share one title ID. English and French
	// packages must both remain addressable and be selected by country.
	if _, err := channelpkg.ImportChannel(retailWADData(t, 0x000100014843494a, 1025, []byte("wii-room-english")), s.channelsRoot, "000100014843494a"); err != nil {
		t.Fatal(err)
	}
	installRecipePackage(t, s.channelsRoot, "000100014843494a", "wiilink-wii-room-english")
	if _, err := channelpkg.ImportChannel(retailWADData(t, 0x000100014843494a, 1025, []byte("wii-room-french")), s.channelsRoot, "000100014843494a"); err != nil {
		t.Fatal(err)
	}
	installRecipePackage(t, s.channelsRoot, "000100014843494a", "wiilink-wii-room-french")
	for _, tc := range []struct {
		region, country, recipe string
	}{
		{"US", "US", "wiilink-wii-room-english"},
		{"EU", "FR", "wiilink-wii-room-french"},
	} {
		m, err := s.nativePackageForTitle("000100014843494a", tc.region, tc.country)
		if err != nil || m.Recipe != tc.recipe {
			t.Errorf("Wii Room %s/%s selected %q (%v), want %q", tc.region, tc.country, m.Recipe, err, tc.recipe)
		}
	}
	enDir, _ := channelpkg.RecipeDir(s.channelsRoot, "wiilink-wii-room-english")
	frDir, _ := channelpkg.RecipeDir(s.channelsRoot, "wiilink-wii-room-french")
	enContent, _ := os.ReadFile(filepath.Join(enDir, "0000000a"))
	frContent, _ := os.ReadFile(filepath.Join(frDir, "0000000a"))
	if len(enContent) == 0 || bytes.Equal(enContent, frContent) {
		t.Fatal("Wii Room language packages were not kept separate")
	}

	// The native B_10 page carries the recipe token for native-download.js.
	var page bytes.Buffer
	if err := archivedShopTemplates.ExecuteTemplate(&page, "B_10.html", archivedCheckoutData{Page: "B_10", Mode: "native", TitleID: "0001000148435845", Recipe: "revivemii-youtube-eu"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page.String(), `"Recipe":"revivemii-youtube-eu"`) {
		t.Fatal("B_10 page does not carry the selected recipe token")
	}
}

// Photo Channel 1.1's shop page is the dummy title HAZA (as on Nintendo's
// shop), but the WAD it installs is the system title HAYA; region releases
// are found by their own IDs and keep their own versions.
func TestSystemChannelsAndRegionReleases(t *testing.T) {
	const wad = "https://repo.mariocube.com/WADs/x/"
	catalog := `[
{"slug":"photo-channel-v1-1","name":"Photo Channel 1.1","category":"Channels","licensed":true,"url":{"zip":"` + wad + `world.wad"},"shop":{"title_id":"0001000048415A41","title_version":3},
 "variants":[{"region":"world","region_group":"OTHER","title_id":"0001000248415941","zip":"` + wad + `world.wad"},{"region":"korea","region_group":"KR","title_id":"000100024841594b","zip":"` + wad + `korea.wad"}]},
{"slug":"mii-channel","name":"Mii Channel","category":"Channels","licensed":true,"url":{"zip":"` + wad + `mii-kr.wad"},"shop":{"title_id":"000100024841434b","title_version":5},
 "variants":[{"region_group":"KR","title_id":"000100024841434b","zip":"` + wad + `mii-kr.wad"},{"region_group":"OTHER","title_id":"0001000248414341","zip":"` + wad + `mii.wad"}]},
{"slug":"photo-channel-v1-0","name":"Photo Channel v1.0","category":"Channels","licensed":true,"url":{"zip":"` + wad + `photo10.wad"},"shop":{"title_id":"0001000248414141","title_version":2}},
{"slug":"youtube","name":"YouTube","category":"Channels","licensed":true,"url":{"zip":"` + wad + `yt-us.wad"},"shop":{"title_id":"0001000148435845","title_version":1536},
 "variants":[{"region_group":"US","title_id":"0001000148435845","zip":"` + wad + `yt-us.wad"},{"region_group":"EU","title_id":"0001000148435850","zip":"` + wad + `yt-eu.wad"}]}
]`
	p := filepath.Join(t.TempDir(), "catalog.json")
	if err := os.WriteFile(p, []byte(catalog), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := newStorefront(p)
	if err != nil {
		t.Fatal(err)
	}
	s.channelsRoot = t.TempDir()

	release := func(slug, region string) string {
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(&http.Cookie{Name: "shroombrew_region", Value: region})
		return strings.ToUpper(classicTitleIDForApp(s.regionApp(s.bySlug[slug], r)))
	}
	for _, tc := range []struct{ slug, region, want string }{
		{"photo-channel-v1-1", "EU", "0001000248415941"},
		{"photo-channel-v1-1", "US", "0001000248415941"},
		{"photo-channel-v1-1", "KR", "000100024841594B"},
		{"mii-channel", "EU", "0001000248414341"},
		{"mii-channel", "KR", "000100024841434B"},
		// ReviveMii's European build deliberately retains the USA title ID
		// while setting the TMD region to PAL.
		{"youtube", "EU", "0001000148435845"},
	} {
		if got := release(tc.slug, tc.region); got != tc.want {
			t.Errorf("%s for %s: release %s, want %s", tc.slug, tc.region, got, tc.want)
		}
	}
	euRequest := httptest.NewRequest("GET", "/", nil)
	euRequest.AddCookie(&http.Cookie{Name: "shroombrew_region", Value: "EU"})
	euYouTube := s.regionApp(s.bySlug["youtube"], euRequest)
	if euYouTube.recipeID != "revivemii-youtube-eu" {
		t.Fatalf("European YouTube recipe = %q", euYouTube.recipeID)
	}

	// The Wii Channels list has Mii Channel (no newer release in the shop)
	// but not Photo Channel v1.0, which Photo Channel 1.1 replaces.
	listed := map[string]bool{}
	for _, title := range s.classicTitles()[1:] {
		listed[title.Title1] = true
	}
	for name, want := range map[string]bool{"Mii Channel": true, "Photo Channel 1.1": true, "Photo Channel v1.0": false} {
		if listed[name] != want {
			t.Errorf("%s listed = %v, want %v", name, listed[name], want)
		}
	}

	// the shop page's dummy ID and every release ID find the title
	for _, id := range []string{"0001000048415A41", "0001000248415941", "000100024841594B"} {
		if app, ok := s.appByTitleID(id); !ok || app.Slug != "photo-channel-v1-1" {
			t.Errorf("%s does not find Photo Channel 1.1", id)
		}
	}
	if app, ok := s.appForRelease("000100024841594B"); !ok || !strings.HasSuffix(app.URL.Zip, "korea.wad") {
		t.Errorf("Korean release not selected: %+v", app.URL)
	}

	// Photo Channel 1.1 is an imported retail WAD. ReviveMii's EU package
	// is built from the USA title ID and must carry the selected recipe marker.
	for _, pkg := range []struct {
		id      string
		title   uint64
		version uint16
	}{{"0001000248415941", 0x0001000248415941, 3}, {"0001000148435845", 0x0001000148435845, 1536}} {
		if _, err := channelpkg.ImportChannel(retailWAD(t, pkg.title, pkg.version), s.channelsRoot, pkg.id); err != nil {
			t.Fatalf("import %s: %v", pkg.id, err)
		}
	}
	installRecipePackage(t, s.channelsRoot, "0001000148435845", "revivemii-youtube-eu")
	t.Setenv("SHROOMBREW_DIRECT_SD", "1")
	t.Setenv("SHROOMBREW_NATIVE_EC", "1")

	// The PC flow assembles and streams a WAD from the cached native package;
	// it does not persist a combined patched-WAD file on the server.
	wadResponse := httptest.NewRecorder()
	wadRequest := httptest.NewRequest("GET", "/download-wad/youtube", nil)
	wadRequest.AddCookie(&http.Cookie{Name: "shroombrew_region", Value: "EU"})
	s.patchedWADDownload(wadResponse, wadRequest)
	if wadResponse.Code != http.StatusOK {
		t.Fatalf("patched WAD route: status %d, body %s", wadResponse.Code, wadResponse.Body.String())
	}
	streamedTitle, err := wadpatch.LoadWAD(wadResponse.Body.Bytes())
	if err != nil {
		t.Fatalf("streamed patched WAD is invalid: %v", err)
	}
	if streamedTitle.TMD.TitleIDHex() != "0001000148435845" {
		t.Fatalf("streamed WAD title ID = %s; want USA base ID", streamedTitle.TMD.TitleIDHex())
	}
	packageDir := filepath.Join(s.channelsRoot, "recipes", "revivemii-youtube-eu")
	entries, err := os.ReadDir(packageDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(strings.ToLower(entry.Name()), ".wad") {
			t.Fatalf("combined WAD was stored on the server: %s", entry.Name())
		}
	}

	h := s.nativeECHandler(http.NotFoundHandler())
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/native-ec/title/0001000248415941", 200}, // Download Location for Photo Channel 1.1
		{"/native-ec/title/0001000148435850", 200}, // Europe's recipe maps to USA TID
		{"/native-ec/title/0001000148435845", 409}, // but not with the USA recipe
		{"/native-ec/title/0001000248414241", 404}, // Wii Shop Channel: never
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu"+tc.path, nil)
		if strings.Contains(tc.path, "0001000148435850") {
			r.AddCookie(&http.Cookie{Name: "shroombrew_region", Value: "EU"})
		} else if strings.Contains(tc.path, "0001000148435845") {
			r.AddCookie(&http.Cookie{Name: "shroombrew_region", Value: "US"})
		}
		r.Header.Set("User-Agent", "Opera/9.30 (Nintendo Wii; U; ; 2077-4; Wii Shop Channel/21.0(A); en)")
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s: status %d, want %d", tc.path, w.Code, tc.want)
		}
	}
	if !s.hasNativeSDPackage(euYouTube) {
		t.Error("Europe's ReviveMii recipe package is not recognised under its USA title ID")
	}
}

// Download pages return to B_05 with the release's ID; the page is the title's.
func TestTitlePageFollowsReleaseID(t *testing.T) {
	p := filepath.Join(t.TempDir(), "catalog.json")
	catalog := `[{"slug":"photo-channel-v1-1","name":"Photo Channel 1.1","category":"Channels","licensed":true,"shop":{"title_id":"0001000048415A41","title_version":3},
 "variants":[{"region_group":"OTHER","title_id":"0001000248415941","zip":"https://repo.mariocube.com/WADs/x/world.wad"}]}]`
	if err := os.WriteFile(p, []byte(catalog), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := newStorefront(p)
	if err != nil {
		t.Fatal(err)
	}
	h := s.featureHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(299) }))
	for _, tc := range []struct {
		id   string
		code int
		loc  string
	}{
		{"0001000248415941", 302, "/oss/serv/B_05.html?titleId=0001000048415A41"},
		{"0001000048415A41", 299, ""},
		{"0001000154455354", 299, ""},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "https://oss-auth.wiirw.bot.nu/oss/serv/B_05.html?titleId="+tc.id, nil)
		r.Header.Set("User-Agent", "Opera/9.30 (Nintendo Wii; U; ; 2077-4; Wii Shop Channel/21.0(A); en)")
		h.ServeHTTP(w, r)
		if w.Code != tc.code || w.Header().Get("Location") != tc.loc {
			t.Errorf("%s: %d %q", tc.id, w.Code, w.Header().Get("Location"))
		}
	}
}
