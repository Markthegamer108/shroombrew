package main

// Keeping titles that cannot be prepared out of the shop.
//
// Every release in the catalog is a WAD on another server. If one goes missing
// or turns out to be another title, nobody should find out by pressing
// Download: the console gets the title's next working release, and a title
// with none left is shown as not available, like Nintendo's own shop did.

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
)

// brokenRelease is why a release is out. Built marks a release that failed
// while it was being prepared; only preparing it again proves it is back.
type brokenRelease struct {
	Reason string    `json:"reason"`
	Since  time.Time `json:"since"`
	Built  bool      `json:"built,omitempty"`
}

type releaseHealth struct {
	mu     sync.RWMutex
	broken map[string]brokenRelease
}

// releaseKey names the selected release: the patch recipe for a title made
// from Nintendo's servers, otherwise its package's address.
func releaseKey(app catalogApp) string {
	if recipe, ok := recipeForApp(app); ok && recipe.WADURL == "" {
		return "recipe:" + recipe.ID
	}
	return strings.TrimSpace(app.URL.Zip)
}

func (s *storefront) releaseBroken(key string) bool {
	s.health.mu.RLock()
	defer s.health.mu.RUnlock()
	_, broken := s.health.broken[key]
	return broken
}

func (s *storefront) healthPath() string { return filepath.Join(s.channelsRoot, "release-health.json") }

func (s *storefront) loadHealth() {
	data, err := os.ReadFile(s.healthPath())
	if err != nil {
		return
	}
	broken := make(map[string]brokenRelease)
	if err = json.Unmarshal(data, &broken); err != nil {
		log.Printf("release health: %v", err)
		return
	}
	s.health.mu.Lock()
	s.health.broken = broken
	s.health.mu.Unlock()
}

// setBroken marks a release as out, or as working again when reason is empty.
func (s *storefront) setBroken(key, reason string, built bool) {
	if key == "" {
		return
	}
	s.health.mu.Lock()
	defer s.health.mu.Unlock()
	old, was := s.health.broken[key]
	if reason == "" {
		if !was {
			return
		}
		delete(s.health.broken, key)
		log.Printf("release health: works again: %s (was: %s)", key, old.Reason)
	} else {
		if s.health.broken == nil {
			s.health.broken = make(map[string]brokenRelease)
		}
		since := time.Now().UTC()
		if was {
			since = old.Since
		} else {
			log.Printf("release health: taken out of the shop: %s: %s", key, reason)
		}
		s.health.broken[key] = brokenRelease{Reason: reason, Since: since, Built: built}
	}
	data, err := json.MarshalIndent(s.health.broken, "", " ")
	if err == nil {
		tmp := s.healthPath() + ".tmp"
		if err = os.WriteFile(tmp, data, 0644); err == nil {
			err = os.Rename(tmp, s.healthPath())
		}
	}
	if err != nil {
		log.Printf("release health: %v", err)
	}
}

// unpreparable is why a release can never be prepared, from the catalog alone.
func unpreparable(app catalogApp) error {
	recipe, ok := recipeForApp(app)
	id := strings.ToLower(classicTitleIDForApp(app))
	if !channelpkg.Importable(id) && !(ok && channelpkg.Installable(id)) {
		return errors.New("title ID cannot be installed by the shop")
	}
	if ok && recipe.WADURL == "" {
		return nil
	}
	if !ok && isWiimmfiWADGame(app) {
		return errors.New("no WAD in the catalog")
	}
	if app.Flash && flashLocalSWF.MatchString(app.URL.Zip) {
		return nil
	}
	_, err := approvedPackageURL(strings.TrimSpace(app.URL.Zip))
	return err
}

// canPrepare reports whether the selected release can be prepared. A package
// that is already stored always can.
func (s *storefront) canPrepare(app catalogApp) bool {
	if unpreparable(app) == nil && !s.releaseBroken(releaseKey(app)) {
		return true
	}
	return s.channelsRoot != "" && s.hasNativeSDPackage(app)
}

// installable reports whether a console can get the selected release: it can
// be prepared and fits in a Wii. (A computer downloads the file as it is, so
// size does not matter there.)
func (s *storefront) installable(app catalogApp) bool {
	return app.Size <= maxInstallBytes && s.canPrepare(app)
}

// needsMissingIOS reports a title that installs on a Wii U's Wii mode but could
// never start there: Photo Channel 1.1 runs on IOS61, the only system software
// used by the catalog that Nintendo never made for the Wii U. compat.js sets
// the cookie when the channel says it runs on a Wii U.
func needsMissingIOS(r *http.Request, app catalogApp) bool {
	c, err := r.Cookie("shroombrew_vwii")
	return err == nil && c.Value == "1" && app.Slug == "photo-channel-v1-1"
}

