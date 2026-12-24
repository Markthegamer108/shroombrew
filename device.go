package main

// Console registration. The shop client's JavaScript can read the console's
// device info (device id, serial, MAC addresses, system language). The page
// posts it here once per launch. The server derives a keyed hash from it, looks up the
// wallet that belongs to that console and hands it back as the wallet cookie,
// so points and purchases follow the console even if the browser cookie is lost.
// Raw identifiers are never stored or logged.
//
// Device IDs, serials and MAC addresses are not secrets (anyone who has seen
// the console, or a photo of its sticker, knows them). The wallet is only
// handed out, or a console claimed, when the request also carries the ECS
// device token or account ID that IAS Register issued to that console after
// checking its device certificate.

import (
	"context"
	"crypto/subtle"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v4"
)

type deviceInfo struct {
	ID, Serial, Wifi, BT, Language, Country, Region string
}

func cleanField(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 64 {
		s = s[:64]
	}
	for _, c := range s {
		if c < 0x20 || c > 0x7e {
			return ""
		}
	}
	return s
}

// key identifies the console: its device id plus the first stable secondary
// identifier the console reports. Returns "" when there is not enough to go on.
func (d deviceInfo) key() string {
	id := cleanField(d.ID)
	if id == "" || id == "0" {
		return ""
	}
	second := ""
	for _, v := range []string{d.Serial, strings.ToLower(d.Wifi), strings.ToLower(d.BT)} {
		if v = cleanField(v); v != "" && v != "0" {
			second = v
			break
		}
	}
	if second == "" {
		return ""
	}
	return hmacHex("device", id, second)
}

// dolphinSharedDeviceID is the low 32 bits of the device ID in Dolphin's
// built-in keys. Every Dolphin install without its own keys.bin has it, with
// the same valid device certificate, so it proves nothing about who is asking.
const dolphinSharedDeviceID = 0x0403AC68

func sharedDeviceID(id int64) bool { return uint32(id) == dolphinSharedDeviceID }

// Wrong proofs are limited per console and network (deviceProofFailLimit), so
// a stranger who knows a console's device ID cannot lock that console's own
// wallet linking, and per console over all networks (deviceProofTotalLimit),
// so spreading guesses over many addresses does not help: the account ID has
// about 30 bits.
const (
	deviceProofFailLimit  = 10
	deviceProofTotalLimit = 300
	deviceProofFailWindow = time.Hour
)

// reserveDeviceProof counts a proof attempt before it is checked, so parallel
// guesses cannot slip past the limits. Call release if it was not a wrong one.
func reserveDeviceProof(l *rateLimiter, id int64, ip string) (release func(), ok bool) {
	console := strconv.FormatInt(id, 10)
	near := "devproof:" + hmacHex("devproof", console+"|"+linkBucket(ip))
	total := "devproof-all:" + hmacHex("devproof", console)
	if !l.allow(near, deviceProofFailLimit, deviceProofFailWindow) {
		return nil, false
	}
	if !l.allow(total, deviceProofTotalLimit, deviceProofFailWindow) {
		l.undo(near)
		return nil, false
	}
	return func() { l.undo(near); l.undo(total) }, true
}

// deviceTokenVerified reports whether the request proves it comes from the
// console IAS registered under this device ID (and serial, when the page
// reports one): it must carry that registration's ECS device token or its
// account ID. IAS hands both out only after checking the console's device
// certificate. (The shop's script can read accountId; deviceToken is empty
// on the shop builds seen so far.)
func deviceTokenVerified(ctx context.Context, info deviceInfo, token, account, ip string) (ok bool, why string, accountID int64) {
	token, account = strings.TrimSpace(token), strings.TrimSpace(account)
	id, err := strconv.ParseInt(cleanField(info.ID), 10, 64)
	switch {
	case token == "" && (account == "" || account == "0"):
		return false, "no token or account", 0
	case err != nil || id <= 0:
		return false, "bad device id", 0
	case sharedDeviceID(id):
		return false, "shared Dolphin identity", 0
	case pool == nil:
		return false, "no database", 0
	}
	release, allowed := reserveDeviceProof(apiLimiter, id, ip)
	if !allowed {
		return false, "too many wrong proofs for this console", 0
	}
	wrong := false
	defer func() {
		if !wrong {
			release()
		}
	}()
	serial := cleanField(info.Serial)
	rows, err := pool.Query(ctx, `SELECT device_token, serial_number, account_id FROM userbase WHERE device_id=$1`, id)
	if err != nil {
		return false, "database error", 0
	}
	defer rows.Close()
	why = "unregistered device"
	for rows.Next() {
		var stored, rowSerial string
		var acct int64
		if rows.Scan(&stored, &rowSerial, &acct) != nil {
			return false, "database error", 0
		}
		match := (token != "" && syncTokenMatches(token, stored)) ||
			(account != "" && subtle.ConstantTimeCompare([]byte(account), []byte(strconv.FormatInt(acct, 10))) == 1)
		if !match {
			why = "wrong token/account"
			continue
		}
		if serial != "" && !serialMatches(rowSerial, serial) {
			why = "serial mismatch"
			continue
		}
		return true, "matched", acct
	}
	if rows.Err() != nil {
		return false, "database error", 0
	}
	wrong = why != "unregistered device"
	return false, why, 0
}

