package main

// Building an app's Wii Menu channel the first time somebody downloads it.

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
	"github.com/Markthegamer108/wii-shroombrew-channel/internal/flashpkg"
	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
)

// flashFetchLimit bounds a Flash movie download. Flash games are often bigger
// than the native homebrew package limit, so use a generous cap.
const flashFetchLimit = 512 << 20

// Synthesized channels use a title version above the catalog's, so a console
// that already has the old Open Shop Channel release downloads the new one.
// Raise it by 1000 when the forwarder changes: stored channels are then rebuilt.
// 21000: the forwarder got its Wii Menu entry point (earlier channels crashed).
// 22000: whole packages, boot.elf, and meta.xml's options and hardware access.
const channelVersionBase = 22000

// maxInstallBytes is all the room a Wii has: 2163 blocks of 128 KiB. The song
// packs of the Just Dance games are up to four times that and fit no console.
const maxInstallBytes = 2163 << 17

type channelBuild struct {
	done chan struct{}
	err  error
}

type channelBuilder struct {
	mu     sync.Mutex
	builds map[string]*channelBuild
	// Channels are built one at a time. Each build holds a whole app package
	// and its finished WAD in memory; a queue keeps a burst of first-time
	// downloads from exhausting the server.
	slot chan struct{}
}

func newChannelBuilder() *channelBuilder {
	return &channelBuilder{builds: make(map[string]*channelBuild), slot: make(chan struct{}, 1)}
}

// synthVersion is the TMD version written into a synthesized channel. It must
// be greater than any catalog version the console may already have installed.
func synthVersionFor(version int) uint16 {
	if version < 1 {
		version = 1
	}
	if version > 40000 {
		return uint16(version)
	}
	return uint16(channelVersionBase + version)
}

func synthVersion(app catalogApp) uint16 {
	return synthVersionFor(app.Shop.Version)
}

// channelPackageMatchesVersion reports whether a stored package is the
// installable channel for this app slug and catalog version. Imported
// NAND/SD packages keep the catalog version; synthesized channels carry the
// raised version.
func channelPackageMatchesVersion(slug string, manifest channelpkg.Manifest, catalogVersion int) bool {
	if manifest.SDApp == "" {
		return int(manifest.Version) == catalogVersion
	}
	if manifest.SDApp != slug {
		return false
	}
	if manifest.Kind == "channel" {
		return int(manifest.Version) >= int(synthVersionFor(catalogVersion))
	}
	return int(manifest.Version) == catalogVersion
}

func channelPackageMatches(app catalogApp, m channelpkg.Manifest) bool {
	if recipe, ok := recipeForApp(app); ok {
		if m.Kind != "channel" || m.SDApp != "" || m.Recipe == "" || !recipeVersionMatches(m, recipe) || !strings.EqualFold(m.TitleID, recipe.TitleID) {
			return false
		}
		if app.recipeID == "" {
			return m.Recipe == recipe.ID && recipeManifestMatchesTitle(m, classicTitleIDForApp(app))
		}
		return m.Recipe == recipe.ID
	}
	// Never fall back to a stock game WAD if its pinned Wiimmfi recipe cannot
	// be formed (for example, because its version is missing).
	if isWiimmfiWADGame(app) {
		return false
	}
	// A retail WAD is imported as it is; the catalogue keeps one version per
	// title, but region releases differ (YouTube v1536 USA, v1537 Europe).
	if app.Licensed && m.SDApp == "" && m.Kind == "channel" {
		return true
	}
	return channelPackageMatchesVersion(app.Slug, m, app.Shop.Version)
}

// channelFSBlocks is how much space the stored channel needs on the console,
// counted in the Wii's 16 KiB filesystem blocks. The confirmation page shows
// it in 128 KiB Wii blocks, like the original shop.
func (s *storefront) channelFSBlocks(app catalogApp) int {
	var total int64
	if m, err := s.loadAppPackage(app); err == nil {
		if dir, dirErr := channelpkg.PackageDir(s.channelsRoot, m); dirErr == nil {
			names := append([]string{"tmd", "ticket.bin"}, m.Contents...)
			for _, name := range names {
				if st, err := os.Stat(filepath.Join(dir, name)); err == nil {
					total += st.Size()
				}
			}
		}
	}
	// A channel that is only in the catalogue (icons imported, WAD on the
	// external host) still has a real size there. Use it so the confirmation
	// and download screens show the true block count instead of 0.
	if total <= 0 {
		total = app.Size
	}
	if total <= 0 {
		return 0
	}
	return int((total + 16383) / 16384)
}

