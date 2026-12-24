package main

// Browsers and consoles see the same shop, but not always the same files. On
// 2026-12-23 the pages were rebuilt on Nintendo's dump, which is what a Wii
// needs: it brings its own font and its own ec and wiiShop objects. In a browser
// the older set looked right and the rebuilt one did not, so browsers get the
// older files from ./site-browser, on both addresses. (W_02 is not among them:
// its text now comes from the server the way the rebuilt page asks for it.) What is not in there, and
// everything a console asks for, comes from ./site.

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var browserSiteRoot = filepath.Join(filepath.Dir(nathanSiteRoot), "site-browser")

// browserSiteFile returns the browser's own copy of an /oss/ file, or "".
// filePath has already been cleaned by classicSiteHandler.
func browserSiteFile(r *http.Request, filePath string) string {
	// The gift screens only exist in the rebuilt set and ask for its scripts
	// with ?now=1 (browserPage).
	if isWiiClient(r) || !strings.HasPrefix(filePath, "/oss/") || strings.Contains(filePath, "..") ||
		giftPages[filePath] || r.URL.Query().Get("now") == "1" {
		return ""
	}
	file := filepath.Join(browserSiteRoot, filepath.FromSlash(strings.TrimPrefix(filePath, "/")))
	if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
		return ""
	}
	return file
}

// browserFont declares the font every Wii has built in. Without it a browser
// used another one, and the dotted rules, which are text, moved.
const browserFont = `<style type="text/css">@font-face{font-family:"Wii NTLG PGothic JPN Regular";src:url(/oss/serv/font2.ttf);font-display:block}</style>`

var sharedShopScript = regexp.MustCompile(`(/oss/oss/common/js/+[A-Za-z_]+\.js)"`)

func browserPage(text, filePath string) string {
	if !strings.Contains(text, "font2.ttf") {
		text = strings.Replace(text, "</title>", "</title>"+browserFont, 1)
	}
	text = strings.Replace(text, "</title>", "</title>"+previewLook, 1)
	if giftPages[filePath] {
		text = sharedShopScript.ReplaceAllString(text, `$1?now=1"`)
	}
	return text
}