// registerDeviceWallet finds or creates the wallet for a console. If the
// browser already carries an unclaimed wallet (points earned before consoles
// were recognised) it becomes the console's wallet, so nothing is lost.
// accountID is the IAS account the console proved it owns; it is kept so the
// console's "Remove Wii Shop Channel Account" can find the wallet (forget.go).
func registerDeviceWallet(ctx context.Context, key, cookieWallet string, info deviceInfo, accountID int64) (wallet, lang string, err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)
	err = tx.QueryRow(ctx, `SELECT wallet FROM shroombrew_devices WHERE device_key=$1 FOR UPDATE`, key).Scan(&wallet)
	switch {
	case err == nil:
		// known console
	case err == pgx.ErrNoRows:
		wallet = ""
		if validWalletID(cookieWallet) {
			var one int
			e := tx.QueryRow(ctx, `SELECT 1 FROM shroombrew_wallets w WHERE w.id=$1 AND NOT EXISTS (SELECT 1 FROM shroombrew_devices d WHERE d.wallet=w.id)`, cookieWallet).Scan(&one)
			if e == nil {
				wallet = cookieWallet
			}
		}
		if wallet == "" {
			if wallet, err = randomHex(16); err != nil {
				return "", "", err
			}
			if _, err = tx.Exec(ctx, `INSERT INTO shroombrew_wallets(id) VALUES($1)`, wallet); err != nil {
				return "", "", err
			}
		}
		if _, err = tx.Exec(ctx, `INSERT INTO shroombrew_devices(device_key, wallet) VALUES($1,$2)`, key, wallet); err != nil {
			return "", "", err
		}
	default:
		return "", "", err
	}
	lang = wiiLangCode(info.Language, info.Country)
	var pref string
	if e := tx.QueryRow(ctx, `SELECT value FROM shroombrew_prefs WHERE wallet=$1 AND key='lang'`, wallet).Scan(&pref); e == nil {
		if _, ok := supportedLangs[pref]; ok {
			lang = pref // the person chose a language in Settings
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE shroombrew_devices SET language=$2, region=$3, country=$4, last_seen=now(), account_id=COALESCE(NULLIF($5, 0), account_id) WHERE device_key=$1`,
		key, lang, cleanField(info.Region), cleanField(info.Country), accountID); err != nil {
		return "", "", err
	}
	return wallet, lang, tx.Commit(ctx)
}

func setLangCookie(w http.ResponseWriter, lang string) {
	http.SetCookie(w, &http.Cookie{Name: "shroombrew_lang", Value: lang, Path: "/", MaxAge: 60 * 60 * 24 * 365 * 5, SameSite: http.SameSiteLaxMode})
}

// regionGroupForDevice maps the console's reported region (a coarse group or an
// ISO country code) to the catalog region groups (US/EU/JP/KR). The coarse
// group selects which region-locked WAD a title serves, and the country cookie
// lets regionApp prefer a country-specific release (Germany, France, ...) when
// one exists. Missing or unknown region falls back to "" (regionFor defaults US).
func regionGroupForCountry(country string) string {
	switch strings.ToUpper(strings.TrimSpace(country)) {
	case "US", "CA", "MX":
		return "US"
	case "JP":
		return "JP"
	case "KR":
		return "KR"
	case "GB", "UK", "DE", "FR", "ES", "IT", "NL", "AU", "AT", "BE", "PT", "SE", "NO", "DK", "FI", "IE", "CH", "PL", "CZ", "GR", "RU":
		return "EU"
	}
	return ""
}

// normalizeRegionGroup accepts both the coarse group used in cookies and the
// region codes carried by ECS SOAP requests (USA/EUR/JPN/KOR).
func normalizeRegionGroup(region string) string {
	switch strings.ToUpper(strings.TrimSpace(region)) {
	case "US", "USA":
		return "US"
	case "EU", "EUR":
		return "EU"
	case "JP", "JPN":
		return "JP"
	case "KR", "KOR":
		return "KR"
	}
	return ""
}

func regionGroupForDevice(info deviceInfo) string {
	if rg := normalizeRegionGroup(info.Region); rg != "" {
		return rg
	}
	return regionGroupForCountry(info.Country)
}

func setRegionCookies(w http.ResponseWriter, info deviceInfo) {
	country := cleanField(info.Country)
	if country != "" {
		http.SetCookie(w, &http.Cookie{Name: "shroombrew_country", Value: country, Path: "/", MaxAge: 60 * 60 * 24 * 365 * 5, SameSite: http.SameSiteLaxMode})
	}
	if rg := regionGroupForDevice(info); rg != "" {
		http.SetCookie(w, &http.Cookie{Name: "shroombrew_region", Value: rg, Path: "/", MaxAge: 60 * 60 * 24 * 365 * 5, SameSite: http.SameSiteLaxMode})
	}
}

// deviceRegister is POSTed by the Wii client script (see compat.js).
func (s *storefront) deviceRegister(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !apiLimiter.allow("register:"+ipBucket(clientIP(r)), 30, time.Minute) {
		jsonOut(w, http.StatusTooManyRequests, map[string]interface{}{"ok": 0})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if r.ParseForm() != nil {
		jsonOut(w, 400, map[string]interface{}{"ok": 0})
		return
	}
	info := deviceInfo{
		ID: r.Form.Get("d"), Serial: r.Form.Get("s"), Wifi: r.Form.Get("w"), BT: r.Form.Get("b"),
		Language: r.Form.Get("l"), Country: r.Form.Get("c"), Region: r.Form.Get("r"),
	}
	key := info.key()
	if key == "" {
		jsonOut(w, 400, map[string]interface{}{"ok": 0})
		return
	}
	cookieWallet := ""
	if c, err := r.Cookie("shroombrew_wallet"); err == nil {
		cookieWallet = c.Value
	}
	token, account := r.Form.Get("t"), r.Form.Get("a")
	ok, why, accountID := deviceTokenVerified(r.Context(), info, token, account, clientIP(r))
	if !ok {
		// Not proven: never hand out or claim a console's wallet. The
		// language and region still follow the console.
		log.Printf("device register: wallet not linked (%s; token sent %v, account sent %v)", why, strings.TrimSpace(token) != "", strings.TrimSpace(account) != "")
		lang := wiiLangCode(info.Language, info.Country)
		if validWalletID(cookieWallet) && pool != nil {
			var pref string
			if pool.QueryRow(r.Context(), `SELECT value FROM shroombrew_prefs WHERE wallet=$1 AND key='lang'`, cookieWallet).Scan(&pref) == nil {
				if _, ok := supportedLangs[pref]; ok {
					lang = pref
				}
			}
		}
		setLangCookie(w, lang)
		setRegionCookies(w, info)
		// Without a token the shop has not registered yet: let the next page
		// try again. A wrong token will not get better by retrying.
		done := 0
		if strings.TrimSpace(token) != "" || (strings.TrimSpace(account) != "" && strings.TrimSpace(account) != "0") {
			done = 1
		}
		jsonOut(w, 200, map[string]interface{}{"ok": done, "lang": lang, "changed": done == 1 && langFor(r) != lang})
		return
	}
	log.Printf("device register: console verified (token sent %v, account sent %v)", strings.TrimSpace(token) != "", strings.TrimSpace(account) != "")
	wallet, lang, err := registerDeviceWallet(r.Context(), key, cookieWallet, info, accountID)
	if err != nil {
		jsonOut(w, 500, map[string]interface{}{"ok": 0})
		return
	}
	changed := langFor(r) != lang || cookieWallet != wallet
	setWalletCookie(w, r, wallet)
	setLangCookie(w, lang)
	setRegionCookies(w, info)
	jsonOut(w, 200, map[string]interface{}{"ok": 1, "lang": lang, "changed": changed})
}

// setLanguage lets a person pick a language in Settings. The choice is saved
// to their wallet so it survives the next launch; "auto" goes back to following
// the Wii System Menu language.
func (s *storefront) setLanguage(w http.ResponseWriter, r *http.Request) {
	set := r.URL.Query().Get("set")
	if set == "" && r.Method == http.MethodGet {
		s.languagePage(w, r)
		return
	}
	wallet := ""
	if c, err := r.Cookie("shroombrew_wallet"); err == nil && validWalletID(c.Value) {
		wallet = c.Value
	}
	if set == "auto" {
		if wallet != "" {
			_, _ = pool.Exec(r.Context(), `DELETE FROM shroombrew_prefs WHERE wallet=$1 AND key='lang'`, wallet)
			var lang string
			if pool.QueryRow(r.Context(), `SELECT language FROM shroombrew_devices WHERE wallet=$1`, wallet).Scan(&lang) == nil {
				setLangCookie(w, lang)
			}
		}
		http.Redirect(w, r, safeLocalPath(r.URL.Query().Get("return")), http.StatusSeeOther)
		return
	}
	if _, ok := supportedLangs[set]; !ok {
		http.Error(w, "Unknown language", http.StatusBadRequest)
		return
	}
	setLangCookie(w, set)
	if wallet != "" {
		_ = setPref(r.Context(), wallet, "lang", set)
	}
	http.Redirect(w, r, safeLocalPath(r.URL.Query().Get("return")), http.StatusSeeOther)
}