func canSynthesize(app catalogApp) bool {
	if _, ok := recipeForApp(app); ok {
		return true
	}
	if isWiimmfiWADGame(app) {
		return false
	}
	// Licensed titles without a patch recipe are imported from their external
	// host and never need the SD installer / env gating.
	if app.Licensed {
		return true
	}
	if os.Getenv("SHROOMBREW_DIRECT_SD") != "1" || os.Getenv("SHROOMBREW_NATIVE_EC") != "1" {
		return false
	}
	if !channelpkg.ValidSDApp(app.Slug) {
		return false
	}
	// Flash titles are injected from an SWF (not a native app package), so the
	// homebrew package-size limit does not apply to them.
	if !app.Flash && app.FileSize.ZipCompressed > channelpkg.MaxPayload {
		return false
	}
	if app.Flash && flashLocalSWF.MatchString(app.URL.Zip) {
		return true
	}
	_, err := approvedPackageURL(app.URL.Zip)
	return err == nil
}

// ensureChannel returns once a matching channel package exists. Concurrent
// requests for the same app share one build.
func (s *storefront) ensureChannel(ctx context.Context, app catalogApp) error {
	if s.hasNativeSDPackage(app) {
		return nil
	}
	if !canSynthesize(app) {
		return errors.New("this app cannot be packaged as a channel")
	}
	id := strings.ToLower(classicTitleIDForApp(app))
	buildKey := id
	if recipe, ok := recipeForApp(app); ok {
		buildKey += "|" + recipe.ID
	}
	s.channels.mu.Lock()
	if existing := s.channels.builds[buildKey]; existing != nil {
		s.channels.mu.Unlock()
		select {
		case <-existing.done:
			if existing.err != nil || s.hasNativeSDPackage(app) {
				return existing.err
			}
			// Another build for this exact title/recipe may have completed
			// while this request was waiting; verify the stored package rather
			// than assuming it matches.
			return s.ensureChannel(ctx, app)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	build := &channelBuild{done: make(chan struct{})}
	s.channels.builds[buildKey] = build
	s.channels.mu.Unlock()

	buildCtx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	err := s.buildChannel(buildCtx, app)
	cancel()

	s.channels.mu.Lock()
	build.err = err
	delete(s.channels.builds, buildKey)
	close(build.done)
	s.channels.mu.Unlock()
	return err
}

func (s *storefront) buildChannel(ctx context.Context, app catalogApp) error {
	id := classicTitleIDForApp(app)
	started := time.Now()
	log.Printf("channel %s: building for %s version %d", id, app.Slug, app.Shop.Version)

	select {
	case s.channels.slot <- struct{}{}:
		defer func() { <-s.channels.slot }()
	case <-ctx.Done():
		return ctx.Err()
	}

	if app.Flash {
		return s.buildFlashChannel(ctx, app, id, started)
	}
	if app.Licensed {
		if recipe, ok := recipeForApp(app); ok {
			return s.buildRecipeChannel(ctx, app, id, recipe, started)
		}
		return s.buildLicensedChannel(ctx, app, id, started)
	}

	u, err := approvedPackageURL(app.URL.Zip)
	if err != nil {
		return err
	}
	payload, err := fetchBytes(ctx, s.installs.client, u.String(), channelpkg.MaxPayload)
	if err != nil {
		return fmt.Errorf("download app package: %w", err)
	}
	version := synthVersion(app)

	// The same validation the ZIP installer uses: safe names, no duplicates,
	// every file regular, and apps/<slug>/boot.dol present (or under sd-card/,
	// as in RiftWii's release ZIP). Nothing is written to disk: big packages
	// (MAME, Neverball) filled the temporary folder.
	archive, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return fmt.Errorf("validate app package: %w", err)
	}
	icon := s.iconFor(ctx, app)
	if hasSDCardPrefix(archive, app.Slug) {
		repacked, zipIcon, err := repackPrefixedZip(payload, "sd-card/", app.Slug, false)
		if err != nil {
			return fmt.Errorf("repack sd-card ZIP: %w", err)
		}
		payload = repacked
		if len(icon) == 0 && len(zipIcon) > 0 {
			icon = zipIcon
		}
		archive, err = zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
		if err != nil {
			return fmt.Errorf("validate repacked package: %w", err)
		}
	}
	if _, err := readInstallArchive(archive, "", app.Slug); err != nil {
		return fmt.Errorf("validate app package: %w", err)
	}
	wad, err := channelpkg.BuildChannel(channelpkg.Channel{
		Slug:         app.Slug,
		Name:         app.Name,
		Author:       app.Author,
		Version:      app.Version,
		Description:  app.Description.Short,
		Category:     app.Category,
		ReleaseDate:  time.Unix(app.ReleaseDate, 0),
		IconPNG:      icon,
		Payload:      payload,
		TitleID:      mustTitleID(id),
		TitleVersion: version,
		Banner:       officialBanner(app.Slug),
	})
	if err != nil {
		return fmt.Errorf("build channel: %w", err)
	}
	manifest, err := channelpkg.Publish(wad, s.channelsRoot, app.Slug, id)
	if err != nil {
		return fmt.Errorf("publish channel: %w", err)
	}
	log.Printf("channel %s: ready, %d bytes, version %d, took %s", id, len(wad), manifest.Version, time.Since(started).Round(time.Second))
	return nil
}

// buildFlashChannel injects a catalog Flash movie into the operator-supplied
// official Flash runtime WAD and publishes it as a fakesigned Wii channel.
func (s *storefront) buildFlashChannel(ctx context.Context, app catalogApp, id string, started time.Time) error {
	swf, err := s.flashMovie(ctx, app)
	if err != nil {
		return err
	}
	template, err := s.flashTemplate(ctx)
	if err != nil {
		return err
	}
	set := app.FlashSettings
	buttons, err := flashpkg.Buttons(set.Buttons)
	if err != nil {
		return fmt.Errorf("Flash settings: %w", err)
	}
	files, err := s.flashFiles(set.Files)
	if err != nil {
		return fmt.Errorf("Flash files: %w", err)
	}
	icon := s.iconFor(ctx, app)
	version := synthVersion(app)

	wad, err := flashpkg.Inject(flashpkg.Options{
		Template:       template,
		SWF:            swf,
		TitleID:        mustTitleID(id),
		TitleVersion:   version,
		Region:         0xffff, // the base's (channels are not region-checked)
		Name:           app.Name,
		Author:         app.Author,
		Description:    app.Description.Short,
		Category:       app.Category,
		ReleaseDate:    time.Unix(app.ReleaseDate, 0),
		IconPNG:        icon,
		DisplayVersion: app.Version,
		Assets:         files,
		Zoom:           set.Zoom,
		Mouse:          true,
		Quality:        set.quality(),
		SharedObject:   len(set.Saves) > 0,
		Saves:          set.Saves,
		Keymap:         buttons,
	})
	if err != nil {
		return fmt.Errorf("inject Flash channel: %w", err)
	}
	manifest, err := channelpkg.Publish(wad, s.channelsRoot, app.Slug, id)
	if err != nil {
		return fmt.Errorf("publish Flash channel: %w", err)
	}
	log.Printf("channel %s: ready (Flash), %d bytes, version %d, took %s", id, len(wad), manifest.Version, time.Since(started).Round(time.Second))
	return nil
}

// buildRecipeChannel fetches the pinned NUS base title and applies its
// WiiLink or Wiimmfi recipe without storing a prebuilt patched WAD.
func (s *storefront) buildRecipeChannel(ctx context.Context, app catalogApp, id string, recipe wadpatch.Recipe, started time.Time) error {
	title, err := wadpatch.Build(ctx, s.installs.client, recipe)
	if err != nil {
		return fmt.Errorf("build patched title (%s): %w", recipe.ID, err)
	}
	manifest, err := channelpkg.PublishRecipe(title, s.channelsRoot, strings.ToLower(id), recipe.ID)
	if err != nil {
		return fmt.Errorf("publish patched title (%s): %w", recipe.ID, err)
	}
	log.Printf("channel %s: ready (recipe %s), %d contents, version %d, took %s",
		id, recipe.ID, len(manifest.Contents), manifest.Version, time.Since(started).Round(time.Second))
	return nil
}

// buildLicensedChannel imports a real retail Wii Shop WAD from its external
// host (mariocube) the first time it is downloaded. Shroombrew does not host
// these files; it fetches them on demand and caches the split package under
// ./channels/<titleid>/, which the console's native CCS/ECS download serves.
func (s *storefront) buildLicensedChannel(ctx context.Context, app catalogApp, id string, started time.Time) error {
	u, err := approvedPackageURL(app.URL.Zip)
	if err != nil {
		return err
	}
	if strings.HasSuffix(strings.ToLower(u.Path), ".zip") {
		return s.buildLicensedZipChannel(ctx, app, id, u, started)
	}
	if err := os.MkdirAll(s.channelsRoot, 0755); err != nil {
		return err
	}
	// Song packs are over 100 MB: straight to disk, not into memory.
	wad, err := os.CreateTemp(s.channelsRoot, ".download-*.wad")
	if err != nil {
		return err
	}
	defer os.Remove(wad.Name())
	defer wad.Close()
	size, err := fetchFile(ctx, s.installs.client, u.String(), wad, maxInstallBytes+1<<20)
	if err != nil {
		return fmt.Errorf("download licensed WAD: %w", err)
	}
	manifest, err := channelpkg.ImportChannelFile(wad.Name(), s.channelsRoot, strings.ToLower(id))
	if err != nil {
		return fmt.Errorf("import licensed WAD: %w", err)
	}
	log.Printf("channel %s: ready (licensed WAD), %d bytes, version %d, took %s", id, size, manifest.Version, time.Since(started).Round(time.Second))
	return nil
}

// buildLicensedZipChannel handles MarioCube COPY_TO_SD forwarder ZIPs (such as
// Super FX SNES games packaged with Snes9x TX): it strips COPY_TO_SD/, skips
// WAD/ and README files, validates apps/<slug>/boot.dol, and packs the app into
// a self-unpacking Shroombrew channel WAD on demand without hosting ROMs.
func (s *storefront) buildLicensedZipChannel(ctx context.Context, app catalogApp, id string, u *url.URL, started time.Time) error {
	if !channelpkg.ValidSDApp(app.Slug) {
		return fmt.Errorf("invalid SD app slug %q", app.Slug)
	}
	raw, err := fetchBytes(ctx, s.installs.client, u.String(), channelpkg.MaxPayload)
	if err != nil {
		return fmt.Errorf("download forwarder ZIP: %w", err)
	}
	payload, zipIcon, err := repackCopyToSDZip(raw, app.Slug)
	if err != nil {
		return fmt.Errorf("repack forwarder ZIP: %w", err)
	}
	archive, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return fmt.Errorf("validate repacked ZIP: %w", err)
	}
	if _, err := readInstallArchive(archive, "", app.Slug); err != nil {
		return fmt.Errorf("validate repacked ZIP: %w", err)
	}
	icon := zipIcon
	if len(icon) == 0 {
		icon = s.iconFor(ctx, app)
	}
	wad, err := channelpkg.BuildChannel(channelpkg.Channel{
		Slug:         app.Slug,
		Name:         app.Name,
		Author:       app.Author,
		Version:      app.Version,
		Description:  app.Description.Short,
		Category:     app.Category,
		ReleaseDate:  time.Unix(app.ReleaseDate, 0),
		IconPNG:      icon,
		Payload:      payload,
		TitleID:      mustTitleID(id),
		TitleVersion: synthVersion(app),
		Banner:       officialBanner(app.Slug),
	})
	if err != nil {
		return fmt.Errorf("build forwarder channel: %w", err)
	}
	manifest, err := channelpkg.Publish(wad, s.channelsRoot, app.Slug, id)
	if err != nil {
		return fmt.Errorf("publish forwarder channel: %w", err)
	}
	log.Printf("channel %s: ready (MarioCube forwarder ZIP), %d bytes, version %d, took %s", id, len(wad), manifest.Version, time.Since(started).Round(time.Second))
	return nil
}

