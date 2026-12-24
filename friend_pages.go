package main

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Friends & Rewards (C_01, C_03) and Gifts (G_01, G_02) are Nintendo's
// Connection Ambassador screens, P_02 and W_04 with Shroombrew's texts
// (dump-port/port.py). The server fills each console's values into their
// {{SB_*}} slots; their forms post to /friends.
var friendPages = map[string]bool{
	"/oss/serv/C_01.html": true,
	"/oss/serv/C_03.html": true,
	"/oss/serv/G_01.html": true,
	"/oss/serv/G_02.html": true,
}

var giftIDPattern = regexp.MustCompile(`^[0-9a-z-]{1,40}$`)

// friendPageFill returns the page with its values, or false after it has
// answered with a redirect (a gift that is no longer waiting).
func (s *storefront) friendPageFill(w http.ResponseWriter, r *http.Request, filePath, text string) (string, bool) {
	esc := html.EscapeString
	q := r.URL.Query()
	vals := map[string]string{}
	wallet, err := walletID(w, r)
	if err != nil || pool == nil {
		wallet = ""
	}
	ctx := r.Context()
	switch filePath {
	case "/oss/serv/C_01.html":
		code, n, level := "", 0, ""
		if wallet != "" {
			code, _ = ensureFriend(ctx, wallet)
			n, _ = referralCount(ctx, wallet)
			level = tierFor(n)
		}
		if level == "" {
			level = "None yet"
		}
		vals["CODE"], vals["FRIENDS"], vals["LEVEL"] = esc(code), strconv.Itoa(n), esc(level)
	case "/oss/serv/C_03.html":
		kind := q.Get("kind")
		if kind != "ok" && kind != "err" {
			kind = ""
		}
		msg := q.Get("msg")
		if len(msg) > 200 {
			msg, kind = "", ""
		}
		vals["KIND"], vals["MSG"], vals["CSRF"] = kind, esc(msg), csrfToken(wallet)
	case "/oss/serv/G_01.html":
		var incoming []giftView
		if wallet != "" {
			incoming, _, _ = s.listGifts(ctx, wallet)
		}
		intro := "Gifts from your friends are waiting for you. Select a gift to receive or return it."
		if len(incoming) == 0 {
			intro = "No gifts are waiting for you right now."
		}
		if msg := q.Get("msg"); msg != "" && len(msg) <= 200 {
			intro = esc(msg)
		}
		vals["INTRO"], vals["GIFTS"] = intro, giftRows(incoming)
		if len(incoming) == 0 {
			// No empty frame under the text.
			text = strings.Replace(text, `id="giftList" class="catalogFrame" style="`, `id="giftList" class="catalogFrame" style="display:none; `, 1)
		}
	case "/oss/serv/G_02.html":
		var gift *giftView
		if wallet != "" {
			incoming, _, _ := s.listGifts(ctx, wallet)
			for i := range incoming {
				if incoming[i].ID == q.Get("id") {
					gift = &incoming[i]
				}
			}
		}
		if gift == nil {
			http.Redirect(w, r, "/oss/serv/G_01.html", http.StatusSeeOther)
			return "", false
		}
		body := `<span class="headerBlueM">` + esc(gift.Name) + `</span><BR>From: ` + esc(gift.sender())
		if gift.Message != "" {
			body += `<BR><BR>&ldquo;` + strings.ReplaceAll(esc(gift.Message), "\n", "<BR>") + `&rdquo;`
		}
		body += `<BR><BR><span id="sbReceiveNote">Receive the gift to download it, or return it to your friend.</span>`
		vals["GIFT"], vals["ID"], vals["CSRF"], vals["TITLE"] = body, esc(gift.ID), csrfToken(wallet), ""
		if app, ok := s.bySlug[gift.Slug]; ok {
			vals["TITLE"] = classicTitleIDForApp(s.regionApp(app, r))
		}
	}
	for k, v := range vals {
		text = strings.ReplaceAll(text, "{{SB_"+k+"}}", v)
	}
	return text, true
}

// sender is the sending Mii's name with the friend code, or the code alone.
func (g giftView) sender() string {
	if g.From != "" {
		return g.From + " (" + g.Other + ")"
	}
	return g.Other
}

// giftRows draws each waiting gift as one of Nintendo's gift banners
// (gift_a/gift_b, the same 477x94 entrance banner as Settings and Features).
func giftRows(gifts []giftView) string {
	var b strings.Builder
	for i, g := range gifts {
		if !giftIDPattern.MatchString(g.ID) {
			continue
		}
		img := "giftImage" + strconv.Itoa(i)
		fmt.Fprintf(&b, `<div style="position:relative; width:477px; height:94px; margin:0px 0px 4px 22px;">`+
			`<img src="/oss/oss/common/images//banner/gift_a.gif" width="477" height="94" id="%s" style="position:absolute; left:0px; top:0px;" />`+
			`<div class="headerBlueM" style="position:absolute; left:146px; top:24px; width:310px; height:22px; overflow:hidden; white-space:nowrap;">%s</div>`+
			`<div class="contentsBlack_S_16" style="position:absolute; left:146px; top:52px; width:310px;">From: %s</div>`+
			`<a href="javascript:showPage('G_02.html?id=%s')"><img src="/oss/oss/common/images//spacer.gif" width="477" height="94" border="0" style="position:absolute; left:0px; top:0px;" `+
			`onmouseover="MM_swapImage('%s','','/oss/oss/common/images//banner/gift_b.gif',1); snd.playSE( cSE_Forcus );" onmouseout="MM_swapImgRestore()" onclick="snd.playSE( cSE_Decide );" /></a></div>`,
			img, html.EscapeString(g.Name), html.EscapeString(g.sender()), g.ID, img)
	}
	return b.String()
}

// friendFormReturn sends a form from the ported pages back to its page with
// the outcome. It reports false for the old Friends & Rewards form.
func (s *storefront) friendFormReturn(w http.ResponseWriter, r *http.Request, ret, action, giftSlug string, got int, err error) bool {
	lang := langFor(r)
	switch ret {
	case "C_03":
		if err != nil {
			http.Redirect(w, r, "/oss/serv/C_03.html?kind=err&msg="+url.QueryEscape(errText(lang, err)), http.StatusSeeOther)
		} else {
			msg := fmt.Sprintf("Your friend's code was accepted. You received %d Wii Points, and your friend received %d Wii Points too.", got, referralInviterReward)
			http.Redirect(w, r, "/oss/serv/C_03.html?kind=ok&msg="+url.QueryEscape(msg), http.StatusSeeOther)
		}
		return true
	case "gift":
		switch {
		case err != nil:
			http.Redirect(w, r, "/oss/serv/G_01.html?msg="+url.QueryEscape(errText(lang, err)), http.StatusSeeOther)
		case action == "accept":
			// Received: the title is owned now, so its page offers the download.
			if app, ok := s.bySlug[giftSlug]; ok {
				http.Redirect(w, r, "/oss/serv/B_05.html?titleId="+url.QueryEscape(classicTitleIDForApp(app)), http.StatusSeeOther)
			} else {
				http.Redirect(w, r, "/oss/serv/G_01.html", http.StatusSeeOther)
			}
		default:
			http.Redirect(w, r, "/oss/serv/G_01.html?msg="+url.QueryEscape("The gift was returned to your friend."), http.StatusSeeOther)
		}
		return true
	}
	return false
}
