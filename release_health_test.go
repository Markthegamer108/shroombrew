package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
)

func fakeWADHead(t *testing.T, titleID string, version uint16) []byte {
	t.Helper()
	head := make([]byte, 0x2000)
	binary.BigEndian.PutUint32(head, 0x20)
	binary.BigEndian.PutUint32(head[8:], 0xa00)
	binary.BigEndian.PutUint32(head[16:], 0x2a4)
	binary.BigEndian.PutUint32(head[20:], 0x208)
	id, err := hex.DecodeString(titleID)
	if err != nil {
		t.Fatal(err)
	}
	tmd := 64 + 0xa00 + 0x2c0
	copy(head[tmd+0x18c:], id)
	binary.BigEndian.PutUint16(head[tmd+0x1dc:], version)
	return head
}

func healthStore(t *testing.T, answer func(path string) (int, []byte)) *storefront {
	t.Helper()
	app := catalogApp{Slug: "sonic", Name: "Sonic", Category: "Virtual Console", Licensed: true}
	base := "https://repo.mariocube.com/WADs/"
	app.Shop.TitleId, app.Shop.Version, app.URL.Zip = "000100014d414845", 1, base+"us.wad"
	app.Variants = []catalogVariant{
		{RegionGroup: "US", TitleID: "000100014d414845", Zip: base + "us.wad"},
		{RegionGroup: "EU", TitleID: "000100014d414850", Zip: base + "eu.wad"},
	}
	s := &storefront{apps: []catalogApp{app}, bySlug: map[string]catalogApp{"sonic": app}, channelsRoot: t.TempDir(), channels: newChannelBuilder()}
	s.installs = &installManager{client: &http.Client{Transport: installRoundTrip(func(r *http.Request) (*http.Response, error) {
		status, body := answer(strings.TrimPrefix(r.URL.Path, "/WADs/"))
		if status == 0 {
			return nil, errors.New("connection reset")
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(body)), ContentLength: int64(len(body)), Header: http.Header{}}, nil
	})}}
	t.Setenv("SHROOMBREW_DIRECT_SD", "1")
	t.Setenv("SHROOMBREW_NATIVE_EC", "1")
	delay := wadpatch.RetryDelay
	wadpatch.RetryDelay = time.Millisecond
	t.Cleanup(func() { wadpatch.RetryDelay = delay })
	return s
}

// A release that is gone is replaced by a working one, and a title without a
// working release is not offered.
func TestBrokenReleaseIsReplacedThenHidden(t *testing.T) {
	status := map[string]int{"eu.wad": 404, "us.wad": 200}
	s := healthStore(t, func(path string) (int, []byte) {
		return status[path], fakeWADHead(t, "000100014d414845", 7)
	})
	ctx, app := context.Background(), s.apps[0]
	if got := s.selectAppForRegion(app, "EU", ""); got.Shop.TitleId != "000100014d414850" {
		t.Fatalf("EU release = %s", got.Shop.TitleId)
	}
	for _, release := range s.releases() {
		s.checkRelease(ctx, release, time.Millisecond)
	}
	if got := s.selectAppForRegion(app, "EU", ""); got.Shop.TitleId != "000100014d414845" {
		t.Fatalf("EU console still gets the release that is gone: %s", got.Shop.TitleId)
	}
	if s.classicTitles()[1].NotAvailable {
		t.Fatal("title with a working release is not offered")
	}
	// It is remembered over a restart.
	again := &storefront{channelsRoot: s.channelsRoot}
	again.loadHealth()
	if !again.releaseBroken("https://repo.mariocube.com/WADs/eu.wad") {
		t.Fatal("broken release forgotten")
	}
	status["us.wad"] = 404
	for _, release := range s.releases() {
		s.checkRelease(ctx, release, time.Millisecond)
	}
	if !s.classicTitles()[1].NotAvailable {
		t.Fatal("title without a working release is still offered")
	}
	if _, ok := s.downloadTarget(app); ok {
		t.Fatal("title without a working release can be bought")
	}
	status["us.wad"] = 200
	for _, release := range s.releases() {
		s.checkRelease(ctx, release, time.Millisecond)
	}
	if s.classicTitles()[1].NotAvailable {
		t.Fatal("title did not come back with its WAD")
	}
}

// A source that is down says nothing about its releases.
func TestSourceOutageBreaksNothing(t *testing.T) {
	for _, status := range []int{0, 403, 429, 500, 503} {
		calls := 0
		s := healthStore(t, func(string) (int, []byte) { calls++; return status, nil })
		for _, release := range s.releases() {
			s.checkRelease(context.Background(), release, time.Millisecond)
		}
		calls = 0
		if _, err := s.prepareRelease(context.Background(), s.apps[0], func() catalogApp { return s.apps[0] }); err == nil {
			t.Fatal("prepared from a source that is down")
		}
		if len(s.health.broken) != 0 {
			t.Fatalf("status %d took releases out: %v", status, s.health.broken)
		}
		if want := 3; status != 403 && calls != want {
			t.Fatalf("status %d: %d attempts, want %d", status, calls, want)
		}
	}
}