// repackCopyToSDZip extracts files under COPY_TO_SD/ (skipping WAD/ and empty
// dirs) into a clean SD-root ZIP suitable for readInstallArchive and the
// Shroombrew forwarder. If apps/<slug>/icon.png is present, it is returned too.
func repackCopyToSDZip(raw []byte, slug string) ([]byte, []byte, error) {
	return repackPrefixedZip(raw, "COPY_TO_SD/", slug, true)
}

func hasSDCardPrefix(archive *zip.Reader, slug string) bool {
	for _, f := range archive.File {
		if f.Name == "sd-card/apps/"+slug+"/boot.dol" || f.Name == "sd-card/apps/"+slug+"/boot.elf" {
			return true
		}
	}
	return false
}

func repackPrefixedZip(raw []byte, prefix, slug string, skipWAD bool) ([]byte, []byte, error) {
	src, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, nil, err
	}
	var buf bytes.Buffer
	dst := zip.NewWriter(&buf)
	var icon []byte
	var copied int64
	wantIcon := strings.ToLower("apps/" + slug + "/icon.png")
	prefixLow := strings.ToLower(prefix)
	for _, f := range src.File {
		if f.FileInfo().IsDir() || !f.FileInfo().Mode().IsRegular() {
			continue
		}
		name := strings.ReplaceAll(f.Name, "\\", "/")
		low := strings.ToLower(name)
		if !strings.HasPrefix(low, prefixLow) {
			continue
		}
		rel := name[len(prefix):]
		relLow := strings.ToLower(rel)
		if rel == "" || (skipWAD && strings.HasPrefix(relLow, "wad/")) {
			continue
		}
		rel, err = safeInstallPath(fatNameChars.Replace(rel))
		if err != nil {
			return nil, nil, err
		}
		if f.UncompressedSize64 > uint64(maxExtractedBytes-copied) {
			return nil, nil, errors.New("repacked package exceeds size limit")
		}
		in, err := f.Open()
		if err != nil {
			return nil, nil, err
		}
		data, err := io.ReadAll(io.LimitReader(in, int64(f.UncompressedSize64)+1))
		in.Close()
		if err != nil || int64(len(data)) != int64(f.UncompressedSize64) {
			return nil, nil, errors.New("could not read ZIP entry")
		}
		copied += int64(len(data))
		if strings.ToLower(rel) == wantIcon && len(data) <= 1<<20 {
			icon = data
		}
		hdr := &zip.FileHeader{
			Name:     rel,
			Method:   zip.Deflate,
			Modified: f.Modified,
		}
		w, err := dst.CreateHeader(hdr)
		if err != nil {
			return nil, nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, nil, err
		}
	}
	if err := dst.Close(); err != nil {
		return nil, nil, err
	}
	if copied == 0 {
		return nil, nil, errors.New("no COPY_TO_SD files found in archive")
	}
	return buf.Bytes(), icon, nil
}

