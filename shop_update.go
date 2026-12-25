package main

// Updates of the shop channel itself. The channel's start program
// (tools-src/shopupdate) installs them; the shop only asks. On the welcome page
// home.js compares the channel's version with the newest one here, /shop-update
// asks the person, leaves the note "sbUpdate=N" in the channel's settings and
// starts the channel again. The files are made by cmd/shopwad, signed, and lie in
// shop-updates/<title ID>/<version>/. shop-updates/latest.json names the newest
// version of each channel: {"0001000248414241": 22, "000100024841424B": 22,
// "vwii": 1022}. Without that file nobody is asked.

import (
	"encoding/json"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var shopUpdateDir = "./shop-updates"

// The first version with the start program; an older channel cannot update itself.
const firstSelfUpdating = 22

var (
	shopUpdateFile = regexp.MustCompile(`^/shroombrew-update/([0-9a-f]{16})/([0-9]{1,5})/(list|tmd|[0-9a-f]{8}\.app)$`)
	shopUpdateKey  = regexp.MustCompile(`^(?:00010002484142(?:41|4B)|vwii)$`)
)

func latestShopVersions() map[string]int {
	b, err := os.ReadFile(filepath.Join(shopUpdateDir, "latest.json"))
	if err != nil {
		return nil
	}
	m := map[string]int{}
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	for k, v := range m {
		if !shopUpdateKey.MatchString(k) || v <= 0 || v >= 0xffff {
			delete(m, k)
		}
	}
	return m
}

// shopUpdateJS is the part of the welcome page's home.js that asks once per
// start of the channel. shroomNativeAPI (compat.js) holds the console's own
// objects.
func shopUpdateJS(r *http.Request) string {
	latest := latestShopVersions()
	if len(latest) == 0 || !isWiiShopUA(r) {
		return ""
	}
	b, _ := json.Marshal(latest)
	return `
(function(){try{
if(document.cookie.indexOf('shroombrew_upd=1')!=-1||!shroomNativeAPI.ec)return;
var L=` + string(b) + `,e=new shroomNativeAPI.ec(),ids=['0001000248414241','000100024841424B'],wiiU=!!(shroomNativeAPI.shop&&new shroomNativeAPI.shop().isCompatibleMode);
for(var i=0;i<ids.length;i++){var t=null,n=wiiU?L.vwii:L[ids[i]];if(!n)continue;try{t=e.getTitleInfo(ids[i]);}catch(x){}
if(t&&typeof t=='object'&&t.isOnDevice&&t.version>=` + strconv.Itoa(firstSelfUpdating) + `&&t.version<n){document.cookie='shroombrew_upd=1; path=/';location.replace('/shop-update?id='+ids[i]+'&v='+n);return;}}
}catch(x){}})();`
}

func (s *storefront) shopUpdatePage(w http.ResponseWriter, r *http.Request) {
	id, version := strings.ToUpper(r.URL.Query().Get("id")), r.URL.Query().Get("v")
	n, err := strconv.Atoi(version)
	latest := latestShopVersions()
	if err != nil || !shopUpdateKey.MatchString(id) || id == "VWII" || n != latest[id] && n != latest["vwii"] {
		http.Redirect(w, r, "/oss/serv/W_01.html", http.StatusSeeOther)
		return
	}
	lang, esc := langFor(r), html.EscapeString
	content := `<div class="panel plain"><p style="margin-top:14px" id="updText">` + esc(tl(lang, "u_body")) + `</p><p id="updMore">` + esc(tl(lang, "u_keep")) + `</p></div><script type="text/JavaScript">
var updTries=0,updBusy=false;
function updLater(){if(!updBusy)shroomNavigate('/oss/serv/W_01.html');}
function updFail(){updBusy=false;document.getElementById('updText').innerHTML=` + shellJS(esc(tl(lang, "n_err"))) + `+' SB-437';document.getElementById('updMore').innerHTML=` + shellJS(esc(tl(lang, "u_fail"))) + `;}
function updStart(){if(updBusy)return;updBusy=true;updTries=0;setTimeout(updGo,300);}
// The settings are written from a timer and after getDeviceInfo: in Dolphin they are
// lost otherwise (its system call leaves out the end of a folder's name).
function updGo(){try{
var e=new shroomNativeAPI.ec(),k;e.getDeviceInfo();
if(e.setPersistentValue('sbUpdate','` + strconv.Itoa(n) + `')!=0){if(++updTries<12)setTimeout(updGo,300);else updFail();return;}
k=e.getTicketInfos('` + id + `').get(0);
if(e.launchTitle('` + id + `',k.ticketId)<0)updFail();
}catch(x){updFail();}}
</script><div class="foot yesno">` + shopLink("javascript:updStart()", tl(lang, "u_now")) + shopLink("javascript:updLater()", tl(lang, "u_later")) + `</div>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(shopShellOpts(tl(lang, "u_title"), content, false)))
}

// shopUpdateFiles hands the start program the signed files.
func shopUpdateFiles(w http.ResponseWriter, r *http.Request) {
	m := shopUpdateFile.FindStringSubmatch(r.URL.Path)
	if m == nil || r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.NotFound(w, r)
		return
	}
	b, err := os.ReadFile(filepath.Join(shopUpdateDir, m[1], m[2], m[3]))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	w.Header().Set("Cache-Control", "no-cache")
	if r.Method == http.MethodGet {
		_, _ = w.Write(b)
	}
}
