package main

// Catalog thumbnails. The archived shop keeps a title's artwork among the
// numbered files in site/oss/ccs/<titleId>/. The number is not fixed: for
// many titles FFFD0000 is the manual ZIP and the icon is FFFD0001 (or later),
// so the resolver scans the folder and picks the best icon image instead of
// trusting one filename. A title with no archived artwork falls back to a
// regional variant, then to another release of the same title, and finally to
// a generated tile, so no catalog row shows a broken image.

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	drawx "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type shopIcon struct {
	path string
	mime string
}

// iconsDir is where pre-rendered homebrew PNGs live.
func (s *storefront) iconsDir() string {
	if s != nil && s.iconsRoot != "" {
		return s.iconsRoot
	}
	return "./icons"
}

// shopIconFor resolves the thumbnail for app, memoized per storefront. ok is
// false when the catalog has no archived artwork, in which case callers can
// use placeholderIcon.
func (s *storefront) shopIconFor(app catalogApp) (shopIcon, bool) {
	if s != nil {
		s.iconMu.Lock()
		if s.iconCache == nil {
			s.iconCache = make(map[string]shopIcon)
		}
		if ic, ok := s.iconCache[app.Slug]; ok {
			s.iconMu.Unlock()
			return ic, ic.path != ""
		}
		s.iconMu.Unlock()
	}
	ic, ok := s.resolveShopIcon(app)
	if s != nil {
		s.iconMu.Lock()
		s.iconCache[app.Slug] = ic
		s.iconMu.Unlock()
	}
	return ic, ok
}

func (s *storefront) resolveShopIcon(app catalogApp) (shopIcon, bool) {
	if ic, ok := s.ownShopIcon(app); ok {
		return ic, true
	}
	if !app.Licensed {
		return s.fetchHomebrewIcon(app)
	}
	for _, v := range app.Variants {
		if ic, ok := ccsShopIcon(v.TitleID); ok {
			return ic, true
		}
	}
	// Some releases share a title with a sibling that does have artwork
	// (region splits, bundled/standalone versions, base game and add-on).
	key := iconNameKey(app.Name)
	for _, other := range s.apps {
		if other.Slug == app.Slug || iconNameKey(other.Name) != key {
			continue
		}
		if ic, ok := s.ownShopIcon(other); ok {
			return ic, true
		}
	}
	return shopIcon{}, false
}

// ownShopIcon is a title's own artwork: its homebrew PNG, or the best image
// in its archived shop folder.
func (s *storefront) ownShopIcon(app catalogApp) (shopIcon, bool) {
	png := filepath.Join(s.iconsDir(), app.Slug+".png")
	if info, err := os.Stat(png); err == nil && !info.IsDir() && info.Size() > 0 {
		return shopIcon{path: png, mime: "image/png"}, true
	}
	if app.Licensed {
		return ccsShopIcon(classicTitleIDForApp(app))
	}
	return shopIcon{}, false
}

// shopCCSRoot is the archived shop contents tree; a variable so tests can
// point it at a fixture.
var shopCCSRoot = filepath.Join("site", "oss", "ccs")

// ccsShopIcon picks the best icon image from a title's archived shop folder.
// Manuals are ZIPs and screenshots can be much larger, so candidates are
// scored: an actual 96x72 (or 160x120) GIF wins, then other small images.
func ccsShopIcon(titleID string) (shopIcon, bool) {
	return ccsShopIconAt(shopCCSRoot, titleID)
}

func ccsShopIconAt(root, titleID string) (shopIcon, bool) {
	id := strings.ToUpper(strings.TrimSpace(titleID))
	if len(id) != 16 {
		return shopIcon{}, false
	}
	dir := filepath.Join(root, id)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return shopIcon{}, false
	}
	var best shopIcon
	bestScore, bestSize := -1, int64(0)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || info.Size() == 0 || info.Size() > 200<<10 {
			continue
		}
		p := filepath.Join(dir, e.Name())
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		var head [64]byte
		n, _ := io.ReadFull(f, head[:])
		f.Close()
		if n < 12 {
			continue
		}
		mime, w, h, ok := iconImageKind(head[:n])
		if !ok {
			continue
		}
		score := 0
		switch mime {
		case "image/gif":
			score += 40
		case "image/png":
			score += 30
		case "image/jpeg":
			score += 20
		default:
			score += 10
		}
		switch {
		case w == 96 && h == 72:
			score += 50
		case w == 160 && h == 120:
			score += 40
		case w > 0 && h > 0 && float64(w)/float64(h) >= 0.9 && float64(w)/float64(h) <= 1.8:
			score += 10
		}
		if info.Size() <= 30<<10 {
			score += 5
		}
		if score > bestScore || (score == bestScore && info.Size() < bestSize) {
			best = shopIcon{path: p, mime: mime}
			bestScore, bestSize = score, info.Size()
		}
	}
	return best, bestScore >= 0
}

