package main

import (
	"encoding/json"
	"html"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
)

// ios80TitleID is the System Menu IOS on 4.3. The SD Card Menu loads
// software through it, so a fakesigned channel copied to the SD card only runs
// with a patched IOS80, and the shop keeps SD Card downloads off without one.
const ios80TitleID = "0000000100000050"

// sdCheckScript is the page side of B_09's SD check (shopsd.js
// makeCheckSDIsInserted): every second it lays point_gray.png over the SD
// Card picture and removes its link while no card is inserted, playing the
// cancel or select sound when that changes. It also keeps the button off, and
// says why, while IOS80 is missing (skipped for Flash titles when checkIOS80
// is false). Outside the Wii Shop Channel there is no ec or wiiSDCard object
// and both checks pass. ES3: the console's Opera.
func sdCheckScript(ios80Message string, needBlocks int, spaceMessage string, checkIOS80 bool) string {
	iosCheck := `var hasIOS=true,was=null;window.shroomIOS80=true;`
	if checkIOS80 {
		iosCheck = `function ios80(){try{if(typeof ec=='undefined'||!ec||!ec.getTitleInfo)return true;var t=ec.getTitleInfo('` + ios80TitleID + `');return typeof t=='object'&&t!=null&&t.isOnDevice!=false;}catch(e){return true;}}` +
			`var hasIOS=ios80(),was=null;window.shroomIOS80=hasIOS;` +
			`if(!hasIOS){var r=node('reasonText');if(r)r.innerHTML=` + jsString(html.EscapeString(ios80Message)) + `;}`
	}
	return `<script type="text/JavaScript">(function(){` +
		`function node(i){return document.getElementById(i);}` +
		// ec.getTitleInfo answers an ECTitleInfo object for an installed
		// title and an error number for one that is not there.
		`var card=null;try{if(typeof wiiSDCard!='undefined')card=new wiiSDCard();}catch(e){}` +
		`function inserted(){try{return card?card.isInserted()==true:true;}catch(e){return true;}}` +
		iosCheck +
		`function check(){var on=hasIOS&&inserted();var g=node('dlSdGray'),a=node('dlSdA');if(g)g.style.display=on?'none':'';if(a)a.style.display=on?'':'none';` +
		`if(was!==null&&was!==on&&hasIOS){try{if(on)wiiSelectSound();else wiiCancelSound();}catch(e){}}was=on;}` +
		`check();setInterval(check,1000);` +
		// Wii System Memory without enough open blocks (128 KB) is grayed out.
		`try{var a=node('dlNandA'),r=ec.getDeviceInfo(),b=Math.floor((r.totalBlocks-r.usedBlocks)*r.blockSize/131072);` +
		`if(a&&b>=0&&b<` + strconv.Itoa(needBlocks) + `){a.style.display='none';node('dlNandGray').style.display='';if(hasIOS)node('reasonText').innerHTML=` + jsString(html.EscapeString(spaceMessage)) + `;}}catch(e){}` +
		`})();</script>`
}

// jsString quotes s as a JavaScript string literal.
func jsString(s string) string {
	b, _ := json.Marshal(s)
	return strings.NewReplacer("<", `\u003c`, ">", `\u003e`).Replace(string(b))
}

