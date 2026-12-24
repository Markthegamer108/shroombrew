package main

// Getting a title onto the Wii Menu in Dolphin.
//
// Dolphin only lets the emulated console install titles signed by Nintendo,
// so the shop's own download stops with an error there. Dolphin's own
// Tools > Install WAD menu installs any WAD the user picks. When a download
// fails, the download page asks for a short code (/shroombrew-pc-code/<title>)
// for the title this console already got from the shop; on a PC,
// shop.shroombrew.org/d/<code> explains the steps and hands over the same WAD
// the console was sent.

import (
	"context"
	"crypto/rand"
	"fmt"
	"html"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
)

const (
	pcCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no 0/O, 1/I
	pcCodeLength   = 6                                  // codes last 24 hours (SQL below)
)

var (
	pcCodeRe     = regexp.MustCompile(`^[A-HJ-NP-Z2-9]{6}$`)
	pcCodeTable  sync.Once
	pcCodeTblErr error
	// Rebuilding a WAD reads the whole package into memory; the server has
	// little RAM, so only two run at once.
	pcWADSlots = make(chan struct{}, 2)
)

func ensurePCCodeTable(ctx context.Context) error {
	pcCodeTable.Do(func() {
		if _, pcCodeTblErr = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS shroombrew_pc_codes (
			code text PRIMARY KEY,
			wallet text NOT NULL,
			slug text NOT NULL,
			title_id text NOT NULL,
			created timestamptz NOT NULL DEFAULT now())`); pcCodeTblErr != nil {
			return
		}
		_, pcCodeTblErr = pool.Exec(ctx, `ALTER TABLE shroombrew_pc_codes ADD COLUMN IF NOT EXISTS recipe text NOT NULL DEFAULT ''`)
	})
	return pcCodeTblErr
}

func newPCCode() (string, error) {
	b := make([]byte, pcCodeLength)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = pcCodeAlphabet[int(b[i])%len(pcCodeAlphabet)]
	}
	return string(b), nil
}

// pcCode answers the console's download page with a code for a title this
// wallet owns and the server has a package for. The page also reports the
// EC status and error (s, c) of the failed download; they go to the log.
func (s *storefront) pcCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	id := strings.ToUpper(strings.TrimPrefix(r.URL.Path, "/shroombrew-pc-code/"))
	q := r.URL.Query()
	status, _ := strconv.Atoi(q.Get("s"))
	ecErr, _ := strconv.Atoi(q.Get("c"))
	if !channelpkg.Installable(id) {
		http.NotFound(w, r)
		return
	}
	app, ok := s.appForRelease(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	app = s.regionApp(app, r)
	log.Printf("native download failed: %s (%s) status %d error %d", id, app.Slug, status, ecErr)
	manifest, packageErr := s.loadAppPackage(app)
	if packageErr != nil {
		http.Error(w, "no package", http.StatusNotFound)
		return
	}
	recipe := manifest.Recipe
	wallet, err := walletID(w, r)
	if err != nil {
		http.Error(w, "Wallet unavailable", http.StatusInternalServerError)
		return
	}
	ctx := r.Context()
	var owned bool
	if err = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shroombrew_purchases WHERE wallet=$1 AND slug=$2)`, wallet, app.Slug).Scan(&owned); err != nil {
		http.Error(w, "Wallet unavailable", http.StatusInternalServerError)
		return
	}
	if !owned {
		http.Error(w, "not downloaded from this console", http.StatusForbidden)
		return
	}
	if err = ensurePCCodeTable(ctx); err != nil {
		log.Printf("pc codes: %v", err)
		http.Error(w, "unavailable", http.StatusInternalServerError)
		return
	}
	pool.Exec(ctx, `DELETE FROM shroombrew_pc_codes WHERE created < now() - interval '24 hours'`)
	var code string
	err = pool.QueryRow(ctx, `SELECT code FROM shroombrew_pc_codes WHERE wallet=$1 AND title_id=$2 AND recipe=$3 AND created > now() - interval '24 hours'`,
		wallet, strings.ToLower(id), recipe).Scan(&code)
	if err != nil {
		for try := 0; try < 5; try++ {
			if code, err = newPCCode(); err != nil {
				break
			}
			tag, e := pool.Exec(ctx, `INSERT INTO shroombrew_pc_codes (code, wallet, slug, title_id, recipe) VALUES ($1,$2,$3,$4,$5) ON CONFLICT (code) DO NOTHING`,
				code, wallet, app.Slug, strings.ToLower(id), recipe)
			if err = e; err == nil && tag.RowsAffected() == 1 {
				break
			}
			code = ""
		}
		if code == "" {
			http.Error(w, "unavailable", http.StatusInternalServerError)
			return
		}
	}
	w.Header().Set("Content-Type", "text/plain; charset=us-ascii")
	fmt.Fprint(w, code)
}

func (s *storefront) lookupPCCode(ctx context.Context, code string) (catalogApp, string, string, bool) {
	if !pcCodeRe.MatchString(code) || ensurePCCodeTable(ctx) != nil {
		return catalogApp{}, "", "", false
	}
	var slug, title, recipe string
	if err := pool.QueryRow(ctx, `SELECT slug, title_id, recipe FROM shroombrew_pc_codes WHERE code=$1 AND created > now() - interval '24 hours'`,
		code).Scan(&slug, &title, &recipe); err != nil {
		return catalogApp{}, "", "", false
	}
	if recipe != "" {
		// Recipe releases share a title ID across regions/languages; the
		// stored recipe identifies the exact release this console downloaded.
		app, ok := s.bySlug[slug]
		if !ok {
			return catalogApp{}, "", "", false
		}
		app.recipeID = recipe
		selected, registered := recipeForApp(app)
		if !registered || selected.ID != recipe || !strings.EqualFold(selected.TitleID, title) {
			return catalogApp{}, "", "", false
		}
		app.Shop.TitleId = selected.TitleID
		return app, title, recipe, true
	}
	app, ok := s.appForRelease(strings.ToUpper(title))
	if !ok || app.Slug != slug {
		return catalogApp{}, "", "", false
	}
	return app, title, recipe, true
}

// pcCodePage is shop.shroombrew.org/d/<code> (and /d/<code>/wad, the file).
func (s *storefront) pcCodePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/d/"), "/")
	code, file := strings.ToUpper(rest), false
	if strings.HasSuffix(code, "/WAD") {
		code, file = strings.TrimSuffix(code, "/WAD"), true
	}
	app, title, recipe, ok := s.lookupPCCode(r.Context(), code)
	if file {
		if !ok {
			http.NotFound(w, r)
			return
		}
		if !acquirePCWADSlot(r) {
			http.Error(w, "The server is busy. Try again in a minute.", http.StatusServiceUnavailable)
			return
		}
		var manifest channelpkg.Manifest
		var err error
		if recipe != "" {
			manifest, err = channelpkg.LoadRecipe(s.channelsRoot, recipe)
		} else {
			manifest, err = channelpkg.Load(s.channelsRoot, title)
		}
		<-pcWADSlots
		if err != nil {
			log.Printf("pc wad %s: %v", title, err)
			http.Error(w, "This WAD is unavailable right now. Download it on the console again for a new code.", http.StatusServiceUnavailable)
			return
		}
		if !channelPackageMatches(app, manifest) {
			http.Error(w, "This WAD is unavailable right now. Download it on the console again for a new code.", http.StatusServiceUnavailable)
			return
		}
		logDownload(r.Context(), app.Slug, "dolphin")
		if !acquirePCWADSlot(r) {
			http.Error(w, "The server is busy. Try again in a minute.", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="`+pcWADName(app.fullName())+`"`)
		if manifest.Recipe != "" {
			err = channelpkg.WriteRecipeWAD(s.channelsRoot, manifest.Recipe, w)
		} else {
			err = channelpkg.WritePackageWAD(s.channelsRoot, title, w)
		}
		<-pcWADSlots
		if err != nil {
			log.Printf("pc wad stream %s: %v", title, err)
		}
		return
	}
	body := `<h1>This code has expired</h1><p>Codes last 24 hours. Open the title in the shop on your console and start the download again for a new one.</p>`
	if ok {
		body = `<p class="kicker">Install on Dolphin</p><h1>` + html.EscapeString(app.fullName()) + `</h1>
<a class="button" href="/d/` + code + `/wad">Download WAD</a>
<ol>
<li>Download the WAD above.</li>
<li>In Dolphin, open <b>Tools</b> &rarr; <b>Install WAD&hellip;</b> and pick the file.</li>
<li>Open <b>Tools</b> &rarr; <b>Load Wii System Menu</b>. ` + html.EscapeString(app.fullName()) + ` is on the Wii Menu.</li>
</ol>
<p class="note">This is the same WAD the shop sent to your console. The code works for 24 hours.</p>`
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if !ok {
		w.WriteHeader(http.StatusNotFound)
	}
	fmt.Fprint(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Shroombrew - Install on Dolphin</title>
<style>body{margin:0;font-family:system-ui,sans-serif;background:#eef8fc;color:#333}main{max-width:560px;margin:8vh auto;padding:32px;background:#fff;border-radius:16px;box-shadow:0 4px 24px #0002}
h1{margin:.2em 0 .8em;color:#1aa6d9}.kicker{margin:0;color:#888;text-transform:uppercase;font-size:13px;letter-spacing:.08em}
.button{display:inline-block;padding:14px 28px;border-radius:999px;background:#34beed;color:#fff;font-weight:600;text-decoration:none}.button:hover{background:#1aa6d9}
li{margin:.6em 0;line-height:1.5}.note{color:#777;font-size:14px}</style></head><body><main>`+body+`</main></body></html>`)
}

// patchedWADDownload serves a patched retail WAD to the PC-download flow. A
// recipe is built on demand and cached as its native content package; the WAD
// itself is streamed from those encrypted files rather than stored separately.
func (s *storefront) patchedWADDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Each request may build a channel and streams a whole WAD.
	if !apiLimiter.allow("dlwad:"+ipBucket(clientIP(r)), 10, 10*time.Minute) {
		http.Error(w, "Too many downloads. Try again in a few minutes.", http.StatusTooManyRequests)
		return
	}
	slug := strings.TrimPrefix(r.URL.Path, "/download-wad/")
	app, ok := s.bySlug[slug]
	if !ok {
		http.NotFound(w, r)
		return
	}
	app = s.regionApp(app, r)
	recipe, ok := recipeForApp(app)
	if !ok {
		http.NotFound(w, r)
		return
	}
	// Priced titles are bought first (the PC checkout links here through
	// /download-file/, which checks the same thing).
	if !s.mayDownload(r, app) {
		http.Redirect(w, r, "/wii-install/title/"+classicTitleIDForApp(app), http.StatusSeeOther)
		return
	}
	app, err := s.prepareRelease(r.Context(), app, func() catalogApp { return s.regionApp(s.bySlug[slug], r) })
	if err != nil {
		http.Error(w, "This patched WAD is unavailable right now. Please try again later.", http.StatusServiceUnavailable)
		return
	}
	manifest, err := s.loadAppPackage(app)
	if err != nil {
		http.Error(w, "This patched WAD is unavailable right now. Please try again later.", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+pcWADName(app.fullName())+`"`)
	var streamErr error
	if manifest.Recipe != "" {
		streamErr = channelpkg.WriteRecipeWAD(s.channelsRoot, manifest.Recipe, w)
	} else {
		streamErr = channelpkg.WritePackageWAD(s.channelsRoot, strings.ToLower(manifest.TitleID), w)
	}
	if streamErr != nil {
		log.Printf("patched WAD stream %s: %v", recipe.ID, streamErr)
	}
}

// pcWADName is a safe download file name for a title.
func pcWADName(name string) string {
	var b strings.Builder
	for _, c := range name {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '.':
			b.WriteRune(c)
		case c == ' ' || c == '_':
			b.WriteByte('_')
		}
	}
	s := strings.Trim(b.String(), "._")
	if s == "" {
		s = "title"
	}
	if len(s) > 60 {
		s = s[:60]
	}
	return s + ".wad"
}

// acquirePCWADSlot waits up to 30 seconds for a WAD slot, giving up as soon
// as the client goes away, so waiting requests cannot pile up.
func acquirePCWADSlot(r *http.Request) bool {
	t := time.NewTimer(30 * time.Second)
	defer t.Stop()
	select {
	case pcWADSlots <- struct{}{}:
		return true
	case <-r.Context().Done():
		return false
	case <-t.C:
		return false
	}
}
