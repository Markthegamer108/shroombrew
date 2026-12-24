package main

import (
	"context"
	"encoding/json"
	"html"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Sending a gift uses Nintendo's own screens: B_18 (choose a friend), B_19
// (message and Mii), B_21 (confirmation) and B_22 (sending). The originals
// took their friends from the Wii address book; ours take them from the friend
// codes, and G_03 (Nintendo's Wii Points Card page) enters a new code. The
// server fills the {{SB_*}} slots, and B_22 and G_03 post to /gift.
var giftPages = map[string]bool{
	"/oss/serv/B_18.html": true,
	"/oss/serv/B_19.html": true,
	"/oss/serv/B_21.html": true,
	"/oss/serv/B_22.html": true,
	"/oss/serv/G_03.html": true,
}

const (
	giftMessageMax = 200 // characters in a gift's message
	giftNameMax    = 10  // a Mii's name is at most 10 characters
	giftReturnDays = 45  // as Nintendo's gift screens promise
	giftFriendsMax = 60  // friends offered on B_18
)

type giftFriend struct {
	Name string `json:"name"`
	Code string `json:"userId"`
}

// cleanGiftName keeps the name of the attached Mii printable and short.
func cleanGiftName(in string) string {
	name := strings.TrimSpace(strings.Map(func(c rune) rune {
		if c < 0x20 || c == 0x7f || (c >= 0x80 && c < 0xa0) || (c >= 0x200b && c <= 0x200f) || (c >= 0x2028 && c <= 0x202e) || (c >= 0x2066 && c <= 0x2069) {
			return -1
		}
		return c
	}, strings.ToValidUTF8(in, "")))
	if r := []rune(name); len(r) > giftNameMax {
		name = strings.TrimSpace(string(r[:giftNameMax]))
	}
	return name
}

// giftFriends lists everybody this wallet has dealt with: friend codes entered
// on either side and earlier gifts. A friend is shown by the Mii name on their
// latest gift, or by their friend code.
func giftFriends(ctx context.Context, wallet string) ([]giftFriend, error) {
	rows, err := pool.Query(ctx, `
	 SELECT f.code, COALESCE((SELECT g.from_name FROM shroombrew_gifts g
	          WHERE g.from_wallet=f.wallet AND g.to_wallet=$1 AND g.from_name<>'' ORDER BY g.created_at DESC LIMIT 1), '')
	   FROM shroombrew_friends f
	  WHERE f.wallet<>$1 AND (f.referred_by=$1
	     OR f.wallet=(SELECT referred_by FROM shroombrew_friends WHERE wallet=$1)
	     OR f.wallet IN (SELECT from_wallet FROM shroombrew_gifts WHERE to_wallet=$1)
	     OR f.wallet IN (SELECT to_wallet FROM shroombrew_gifts WHERE from_wallet=$1))
	  ORDER BY f.code LIMIT $2`, wallet, giftFriendsMax)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []giftFriend{}
	for rows.Next() {
		var f giftFriend
		if err = rows.Scan(&f.Code, &f.Name); err != nil {
			return nil, err
		}
		if f.Name == "" {
			f.Name = f.Code
		}
		list = append(list, f)
	}
	return list, rows.Err()
}

// giftPageFill fills one of the gift screens, or answers with a redirect and
// reports false when the title can't be a gift or no friend was chosen.
func (s *storefront) giftPageFill(w http.ResponseWriter, r *http.Request, filePath, text string) (string, bool) {
	q := r.URL.Query()
	back := func(to string) (string, bool) {
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, to, http.StatusSeeOther)
		return "", false
	}
	id := strings.ToUpper(q.Get("titleId"))
	app, ok := s.appByTitleID(id)
	if !ok {
		return back("/oss/serv/W_03.html")
	}
	app = s.regionApp(app, r)
	price := classicPriceFor(app)
	if _, available := s.downloadTarget(app); !available || price <= 0 {
		return back("/oss/serv/B_05.html?titleId=" + url.QueryEscape(id))
	}
	wallet, err := walletID(w, r)
	if err != nil {
		http.Error(w, "Wallet unavailable", 500)
		return "", false
	}
	friends := []giftFriend{}
	if pool != nil {
		if friends, err = giftFriends(r.Context(), wallet); err != nil {
			log.Printf("gift friends: %v", err)
			friends = []giftFriend{}
		}
	}
	code := normalizeFriendCode(q.Get("recipient"))
	switch filePath {
	case "/oss/serv/B_18.html":
	case "/oss/serv/G_03.html":
	default:
		if code == "" {
			return back("/oss/serv/B_18.html?titleId=" + url.QueryEscape(id))
		}
		chosen := giftFriend{Name: code, Code: code}
		for _, f := range friends {
			if f.Code == code {
				chosen = f
			}
		}
		friends = []giftFriend{chosen}
	}
	list, err := json.Marshal(friends) // escapes <, > and & for the script
	if err != nil {
		http.Error(w, "Could not list friends", 500)
		return "", false
	}
	kind, msg := q.Get("kind"), q.Get("msg")
	if kind != "err" || len(msg) > 200 {
		kind, msg = "", ""
	}
	esc := html.EscapeString
	// One pass, so a value can't be read as another slot.
	return strings.NewReplacer(
		"{{SB_ID}}", esc(id),
		"{{SB_RECIPIENT}}", code,
		"{{SB_FRIENDS}}", string(list),
		"{{SB_TITLE1}}", esc(app.Name),
		"{{SB_TITLE2}}", esc(app.Subtitle),
		"{{SB_POINTS}}", strconv.Itoa(price),
		"{{SB_CSRF}}", csrfToken(wallet),
		"{{SB_KIND}}", kind,
		"{{SB_MSG}}", esc(msg),
	).Replace(text), true
}