// markForConsole marks a title the asking console could not install.
func (s *storefront) markForConsole(r *http.Request, title classicTitle) classicTitle {
	if title.NotAvailable || !isWiiClient(r) {
		return title
	}
	if app, ok := s.bySlug[strings.TrimPrefix(title.Link, "/download/")]; ok {
		title.NotAvailable = !s.installable(s.regionApp(app, r)) || needsMissingIOS(r, app)
	}
	return title
}

// permanentFailure reports whether a failed build will fail again: the file
// is gone or is not the title the catalog says. A dropped connection, a full
// disk or a timeout says nothing about the release.
func permanentFailure(err error) bool {
	var source *wadpatch.SourceError
	if errors.As(err, &source) {
		return source.Gone()
	}
	var file *os.PathError
	var link *os.LinkError
	return !errors.As(err, &file) && !errors.As(err, &link) &&
		!errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}

// prepareRelease prepares the package a console downloads. When its release
// turns out to be broken it is taken out and the title's next working release
// is prepared instead; the returned app is the release that is ready.
func (s *storefront) prepareRelease(ctx context.Context, app catalogApp, again func() catalogApp) (catalogApp, error) {
	for {
		err := s.ensureChannel(ctx, app)
		if err == nil {
			return app, nil
		}
		log.Printf("channel for %s (%s): %v", app.Slug, releaseKey(app), err)
		if !permanentFailure(err) {
			return app, err
		}
		key := releaseKey(app)
		s.setBroken(key, err.Error(), true)
		next := again()
		if releaseKey(next) == key || !s.canPrepare(next) {
			return app, err
		}
		app = next
	}
}

// The web server in front gives up on a request after 60 seconds, and the
// console shows an error. Answer before that; the work goes on meanwhile, and
// the next try finds it done.
var prepareWait = 45 * time.Second

var errStillPreparing = errors.New("still being prepared")

func (s *storefront) prepareInTime(ctx context.Context, app catalogApp, again func() catalogApp) (catalogApp, error) {
	type result struct {
		app catalogApp
		err error
	}
	done := make(chan result, 1)
	go func() {
		ready, err := s.prepareRelease(context.WithoutCancel(ctx), app, again)
		done <- result{ready, err}
	}()
	select {
	case r := <-done:
		return r.app, r.err
	case <-time.After(prepareWait):
		log.Printf("channel for %s: not ready after %s, still preparing", app.Slug, prepareWait)
		return app, errStillPreparing
	}
}

// wadHead reads what a WAD says about itself from its first bytes.
func wadHead(head []byte) (titleID string, version uint16, size int64, err error) {
	short := errors.New("not a WAD")
	if len(head) < 64 || binary.BigEndian.Uint32(head) != 0x20 {
		return "", 0, 0, short
	}
	align := func(n uint32) int64 { return (int64(n) + 63) &^ 63 }
	field := func(at int) uint32 { return binary.BigEndian.Uint32(head[at:]) }
	ticket := 64 + align(field(8)) + align(field(12))
	tmd := ticket + align(field(16))
	if tmd+0x1e4 > int64(len(head)) {
		return "", 0, 0, short
	}
	t := head[tmd:]
	titleID = hex.EncodeToString(t[0x18c:0x194])
	version = binary.BigEndian.Uint16(t[0x1dc:])
	size = tmd + align(field(20)) + int64(field(24))
	return titleID, version, size, nil
}

const probeBytes = 16 << 10

// sourceSize is the whole file's size from the answer to a range request, or
// 0 when the source does not say.
func sourceSize(response *http.Response) int64 {
	if response.StatusCode == http.StatusOK {
		return response.ContentLength
	}
	_, total, _ := strings.Cut(response.Header.Get("Content-Range"), "/")
	size, _ := strconv.ParseInt(total, 10, 64)
	return size
}

