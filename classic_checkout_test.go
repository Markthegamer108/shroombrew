package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The archived classic site still has the WiiMart-era checkout pages with
// hardcoded demo title IDs, a retired download URL and an unguarded
// parent.download call. classicSiteHandler repairs them at serve time so a
// deploy does not depend on syncing those pages into the site directory.
func TestClassicSiteRewritesLegacyCheckoutPages(t *testing.T) {
	oldRoot := nathanSiteRoot
	root := t.TempDir()
	nathanSiteRoot = root
	t.Cleanup(func() { nathanSiteRoot = oldRoot })
	pageDir := filepath.Join(root, "oss", "serv")
	cssDir := filepath.Join(root, "oss", "oss", "common", "css")
	for _, dir := range []string{pageDir, cssDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Old WiiMart geometry in the site tree must be replaced by the corrected
	// stylesheet embedded in the binary.
	oldCSS := `#line01 { position:absolute; left:0; top:59px; width:608px; height:10px; }`
	if err := os.WriteFile(filepath.Join(cssDir, "oss.css"), []byte(oldCSS), 0o644); err != nil {
		t.Fatal(err)
	}
	pages := map[string]string{
		"B_05.html": `<html><head><title>B_05</title></head><body><script>
var titleId = '000100014A414A45';
var titleSize = '17006592';
var titleTmdSize = '2528';
var latestVersion = parseInt('1');
function statusOfGift(){ var titleId = '000100014A414A45'; }
function showPurchasePage(){ onBuyButtonPressed('000100014A414A45', ''); }
function initPage(){
  game = games[0];
  document.getElementById("BuyAnchor").href = "javascript:onBuyButtonPressed('000100014A414A45', '')";
  document.getElementById("ControlAnchor").href = "javascript:onControlButtonPressed('" + game.id + "')";
}
</script>
<a id="BuyAnchor" href="javascript:onBuyButtonPressed('000100014A414A45', '')">
<a id="ControlAnchor" href="javascript:onControlButtonPressed('000100014A414A45')">
<a id="SDAnchor" href="javascript:onSDButtonPressed('000100014A414A45', '', redownloadFlagExt)">
</body></html>`,
		"B_08.html": `<html><head></head><body><script>
function initPage(){
  var game = games[0];
  setUnderButtonR(true, "OK", "javascript:showPage('B_28.html?titleId=0001000577585245&itemId=&SD=')", "snd.playSE(cSE_Decide)");
}
</script></body></html>`,
		"B_09.html": `<html><head></head><body><script>
var titleId = '0001000157414945';
var titleSize = '39763968';
var titleTmdSize = '2420';
var latestVersion = parseInt('1');
function initPage(){
  var game = games[0];
  setUnderButtonL(true, 'Later', "javascript:goGiftNext('0001000157414945')", "wiiCancelSound()");
  setUnderButtonL(true, 'Now', "javascript:showPage('B_10.html?SD=N&titleId=0001000157414945')", "wiiSelectSound()");
  setUnderButtonL(true, 'Now', "javascript:showPage('B_10.html?SD=Y&titleId=0001000157414945')", "wiiSelectSound()");
  var downloadlink = "";
  if (game.link == "" || game.link == "http://wiishopchannel.net/nogame") {
    downloadlink = "http://wiishopchannel.net/nogame?" + game.id + "." + parent.region;
  } else {
    if (game.link.startsWith("http")) { downloadlink = game.link; } else { downloadlink = "https://docs.google.com/uc?id=" + game.link + "&export=download"; }
  }
  document.getElementById("title1").innerHTML = game.title1;
}
</script>
<a id="NANDAnchor" href="javascript:onNANDButtonPressed('0001000157414945', '', redownloadFlagExt)">
<a id="SDAnchor" href="javascript:onSDButtonPressed('0001000157414945', '', redownloadFlagExt)">
</body></html>`,
		"B_10.html": `<html><head></head><body><script>
var titleId = '0001000157414945';
var titleSize = '39763968';
var titleTmdSize = '2420';
var latestVersion = parseInt('1');
function launchTitle(){
  showPage('B_13.html?titleId=0001000157414945');
  goGiftNext('0001000157414945');
}
function initPage(){
  game = games[0];
  document.getElementById("title1").innerHTML = game.title1;
  parent.download(parseInt(game.size / 33938));
}
function doPurchase(){ downloadTitle('0001000157414945'); }
</script></body></html>`,
	}
	for name, html := range pages {
		if err := os.WriteFile(filepath.Join(pageDir, name), []byte(html), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := testShop(t)
	h := s.classicSiteHandler(http.NotFoundHandler())
	fetch := func(path string) string {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("User-Agent", "Wii Shop Channel/21.0(A)")
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("%s: status %d: %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}

	demos := []string{"000100014A414A45", "0001000577585245", "0001000157414945"}
	checkPage := func(path string, contains ...string) string {
		body := fetch(path)
		for _, demo := range demos {
			if strings.Contains(body, demo) {
				t.Errorf("%s still contains demo title ID %s", path, demo)
			}
		}
		for _, want := range contains {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %q", path, want)
			}
		}
		return body
	}

	// The extensionless copy takes the same rewrite path.
	b05 := checkPage("/oss/serv/B_05", "titleId = game.id", "titleManager = new TitleManager(titleId, titleSize, titleTmdSize, latestVersion)",
		"onBuyButtonPressed(titleId, '')", "onControlButtonPressed(titleId)", "onSDButtonPressed(titleId, '', redownloadFlagExt)")
	if !strings.Contains(b05, "var titleTmdSize = '';") {
		t.Error("B_05 keeps the demo TMD size")
	}

	checkPage("/oss/serv/B_08.html", `titleId=" + game.id + "&itemId=&SD=')`)

	b09 := checkPage("/oss/serv/B_09.html", "titleId = game.id", `downloadlink = "/oss/serv/B_10.html?SD=N&titleId=" + game.id;`,
		"goGiftNext(titleId)", "showPage('B_10.html?SD=N&titleId=' + titleId)", "showPage('B_10.html?SD=Y&titleId=' + titleId)",
		"onNANDButtonPressed(titleId, '', redownloadFlagExt)", "onSDButtonPressed(titleId, '', redownloadFlagExt)")
	if strings.Contains(b09, `/nogame?`) || strings.Contains(b09, "docs.google.com") {
		t.Error("B_09 still points the download at the retired WiiMart or Google Drive URL")
	}

	b10 := checkPage("/oss/serv/B_10.jsp", "titleId = game.id", "typeof parent.download === 'function'",
		"goGiftNext(titleId)", "downloadTitle(titleId)")
	if strings.Contains(b10, "B_13") {
		t.Error("B_10 still opens the Health & Safety screen after a download")
	}

	css := fetch("/oss/oss/common/css/oss.css")
	if !strings.Contains(css, "left:4px;") || strings.Contains(css, "width:608px;") {
		t.Errorf("classic oss.css was not replaced with the authentic rule geometry")
	}
}