// giftPage takes the forms of the gift screens. An old link to the former
// gift form opens Nintendo's first screen.
func (s *storefront) giftPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		http.Redirect(w, r, "/oss/serv/B_18.html?titleId="+url.QueryEscape(r.URL.Query().Get("titleId")), http.StatusSeeOther)
		return
	case http.MethodPost:
	default:
		http.Error(w, "Method not allowed", 405)
		return
	}
	wallet, err := walletID(w, r)
	if err != nil {
		http.Error(w, "Wallet unavailable", 500)
		return
	}
	if !validShopPost(r, wallet) {
		http.Error(w, "Reload the page and try again", 403)
		return
	}
	lang := langFor(r)
	id := strings.ToUpper(r.Form.Get("titleId"))
	if r.Form.Get("action") == "friend" { // G_03: a friend code was entered
		code, err := giftRecipient(r.Context(), wallet, r.Form.Get("code"))
		if err != nil {
			http.Redirect(w, r, "/oss/serv/G_03.html?kind=err&titleId="+url.QueryEscape(id)+"&msg="+url.QueryEscape(errText(lang, err)), http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/oss/serv/B_19.html?titleId="+url.QueryEscape(id)+"&recipient="+url.QueryEscape(code), http.StatusSeeOther)
		return
	}
	// B_22: send it. Answers one word, then the points left or the reason.
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	app, ok := s.appByTitleID(id)
	if !ok {
		w.Write([]byte("NO\n" + errText(lang, errUnknownApp)))
		return
	}
	app = s.regionApp(app, r)
	if _, err = ensureFriend(r.Context(), wallet); err == nil {
		_, err = s.sendGiftFrom(r.Context(), wallet, r.Form.Get("code"), app.Slug, r.Form.Get("message"), r.Form.Get("from"))
	}
	switch {
	case err == errNoPoints:
		w.Write([]byte("POINTS\n" + errText(lang, err)))
	case err != nil:
		if !isUserFacing(err) {
			log.Printf("gift: %v", err)
		}
		w.Write([]byte("NO\n" + errText(lang, err)))
	default:
		points, _ := walletBalance(wallet)
		w.Write([]byte("OK\n" + strconv.Itoa(points)))
	}
}

// returnOldGifts gives senders their points back for gifts nobody received
// within giftReturnDays, as B_21 and B_22 say.
func (s *storefront) returnOldGifts(ctx context.Context) (int, error) {
	rows, err := pool.Query(ctx, `SELECT id, to_wallet FROM shroombrew_gifts
	  WHERE state='pending' AND created_at < now() - make_interval(days => $1) ORDER BY created_at LIMIT 200`, giftReturnDays)
	if err != nil {
		return 0, err
	}
	type old struct{ id, to string }
	var list []old
	for rows.Next() {
		var g old
		if err = rows.Scan(&g.id, &g.to); err != nil {
			rows.Close()
			return 0, err
		}
		list = append(list, g)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for _, g := range list {
		if err := s.resolveGift(ctx, g.to, g.id, "decline"); err != nil && err != errGiftGone {
			return n, err
		} else if err == nil {
			n++
		}
	}
	return n, nil
}

func (s *storefront) giftJanitor() {
	for {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		if n, err := s.returnOldGifts(ctx); err != nil {
			log.Printf("returning old gifts: %v", err)
		} else if n > 0 {
			log.Printf("returned %d gifts not received within %d days", n, giftReturnDays)
		}
		cancel()
		time.Sleep(time.Hour)
	}
}