// flashTemplate returns the operator-supplied official Flash runtime WAD. Its
// path is configured with SHROOMBREW_FLASH_TEMPLATE (default ./flash-template.wad).
//
// Without one, the shop uses Back to Nature, the catalogue's own Flash
// WiiWare title: its WAD is fetched once from the catalogue's (approved)
// source, the same as a console's download of it, and kept at that path.
func (s *storefront) flashTemplate(ctx context.Context) ([]byte, error) {
	flashBaseMu.Lock()
	defer flashBaseMu.Unlock()
	data, err := os.ReadFile(s.flashTemplatePath)
	if err == nil {
		return data, nil
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("Flash base WAD (%s) could not be read: %w", s.flashTemplatePath, err)
	}
	base, ok := s.bySlug[flashBaseSlug]
	if !ok {
		return nil, fmt.Errorf("Flash base WAD (%s) is missing and %s is not in the catalogue", s.flashTemplatePath, flashBaseSlug)
	}
	u, err := approvedPackageURL(base.URL.Zip)
	if err != nil {
		return nil, fmt.Errorf("Flash base %s: %w", flashBaseSlug, err)
	}
	data, err = fetchBytes(ctx, s.installs.client, u.String(), 64<<20)
	if err != nil {
		return nil, fmt.Errorf("download the Flash base (%s): %w", flashBaseSlug, err)
	}
	tmp := s.flashTemplatePath + ".part"
	if err = os.WriteFile(tmp, data, 0o644); err == nil {
		err = os.Rename(tmp, s.flashTemplatePath)
	}
	if err != nil {
		os.Remove(tmp)
		log.Printf("flash base: could not keep %s: %v", s.flashTemplatePath, err)
	} else {
		log.Printf("flash base: %s fetched (%d bytes)", flashBaseSlug, len(data))
	}
	return data, nil
}