// iconImageKind recognizes the image formats the shop archived, returning its
// MIME type and pixel size. Debugging headers are cheap and let the resolver
// ignore ZIP manuals disguised as icons.
func iconImageKind(b []byte) (mime string, w, h int, ok bool) {
	switch {
	case len(b) >= 10 && (string(b[:6]) == "GIF89a" || string(b[:6]) == "GIF87a"):
		return "image/gif", int(binary.LittleEndian.Uint16(b[6:8])), int(binary.LittleEndian.Uint16(b[8:10])), true
	case len(b) >= 24 && bytes.Equal(b[:8], []byte("\x89PNG\r\n\x1a\n")):
		return "image/png", int(binary.BigEndian.Uint32(b[16:20])), int(binary.BigEndian.Uint32(b[20:24])), true
	case len(b) >= 26 && b[0] == 'B' && b[1] == 'M':
		w = int(int32(binary.LittleEndian.Uint32(b[18:22])))
		h = int(int32(binary.LittleEndian.Uint32(b[22:26])))
		if w < 0 {
			w = -w
		}
		if h < 0 {
			h = -h
		}
		return "image/bmp", w, h, true
	case len(b) >= 4 && b[0] == 0xFF && b[1] == 0xD8:
		w, h = jpegIconSize(b)
		return "image/jpeg", w, h, true
	}
	return "", 0, 0, false
}

// jpegIconSize finds the SOF frame header in the first bytes of a JPEG.
func jpegIconSize(b []byte) (int, int) {
	i := 2
	for i+3 < len(b) {
		if b[i] != 0xFF {
			i++
			continue
		}
		for i < len(b) && b[i] == 0xFF {
			i++
		}
		if i >= len(b) {
			return 0, 0
		}
		marker := b[i]
		i++
		if marker == 0xD8 || marker == 0xD9 || (marker >= 0xD0 && marker <= 0xD7) {
			continue
		}
		if i+1 >= len(b) {
			return 0, 0
		}
		segLen := int(binary.BigEndian.Uint16(b[i : i+2]))
		if segLen < 2 {
			return 0, 0
		}
		if marker >= 0xC0 && marker <= 0xCF && marker != 0xC4 && marker != 0xC8 && marker != 0xCC {
			if i+7 > len(b) {
				return 0, 0
			}
			h := int(binary.BigEndian.Uint16(b[i+3 : i+5]))
			w := int(binary.BigEndian.Uint16(b[i+5 : i+7]))
			return w, h
		}
		i += segLen
	}
	return 0, 0
}

// iconNameKey matches releases of the same title across punctuation and
// symbols, mirroring the welcome page's name matching.
func iconNameKey(name string) string {
	n := strings.NewReplacer("™", "", "®", "", "©", "").Replace(name)
	n = strings.ReplaceAll(strings.ToLower(n), "&", " and ")
	return strings.TrimSpace(welcomeNonAlnum.ReplaceAllString(n, " "))
}

// ---- generated placeholder tiles ----

var (
	placeholderMu    sync.Mutex
	placeholderFaces = map[float64]font.Face{}
	placeholderCache sync.Map // slug -> []byte
	flashLogoOnce    sync.Once
	flashLogo        image.Image
)

func placeholderIcon(app catalogApp) []byte {
	if v, ok := placeholderCache.Load(app.Slug); ok {
		return v.([]byte)
	}
	data := drawPlaceholder(app)
	placeholderCache.Store(app.Slug, data)
	return data
}