// writeDestinationChoice asks where to save a channel the way B_09's
// "Download Location" step did (WiiMart B_05.css #sdbuttons): the prompt in
// a 517x98 box at 46,71 and the shop's Wii-console and SD-card pictures
// (sdToNAND/sdToSD, 236x184) side by side at 46,169 and 326,169, each with its
// label inside the picture; only Back underneath. A disabled choice gets the
// original's point_gray.png laid over it (#sdDisable). Homebrew always goes
// to the SD Card, so its Wii System Memory button is never available; a Flash
// title needs no files on the card and gets both, like WiiWare.
func writeDestinationChoice(w http.ResponseWriter, r *http.Request, app catalogApp, id string, needBlocks int) {
	lang := langFor(r)
	esc := html.EscapeString
	gray := func(box string, hidden bool) string {
		style := ""
		if hidden {
			style = ` style="display:none"`
		}
		return `<img class="gray" id="` + box + `Gray" src="` + shellImg + `point_gray.png" alt=""` + style + `>`
	}
	choice := func(box, dest, img, label string, enabled bool) string {
		out := `<div class="dlBtn" id="` + box + `"><img class="bn" id="` + box + `Img" src="` + shellImg + img + `_a.png" width="236" height="184" alt="">` +
			`<div class="lbl"><table width="100%" height="100%" cellpadding="0" cellspacing="0"><tr><td align="center" valign="middle"><span class="catalogTitleBlack">` + esc(label) + `</span></td></tr></table></div>`
		if !enabled {
			return out + gray(box, false) + `</div>`
		}
		return out + `<a id="` + box + `A" onclick="try{wiiSelectSound()}catch(e){}shroomNavigate(this.href);return false" href="/native-ec/title/` + id + `?destination=` + dest + `"` +
			` onmouseout="document.getElementById('` + box + `Img').src='` + shellImg + img + `_a.png'" onmouseover="document.getElementById('` + box + `Img').src='` + shellImg + img + `_b.png';try{wiiFocusSound()}catch(e){}"><img src="/oss/oss/common/images//spacer.gif" width="236" height="184" border="0" alt=""></a>` +
			gray(box, true) + `</div>`
	}
	homebrew := !app.Licensed && !app.Flash
	content := `<div class="panel dl"><div id="dlMsg"><table width="100%" height="100%" cellpadding="0" cellspacing="0"><tr><td align="left" valign="middle"><span id="reasonText" class="buttonTextBlackM">` + esc(tl(lang, "w_dest_q")) + `</span></td></tr></table></div>` +
		choice("dlNand", "nand", "sdToNAND", tl(lang, "w_nand"), !homebrew) + choice("dlSd", "sd", "sdToSD", tl(lang, "w_sd"), true) +
		sdCheckScript(tl(lang, "w_need_ios80"), needBlocks, tl(lang, "x_nospace"), !app.Flash) + `</div>` +
		`<div class="foot">` + shopLink("/oss/serv/B_05.html?titleId="+id, tl(lang, "w_back")) + `</div>`
	writeShopPage(w, tl(lang, "w_dest_title"), content)
}

// writeHomeMenuChoice follows the SD Card choice for homebrew that has a
// channel: the channel goes to the SD Card Menu either way, and Yes also puts
// it in Wii System Memory so it sits on the Wii Menu like any other channel.
// The question uses B_09's message box and its Yes (left) / No (right).
func writeHomeMenuChoice(w http.ResponseWriter, r *http.Request, id string) {
	lang := langFor(r)
	base := "/native-ec/title/" + id + "?destination=sd&home="
	content := `<div class="panel dl"><div id="dlInfo"><table width="100%" height="100%" cellpadding="0" cellspacing="0"><tr><td align="left" valign="middle"><span class="contentsBlackM">` +
		html.EscapeString(tl(lang, "w_home_q")) + `</span></td></tr></table></div></div>` +
		`<div class="foot yesno">` + shopLink(base+"1", tl(lang, "w_yes")) + shopLink(base+"0", tl(lang, "w_no")) + `</div>`
	writeShopPage(w, tl(lang, "w_dest_title"), content)
}

// wscBaseDomain is the short host patched into the real Wii Shop WAD.
// WSC-Patcher's 12-character domain limit rules out shroombrew.org.
func wscBaseDomain() string {
	if d := strings.TrimSpace(os.Getenv("SHROOMBREW_WSC_DOMAIN")); d != "" {
		return strings.ToLower(strings.Trim(d, "."))
	}
	return "wiirw.bot.nu"
}

func isWSCShopHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	base := wscBaseDomain()
	return host == base || strings.HasSuffix(host, "."+base)
}