// flashBaseSlug is the catalogue's Flash WiiWare title used as the base.
const flashBaseSlug = "back-to-nature"

var flashBaseMu sync.Mutex

// flashLocalSWF is a movie kept on the server (flash/<name>.swf beside the
// catalogue), written in flash.json as "zip": "flash/<name>.swf".
var flashLocalSWF = regexp.MustCompile(`^flash/[A-Za-z0-9][A-Za-z0-9._-]{0,80}\.swf$`)

// flashMovie reads a Flash title's movie: from the server's flash/ folder,
// or from an approved download source.
func (s *storefront) flashMovie(ctx context.Context, app catalogApp) ([]byte, error) {
	if flashLocalSWF.MatchString(app.URL.Zip) {
		data, err := os.ReadFile(filepath.Join(s.flashRoot, strings.TrimPrefix(app.URL.Zip, "flash/")))
		if err != nil {
			return nil, fmt.Errorf("Flash movie: %w", err)
		}
		return data, nil
	}
	u, err := approvedPackageURL(app.URL.Zip)
	if err != nil {
		return nil, err
	}
	data, err := fetchBytes(ctx, s.installs.client, u.String(), flashFetchLimit)
	if err != nil {
		return nil, fmt.Errorf("download Flash movie: %w", err)
	}
	return data, nil
}

