package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The archived classic site ships WiiMart's desktop copies of the shared
// scripts. On a console classicSiteHandler must restore the console behavior:
// numeric sound-effect ids, the EC session guard, device/title queries for
// space and ownership checks, and the native shop/keyboard constructors. The
// pages request most scripts with a double slash
// (/oss/oss/common/js//sound.js), so the override must match the cleaned path.
func TestClassicSiteRestoresWiiSharedScripts(t *testing.T) {
	oldRoot := nathanSiteRoot
	root := t.TempDir()
	nathanSiteRoot = root
	t.Cleanup(func() { nathanSiteRoot = oldRoot })
	jsDir := filepath.Join(root, "oss", "oss", "common", "js")
	if err := os.MkdirAll(jsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"sound.js": `var cSE_Forcus = "cSE_Forcus"; var snd = new wiiSound();`,
		"oss.js": `var ec = new ECommerceInterface ();
function ecSupportsSession()
{
    return true; //idk what this is but it seems to work fine
    //return ("setSessionValue" in ec && "getSessionValue" in ec);
}
function gotoPage(url) { parent.goto(url); }
`,
		"title_manager.js": `TitleManager = function(titleId) {
    this.refreshDeviceInfo = function()
    {
        /*_deviceInfo = ec.getDeviceInfo();
        if ( typeof _deviceInfo == "object" )
        {
            _allBlocks  = new Blocks( _deviceInfo.totalBlocks, _deviceInfo.usedBlocks );
        }*/
    };
    this.refreshTitleInfo = function()
    {
        /*_titleInfo = ec.getTitleInfo( titleId );
        if ( typeof _titleInfo == "object" )
        {
            _currentTitleBlocks  = _getCurrentTitleBlocks();
        }*/
    };
};`,
		"shopsd.js": `function nonSDSupport()
{
    var nonSDSupport = false;
    /*var r = ec.getDeviceInfo();
    if (typeof(r) == "object") {
        if (r.country == 'TW') {
            nonSDSupport = true;
        }
    }*/
    return nonSDSupport;
}`,
		"buttons.js": `function setUnderButtonL(show, text, link, onclick)
{
    setButtonLink("underlinkL", link);
	  if (onclick != null && onclick.indexOf("B_10") !== -1) {
	    document.getElementById("underlinkL").target = "_blank";
	  }
}`,
		"shop.js":     `//var shop = new wiiShop() ;`,
		"keyboard.js": `var kbd = null; //new wiiKeyboard();`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(jsDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s := testShop(t)
	h := s.classicSiteHandler(http.NotFoundHandler())
	fetch := func(ua, path string) string {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("User-Agent", ua)
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("%s %s: status %d", ua, path, w.Code)
		}
		return w.Body.String()
	}
	wii := "Wii Shop Channel/21.0(A)"

	sound := fetch(wii, "/oss/oss/common/js//sound.js")
	if !strings.Contains(sound, "cSE_Slide=1,cSE_Forcus=2") {
		t.Errorf("double-slash sound.js was not replaced with classic sound ids: %.120s", sound)
	}
	oss := fetch(wii, "/oss/oss/common/js//oss.js")
	if !strings.Contains(oss, `return ("setSessionValue" in ec && "getSessionValue" in ec);`) || strings.Contains(oss, "idk what this is") {
		t.Error("oss.js ecSupportsSession guard was not restored")
	}
	if strings.Contains(oss, "parent.goto(") || !strings.Contains(oss, "parent['goto'](") {
		t.Error("oss.js reserved-word goto call was not converted for ES3")
	}
	tm := fetch(wii, "/oss/oss/common/js//title_manager.js")
	if !strings.Contains(tm, "_deviceInfo = ec.getDeviceInfo();") ||
		!strings.Contains(tm, "_titleInfo = ec.getTitleInfo( titleId );") ||
		strings.Contains(tm, "}*/") {
		t.Error("title_manager.js device/title refresh was not restored")
	}
	sd := fetch(wii, "/oss/oss/common/js//shopsd.js")
	if !strings.Contains(sd, "var r = ec.getDeviceInfo();") || strings.Contains(sd, "}*/") {
		t.Error("shopsd.js nonSDSupport device query was not restored")
	}
	if btn := fetch(wii, "/oss/oss/common/js//buttons.js"); strings.Contains(btn, `target = "_blank"`) {
		t.Error("buttons.js still opens B_10 in a new browser tab on Wii")
	}
	if shop := fetch(wii, "/oss/oss/common/js//shop.js"); !strings.Contains(shop, "new wiiShop()") || strings.Contains(shop, "//var shop") {
		t.Error("shop.js native wiiShop constructor was not restored")
	}
	if kbd := fetch(wii, "/oss/oss/common/js//keyboard.js"); !strings.Contains(kbd, "new wiiKeyboard()") || strings.Contains(kbd, "var kbd = null") {
		t.Error("keyboard.js native wiiKeyboard constructor was not restored")
	}
	// A desktop request must keep the desktop scripts untouched.
	desktop := fetch("Mozilla/5.0", "/oss/oss/common/js//title_manager.js")
	if !strings.Contains(desktop, "/*_deviceInfo = ec.getDeviceInfo();") {
		t.Error("desktop title_manager.js was modified")
	}
}