// The WAD of another title is noticed by the check and by a download.
func TestWrongWADIsTakenOut(t *testing.T) {
	s := healthStore(t, func(string) (int, []byte) { return 200, fakeWADHead(t, "000100014d414845", 1) })
	for _, release := range s.releases() {
		s.checkRelease(context.Background(), release, time.Millisecond)
	}
	if !s.releaseBroken("https://repo.mariocube.com/WADs/eu.wad") || s.releaseBroken("https://repo.mariocube.com/WADs/us.wad") {
		t.Fatalf("broken = %v", s.health.broken)
	}
}

// The catalog has no release that is known to be impossible, and no title ID
// that belongs to two titles. SHOP_CATALOG=catalog.json go test -run TestCatalogIsSound
func TestCatalogIsSound(t *testing.T) {
	path := os.Getenv("SHOP_CATALOG")
	if path == "" {
		t.Skip("set SHOP_CATALOG")
	}
	t.Setenv("SHROOMBREW_DIRECT_SD", "1")
	t.Setenv("SHROOMBREW_NATIVE_EC", "1")
	s, err := newStorefront(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range s.catalogProblems() {
		t.Error(problem)
	}
	t.Logf("%d releases", len(s.releases()))
}

// A song pack bigger than a Wii's memory is not offered to consoles, while a
// computer can still download its file.
func TestTooBigForAConsole(t *testing.T) {
	s := healthStore(t, func(string) (int, []byte) { return 200, nil })
	app := s.apps[0]
	app.Category, app.Size = "DLC", 200<<20
	app.Variants[1].Size = 700 << 20
	s.apps[0], s.bySlug["sonic"] = app, app
	title := s.classicTitles()[1]
	wii := func(region string) *http.Request {
		r, _ := http.NewRequest("GET", "/", nil)
		r.Header.Set("User-Agent", "Opera/9.30 (Nintendo Wii; U; ; 2077-4; Wii Shop Channel/21.0(A); en)")
		r.AddCookie(&http.Cookie{Name: "shroombrew_region", Value: region})
		return r
	}
	if s.markForConsole(wii("US"), title).NotAvailable {
		t.Fatal("pack that fits is not offered")
	}
	if !s.markForConsole(wii("EU"), title).NotAvailable {
		t.Fatal("pack that does not fit is offered")
	}
	if _, ok := s.downloadTarget(s.selectAppForRegion(app, "EU", "")); !ok {
		t.Fatal("computer cannot download the pack any more")
	}
}

// A slow source gets an answer in time and keeps being worked on.
func TestSlowSourceIsAnsweredInTime(t *testing.T) {
	release := make(chan bool)
	s := healthStore(t, func(string) (int, []byte) { <-release; return 404, nil })
	wait := prepareWait
	prepareWait = 10 * time.Millisecond
	defer func() { prepareWait = wait }()
	app := s.apps[0]
	if _, err := s.prepareInTime(context.Background(), app, func() catalogApp { return app }); err != errStillPreparing {
		t.Fatalf("err = %v", err)
	}
	close(release)
	for i := 0; i < 200 && !s.releaseBroken(releaseKey(app)); i++ {
		time.Sleep(5 * time.Millisecond)
	}
	if !s.releaseBroken(releaseKey(app)) {
		t.Fatal("work stopped with the answer")
	}
}

// A file that was cut off at the source is noticed before anybody buys it.
func TestCutOffWADIsTakenOut(t *testing.T) {
	head := fakeWADHead(t, "000100014d414845", 1)
	binary.BigEndian.PutUint32(head[24:], 1<<20)
	s := healthStore(t, func(string) (int, []byte) { return 200, head })
	if err := s.probeRelease(context.Background(), s.apps[0]); err == nil || !strings.Contains(err.Error(), "cut off") {
		t.Fatalf("err = %v", err)
	}
}

// Photo Channel 1.1 needs an IOS a Wii U does not have; everything else is the
// same there.
func TestWiiUHidesWhatCannotStart(t *testing.T) {
	wiiU := httptest.NewRequest("GET", "/", nil)
	wiiU.AddCookie(&http.Cookie{Name: "shroombrew_vwii", Value: "1"})
	photo, other := catalogApp{Slug: "photo-channel-v1-1"}, catalogApp{Slug: "paper-mario"}
	if !needsMissingIOS(wiiU, photo) || needsMissingIOS(wiiU, other) || needsMissingIOS(httptest.NewRequest("GET", "/", nil), photo) {
		t.Fatal("wrong titles hidden")
	}
}