// iconFor prefers the icon already served by the shop, then the catalog URL.
func (s *storefront) iconFor(ctx context.Context, app catalogApp) []byte {
	if data, err := os.ReadFile(filepath.Join(s.iconsRoot, app.Slug+".png")); err == nil && len(data) <= 1<<20 {
		return data
	}
	if app.URL.Icon == "" {
		return nil
	}
	u, err := approvedPackageURL(app.URL.Icon)
	if err != nil {
		return nil
	}
	data, err := fetchBytes(ctx, s.installs.client, u.String(), 1<<20)
	if err != nil {
		log.Printf("channel %s: icon: %v", app.Slug, err)
		return nil
	}
	return data
}

// fetchFile downloads address into file and returns its size.
func fetchFile(ctx context.Context, client *http.Client, address string, file *os.File, limit int64) (int64, error) {
	var size int64
	_, err := wadpatch.Retry(ctx, func() ([]byte, error) {
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		if err := file.Truncate(0); err != nil {
			return nil, err
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
		if err != nil {
			return nil, err
		}
		response, err := client.Do(request)
		if err != nil {
			return nil, &wadpatch.SourceError{Err: err}
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return nil, &wadpatch.SourceError{Status: response.StatusCode, Err: fmt.Errorf("source returned %s", response.Status)}
		}
		if response.ContentLength > limit {
			return nil, errors.New("package exceeds size limit")
		}
		size, err = io.Copy(file, io.LimitReader(response.Body, limit+1))
		var disk *os.PathError
		if errors.As(err, &disk) {
			return nil, err
		}
		if err != nil {
			return nil, &wadpatch.SourceError{Err: err}
		}
		if size > limit {
			return nil, errors.New("package exceeds size limit")
		}
		return nil, nil
	})
	return size, err
}

func fetchBytes(ctx context.Context, client *http.Client, address string, limit int64) ([]byte, error) {
	return wadpatch.Retry(ctx, func() ([]byte, error) { return fetchOnce(ctx, client, address, limit) })
}

func fetchOnce(ctx context.Context, client *http.Client, address string, limit int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, &wadpatch.SourceError{Err: err}
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, &wadpatch.SourceError{Status: response.StatusCode, Err: fmt.Errorf("source returned %s", response.Status)}
	}
	if response.ContentLength > limit {
		return nil, errors.New("package exceeds size limit")
	}
	data, err := wadpatch.ReadSized(response.Body, response.ContentLength, limit)
	if err != nil {
		return nil, &wadpatch.SourceError{Err: err}
	}
	if int64(len(data)) > limit {
		return nil, errors.New("package exceeds size limit")
	}
	return data, nil
}

func mustTitleID(id string) uint64 {
	var value uint64
	for _, r := range strings.ToLower(id) {
		value <<= 4
		switch {
		case r >= '0' && r <= '9':
			value |= uint64(r - '0')
		case r >= 'a' && r <= 'f':
			value |= uint64(r-'a') + 10
		}
	}
	return value
}