// probeRelease asks the source for the start of a release's package and
// compares it with the catalog. It returns the error a download would end in.
func (s *storefront) probeRelease(ctx context.Context, app catalogApp) error {
	address := strings.TrimSpace(app.URL.Zip)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Range", fmt.Sprintf("bytes=0-%d", probeBytes-1))
	response, err := s.installs.client.Do(request)
	if err != nil {
		return &wadpatch.SourceError{Err: err}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusPartialContent {
		return &wadpatch.SourceError{Status: response.StatusCode, Err: fmt.Errorf("source returned %s", response.Status)}
	}
	head, err := io.ReadAll(io.LimitReader(response.Body, probeBytes))
	if err != nil {
		return &wadpatch.SourceError{Err: err}
	}
	if !app.Licensed {
		if !app.Flash && !bytes.HasPrefix(head, []byte("PK")) {
			return errors.New("source is not a ZIP package")
		}
		return nil
	}
	titleID, version, size, err := wadHead(head)
	if err != nil {
		return err
	}
	if total := sourceSize(response); total > 0 && total < size {
		return fmt.Errorf("the WAD is cut off: %d of %d bytes", total, size)
	}
	if want := classicTitleIDForApp(app); !strings.EqualFold(titleID, want) {
		return fmt.Errorf("the WAD is title %s, the catalog says %s", titleID, want)
	}
	if int(version) != app.Shop.Version {
		log.Printf("release health: %s: WAD version %d, catalog version %d (works; the WAD's is used)", app.Slug, version, app.Shop.Version)
	}
	return nil
}

// releaseCountries has one console country for every choice the catalog and
// the recipes make: each region, and each country with releases of its own.
var releaseCountries = []string{"US", "CA", "MX", "BR", "GB", "DE", "FR", "ES", "IT", "NL", "PT", "RU", "AU", "JP", "KR"}

// releases lists every release a console can be given, each once.
func (s *storefront) releases() []catalogApp {
	var out []catalogApp
	seen := make(map[string]bool)
	for _, app := range s.apps {
		if app.Category == "Channels" && !shopChannels[app.Slug] {
			continue
		}
		for _, country := range releaseCountries {
			release := s.selectAppForRegion(app, regionGroupForCountry(country), country)
			if key := app.Slug + "|" + releaseKey(release); !seen[key] {
				seen[key] = true
				out = append(out, release)
			}
			// The release this country gets when nothing is out, so that one
			// that is out keeps being checked.
			for _, v := range app.Variants {
				if key := app.Slug + "|" + v.Zip; !seen[key] && s.releaseBroken(v.Zip) {
					seen[key] = true
					release := app
					release.Shop.TitleId, release.URL.Zip, release.recipeID = v.TitleID, v.Zip, ""
					if v.TitleVersion != nil {
						release.Shop.Version = *v.TitleVersion
					}
					if v.Size > 0 {
						release.Size = v.Size
					}
					out = append(out, release)
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Slug < out[j].Slug })
	return out
}

// watchReleases checks one release every few minutes, for as long as the
// server runs. All of them take about ten days, which is next to nothing for
// the servers that host them, and a release that is gone is out of the shop
// before most people would meet it.
func (s *storefront) watchReleases(ctx context.Context, every time.Duration) {
	next := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(every):
		}
		all := s.releases()
		if len(all) == 0 {
			return
		}
		// A release that is out gets a turn between the others.
		out := all[:0:0]
		for _, app := range all {
			if s.releaseBroken(releaseKey(app)) {
				out = append(out, app)
			}
		}
		if len(out) > 0 && next%2 == 1 {
			s.checkRelease(ctx, out[(next/2)%len(out)], every)
		} else {
			// Start somewhere else after every restart.
			start := int(time.Now().Unix()/int64(every/time.Second+1)) % len(all)
			s.checkRelease(ctx, all[start], every)
		}
		next++
	}
}

func (s *storefront) checkRelease(ctx context.Context, app catalogApp, again time.Duration) {
	key := releaseKey(app)
	if unpreparable(app) != nil || strings.HasPrefix(key, "recipe:") || !strings.HasPrefix(key, "https://") {
		return
	}
	probe := func() error {
		c, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		return s.probeRelease(c, app)
	}
	err := probe()
	s.health.mu.RLock()
	was, broken := s.health.broken[key]
	s.health.mu.RUnlock()
	if err == nil {
		if broken && was.Built {
			// The file is there, but preparing it failed: prepare it again.
			if err = s.ensureChannel(ctx, app); err != nil {
				return
			}
		}
		s.setBroken(key, "", false)
		return
	}
	// A package the shop already has keeps working without its source.
	if broken || !permanentFailure(err) || s.hasNativeSDPackage(app) {
		return
	}
	// Not on the first bad answer: the source may be having a moment.
	select {
	case <-ctx.Done():
		return
	case <-time.After(again):
	}
	if err = probe(); err != nil && permanentFailure(err) {
		s.setBroken(key, err.Error(), false)
	}
}

// reportCatalog logs what the catalog itself makes impossible, at start-up.
func (s *storefront) reportCatalog() {
	for _, problem := range s.catalogProblems() {
		log.Printf("catalog: %s", problem)
	}
}

// catalogProblems lists every release that could not be prepared and every
// title ID that two titles share, which the console's purchase refuses.
func (s *storefront) catalogProblems() []string {
	var problems []string
	for _, app := range s.releases() {
		if err := unpreparable(app); err != nil {
			problems = append(problems, fmt.Sprintf("%s (%s) cannot be prepared: %v", app.Slug, classicTitleIDForApp(app), err))
		}
	}
	for _, region := range []string{"US", "EU", "JP", "KR"} {
		owner := make(map[string]string)
		for _, app := range s.apps {
			id := strings.ToUpper(classicTitleIDForApp(s.selectAppForRegion(app, region, "")))
			if other := owner[id]; other != "" {
				problems = append(problems, fmt.Sprintf("%s and %s share title ID %s in region %s", other, app.Slug, id, region))
			}
			owner[id] = app.Slug
		}
	}
	return problems
}