// Native EC is an explicit development mode. It uses the console's EC APIs,
// rather than the browser wallet or server-side ZIP preparation APIs.
func (s *storefront) nativeECHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("SHROOMBREW_NATIVE_EC") != "1" || r.Header.Get("SOAPAction") != "" {
			next.ServeHTTP(w, r)
			return
		}
		// A WSC-Patcher client reaches the HTML shop through its own host.
		// Do not divert it to the native-EC development screens.
		if (r.URL.Path == "/" || r.URL.Path == "/startup") &&
			strings.Contains(r.UserAgent(), "Wii Shop Channel/21.0(N)") &&
			!isWSCShopHost(r.Host) {
			http.Redirect(w, r, "/native-ec/", http.StatusSeeOther)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/native-ec/") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Shroombrew-Frontend", "native-ec-development")
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path == "/native-ec/" {
			// A ZIP catalog record is not enough to offer native installation.
			// Only list imported, validated channel packages matching its metadata.
			// Rows are the shop's software list rows (B_04); each opens the
			// destination choice for that title.
			lang := langFor(r)
			content := `<div class="panel">`
			count := 0
			for _, catalogApp := range s.apps {
				app := s.regionApp(catalogApp, r)
				id := classicTitleIDForApp(app)
				manifest, err := s.loadAppPackage(app)
				if err != nil {
					continue
				}
				href, sub := "/native-ec/title/"+id, tl(lang, "w_dl_choose")
				if manifest.Kind == "installer" {
					if manifest.SDApp != app.Slug {
						continue
					}
					href, sub = href+"?destination=apps", tl(lang, "n_q_apps")
				}
				content += uiRow(href, "/icons/"+app.Slug+".png", app.fullName(), sub)
				count++
			}
			if count == 0 {
				content += `<p>No matching native channel packages are ready yet. ` + html.EscapeString(tl(lang, "w_dl_empty")) + `</p>`
			}
			writeShopPage(w, tl(lang, "w_dl_title"), content+"</div>"+shopFootT(lang, "/oss/serv/W_03.html"))
			return
		}
		id := strings.ToUpper(strings.TrimPrefix(r.URL.Path, "/native-ec/title/"))
		if !strings.HasPrefix(r.URL.Path, "/native-ec/title/") || !channelpkg.Installable(id) {
			http.NotFound(w, r)
			return
		}
		// The title page sends the console here with the ID of the release it
		// installs, which for a region-locked title is a variant's.
		matchingApps := make(map[string]catalogApp)
		for _, candidate := range s.apps {
			selected := s.regionApp(candidate, r)
			if strings.EqualFold(classicTitleIDForApp(selected), id) {
				matchingApps[selected.Slug] = selected
			}
		}
		if len(matchingApps) > 1 {
			http.Error(w, "This title ID belongs to multiple catalog apps; native checkout cannot safely choose one", http.StatusConflict)
			return
		}
		var app *catalogApp
		if found, ok := s.appForRelease(id); ok {
			selected := s.regionApp(found, r)
			app = &selected
		}
		if app == nil {
			// A system title (00010002...) is not a catalogue page at all; a
			// catalogue-prefix title with no matching package is a conflict.
			if strings.HasPrefix(id, "00010002") {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "A matching native channel package is required", http.StatusConflict)
			return
		}
		packageID := classicTitleIDForApp(*app)
		// A priced title is bought on B_08/B_09 before its download page.
		if !s.mayDownload(r, *app) {
			http.Redirect(w, r, "/wii-install/title/"+packageID, http.StatusSeeOther)
			return
		}
		// Owned (or free): let this console's ECS PurchaseTitle issue the ticket.
		grantPurchase(ipBucket(clientIP(r)), packageID)
		manifest, err := s.loadAppPackage(*app)
		if err != nil {
			http.Error(w, "A matching native channel package is required", http.StatusConflict)
			return
		}
		destination := r.URL.Query().Get("destination")
		home := false
		if manifest.Kind == "installer" {
			if destination != "apps" {
				http.Error(w, "This package does not support the selected installation mode", http.StatusConflict)
				return
			}
		} else if destination == "" {
			writeDestinationChoice(w, r, *app, packageID, (s.channelFSBlocks(*app)+7)/8)
			return
		} else if destination != "sd" && destination != "nand" {
			http.Error(w, "Choose nand or sd", http.StatusBadRequest)
			return
		} else if !app.Licensed && !app.Flash && destination == "nand" {
			// Homebrew is only offered on the SD Card (its Wii System
			// Memory button is grayed out); Wii System Memory comes with
			// the SD copy when the Wii Menu question is answered Yes.
			http.Redirect(w, r, "/native-ec/title/"+packageID, http.StatusSeeOther)
			return
		} else if !app.Licensed && !app.Flash && destination == "sd" {
			switch r.URL.Query().Get("home") {
			case "1":
				home = true
			case "0":
			default:
				writeHomeMenuChoice(w, r, packageID)
				return
			}
		}
		// The original B_10 shows the actual points left and the blocks the
		// channel needs (Wii Points / Blocks after Download) under the title.
		var points, fsBlocks int
		if wid, werr := walletID(w, r); werr == nil {
			points, _ = walletBalance(wid)
		}
		if manifest.Kind != "installer" {
			fsBlocks = s.channelFSBlocks(*app)
		}
		writeArchivedCheckout(w, r, archivedCheckoutData{Page: "B_10", Mode: "native", Name: app.Name, Balance: points, FSBlocks: fsBlocks, Back: "/oss/serv/B_05.html?titleId=" + packageID, TitleID: packageID, Destination: destination, HomeMenu: home, ServiceDomain: shopBaseDomain(r.Host), Recipe: manifest.Recipe})
	})
}