// drawPlaceholder is the tile of a title without a picture: its name in the
// shop's blue on white, like the shop's own buttons. Flash games get the Flash
// logo.
func drawPlaceholder(app catalogApp) []byte {
	placeholderMu.Lock() // a font.Face cannot be shared
	defer placeholderMu.Unlock()
	const w, h = 192, 144
	blue := color.RGBA{0x34, 0xBE, 0xED, 255}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{blue}, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(3, 3, w-3, h-3), image.White, image.Point{}, draw.Src)
	if strings.EqualFold(app.Category, "flash") {
		loadFlashLogo()
	}
	if strings.EqualFold(app.Category, "flash") && flashLogo != nil {
		b := flashLogo.Bounds()
		scale := min(float64(w)*0.8/float64(b.Dx()), float64(h)*0.8/float64(b.Dy()), 1)
		dw, dh := int(float64(b.Dx())*scale), int(float64(b.Dy())*scale)
		drawx.CatmullRom.Scale(img, image.Rect((w-dw)/2, (h-dh)/2, (w+dw)/2, (h+dh)/2), flashLogo, b, draw.Over, nil)
	} else {
		for _, size := range []float64{30, 24, 19, 15} {
			face := placeholderFaceFor(size)
			if face == nil {
				break
			}
			lines, fits := wrapName(app.Name, face, w-24)
			lineH := face.Metrics().Height.Ceil()
			if size > 15 && (!fits || len(lines)*lineH > h-20) {
				continue
			}
			if most := (h - 20) / lineH; len(lines) > most {
				lines = lines[:most]
			}
			drawer := &font.Drawer{Dst: img, Src: image.NewUniform(blue), Face: face}
			y := (h-len(lines)*lineH)/2 + face.Metrics().Ascent.Ceil()
			for _, line := range lines {
				drawer.Dot = fixed.P((w-drawer.MeasureString(line).Ceil())/2, y)
				drawer.DrawString(line)
				y += lineH
			}
			break
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

// wrapName breaks a name into lines of at most width pixels. fits is false
// when a single word is wider than that.
func wrapName(name string, face font.Face, width int) (lines []string, fits bool) {
	fits = true
	line := ""
	for _, word := range strings.Fields(name) {
		if font.MeasureString(face, word).Ceil() > width {
			fits = false
		}
		next := strings.TrimSpace(line + " " + word)
		if line != "" && font.MeasureString(face, next).Ceil() > width {
			lines = append(lines, line)
			next = word
		}
		line = next
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines, fits
}

func loadFlashLogo() {
	flashLogoOnce.Do(func() {
		// icons/ in local development, /opt/shroombrew/icons/ on the server
		paths := []string{"icons/flash.png", "/opt/shroombrew/icons/flash.png"}
		for _, p := range paths {
			f, err := os.Open(p)
			if err != nil {
				continue
			}
			defer f.Close()
			img, err := png.Decode(f)
			if err == nil {
				flashLogo = img
				return
			}
		}
	})
}

func placeholderFaceFor(size float64) font.Face {
	if face, ok := placeholderFaces[size]; ok {
		return face
	}
	f, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil
	}
	placeholderFaces[size] = face
	return face
}

// fetchHomebrewIcon gets a homebrew app's picture from the Open Shop Channel.
// The daily update adds new apps to the catalogue without one, so it is
// fetched the first time it is needed and kept.
func (s *storefront) fetchHomebrewIcon(app catalogApp) (shopIcon, bool) {
	u, err := url.Parse(app.URL.Icon)
	if err != nil || u.Scheme != "https" || u.Host != "hbb1.oscwii.org" || u.User != nil || !safeSlug.MatchString(app.Slug) {
		return shopIcon{}, false
	}
	root := s.channelsRoot
	if root == "" {
		root = "./channels"
	}
	file := filepath.Join(root, ".icons", app.Slug+".png")
	icon := shopIcon{path: file, mime: "image/png"}
	if info, err := os.Stat(file); err == nil && info.Size() > 0 {
		return icon, true
	}
	res, err := homebrewIconClient.Get(u.String())
	if err != nil {
		return shopIcon{}, false
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 512<<10))
	if err != nil || res.StatusCode != http.StatusOK {
		return shopIcon{}, false
	}
	if cfg, err := png.DecodeConfig(bytes.NewReader(data)); err != nil || cfg.Width > 1024 || cfg.Height > 1024 {
		return shopIcon{}, false
	}
	if os.MkdirAll(filepath.Dir(file), 0o755) != nil || os.WriteFile(file+".new", data, 0o644) != nil || os.Rename(file+".new", file) != nil {
		return shopIcon{}, false
	}
	return icon, true
}

var homebrewIconClient = &http.Client{Timeout: 8 * time.Second}
