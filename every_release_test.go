package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Prepares every release in the catalog from its real source, the way a
// console's download does. Needs the network and a long time; run it after
// any change to the catalog. Results are appended to SHOP_EVERY_OUT, and
// releases already in there are skipped, so it can be stopped and resumed:
//
// SHOP_EVERY_RECIPES=1 does only the channels made from Nintendo's servers.
//
//	SHOP_EVERY_CATALOG=catalog.json SHOP_EVERY_OUT=out.jsonl go test -timeout 0 -run TestEveryRelease .
func TestEveryRelease(t *testing.T) {
	path, outPath := os.Getenv("SHOP_EVERY_CATALOG"), os.Getenv("SHOP_EVERY_OUT")
	if path == "" || outPath == "" {
		t.Skip("set SHOP_EVERY_CATALOG and SHOP_EVERY_OUT to prepare every release")
	}
	t.Setenv("SHROOMBREW_DIRECT_SD", "1")
	t.Setenv("SHROOMBREW_NATIVE_EC", "1")
	type result struct {
		Key, Slug, TitleID, Err string
		Permanent               bool
		Version, Catalog        int
		Seconds                 float64
	}
	done := make(map[string]bool)
	if f, err := os.Open(outPath); err == nil {
		scan := bufio.NewScanner(f)
		scan.Buffer(nil, 1<<20)
		for scan.Scan() {
			var r result
			if json.Unmarshal(scan.Bytes(), &r) == nil && (r.Err == "" || r.Permanent) {
				done[r.Slug+"|"+r.Key] = true
			}
		}
		f.Close()
	}
	out, err := os.OpenFile(outPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()

	workers := 5
	if n, err := strconv.Atoi(os.Getenv("SHOP_EVERY_WORKERS")); err == nil {
		workers = n
	}
	var mu sync.Mutex
	var wait sync.WaitGroup
	jobs := make(chan catalogApp)
	failed := 0
	for i := 0; i < workers; i++ {
		s, err := newStorefront(path)
		if err != nil {
			t.Fatal(err)
		}
		s.channelsRoot = t.TempDir()
		wait.Add(1)
		go func() {
			defer wait.Done()
			for app := range jobs {
				start := time.Now()
				r := result{Key: releaseKey(app), Slug: app.Slug, TitleID: classicTitleIDForApp(app), Catalog: app.Shop.Version}
				err := unpreparable(app)
				if err == nil {
					err = s.ensureChannel(context.Background(), app)
				}
				if err == nil {
					m, loadErr := s.loadAppPackage(app)
					if r.Version, err = int(m.Version), loadErr; err != nil {
						err = fmt.Errorf("prepared, but not accepted: %w", err)
					}
				}
				if err != nil {
					r.Err, r.Permanent = err.Error(), permanentFailure(err)
				}
				r.Seconds = time.Since(start).Seconds()
				entries, _ := os.ReadDir(s.channelsRoot)
				for _, e := range entries {
					os.RemoveAll(filepath.Join(s.channelsRoot, e.Name()))
				}
				line, _ := json.Marshal(r)
				mu.Lock()
				out.Write(append(line, '\n'))
				if err != nil {
					failed++
				}
				mu.Unlock()
			}
		}()
	}
	s, err := newStorefront(path)
	if err != nil {
		t.Fatal(err)
	}
	all := s.releases()
	for _, app := range s.apps {
		if strings.HasPrefix(releaseKey(s.selectAppForRegion(app, "EU", "GB")), "recipe:") {
			for _, country := range []string{"ES", "FR", "DE", "IT", "NL", "PT", "RU", "JP", "US"} {
				all = append(all, s.selectAppForRegion(app, regionGroupForCountry(country), country))
			}
		}
	}
	if os.Getenv("SHOP_EVERY_REVERSE") != "" {
		slices.Reverse(all)
	}
	for _, app := range all {
		if os.Getenv("SHOP_EVERY_RECIPES") != "" && !strings.HasPrefix(releaseKey(app), "recipe:") {
			continue
		}
		if app.Size > maxInstallBytes {
			t.Logf("%s (%s): %d MB, too big for a Wii; not offered to consoles", app.Slug, classicTitleIDForApp(app), app.Size/1e6)
			continue
		}
		if key := app.Slug + "|" + releaseKey(app); !done[key] {
			done[key] = true
			jobs <- app
		}
	}
	close(jobs)
	wait.Wait()
	if failed > 0 {
		t.Errorf("%d releases could not be prepared; see %s", failed, outPath)
	}
}
