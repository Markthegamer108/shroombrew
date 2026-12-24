package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// Wii Points here are free, local play credits. No Nintendo account or payment is used.
func initShopWallets() error {
	_, err := pool.Exec(context.Background(), `CREATE TABLE IF NOT EXISTS shroombrew_wallets (
		id text PRIMARY KEY, points integer NOT NULL DEFAULT 0 CHECK (points >= 0),
		updated_at timestamptz NOT NULL DEFAULT now())`)
	return err
}

// New wallet rows are limited per network. Every request without a wallet
// cookie (or with a made-up one) used to add a row, so one client could fill
// the table with empty wallets faster than pruneEmptyWallets removes them.
// A household creates a handful at most; existing wallets are never limited.
const (
	maxNewWalletsPerNet = 60
	newWalletWindow     = time.Hour
)

var (
	errWalletLimit = errors.New("too many new wallets from this network")
	walletLimiter  = newRateLimiter()
)

func walletID(w http.ResponseWriter, r *http.Request) (string, error) {
	value := ""
	if c, err := r.Cookie("shroombrew_wallet"); err == nil && validWalletID(c.Value) {
		value = c.Value
	} else {
		if value, err = randomHex(16); err != nil {
			return "", err
		}
	}
	if err := ensureWalletRow(r, value); err != nil {
		if err == errWalletLimit {
			// No address in the log: the privacy page says it is not stored.
			log.Printf("wallet: new wallet refused (limit %d per network per %s)", maxNewWalletsPerNet, newWalletWindow)
		}
		return "", err
	}
	setWalletCookie(w, r, value) // sliding expiry: every visit renews it
	return value, nil
}

// ensureWalletRow creates the wallet's row if it does not exist yet, counting
// the creation against the client's network.
func ensureWalletRow(r *http.Request, id string) error {
	if pool == nil {
		return nil
	}
	ctx := r.Context()
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM shroombrew_wallets WHERE id=$1)`, id).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	// Public traffic always arrives through nginx with X-Real-IP, so a
	// loopback address here is the operator's own tools or tests.
	ip := clientIP(r)
	if p := net.ParseIP(ip); (p == nil || !p.IsLoopback()) &&
		!walletLimiter.allow("wallet-new:"+ipBucket(ip), maxNewWalletsPerNet, newWalletWindow) {
		return errWalletLimit
	}
	_, err := pool.Exec(ctx, `INSERT INTO shroombrew_wallets (id) VALUES ($1) ON CONFLICT (id) DO NOTHING`, id)
	return err
}

func walletBalance(id string) (int, error) {
	var points int
	err := pool.QueryRow(context.Background(), `INSERT INTO shroombrew_wallets (id) VALUES ($1)
		ON CONFLICT (id) DO UPDATE SET id = EXCLUDED.id RETURNING points`, id).Scan(&points)
	return points, err
}

var errFreePointsOff = errors.New("free points are disabled; redeem a card number instead")

// Free points predate Wii Points cards. They stay off unless an operator sets
// SHROOMBREW_FREE_POINTS=1 (used by tests and local development).
func walletAdd(id string) (int, error) {
	if os.Getenv("SHROOMBREW_FREE_POINTS") != "1" {
		return 0, errFreePointsOff
	}
	var points int
	err := pool.QueryRow(context.Background(), `INSERT INTO shroombrew_wallets (id, points) VALUES ($1, 100)
		ON CONFLICT (id) DO UPDATE SET points = shroombrew_wallets.points + 100,
		updated_at = now() RETURNING points`, id).Scan(&points)
	if err == nil {
		_ = ledgerAdd(context.Background(), pool, id, 100, "free", "")
	}
	return points, err
}

func walletSpend(id string, price int) (bool, error) {
	result, err := pool.Exec(context.Background(), `UPDATE shroombrew_wallets SET points = points - $2,
		updated_at = now() WHERE id = $1 AND points >= $2`, id, price)
	ok := err == nil && result.RowsAffected() == 1
	if ok && price > 0 {
		_ = ledgerAdd(context.Background(), pool, id, -price, "purchase", "")
	}
	return ok, err
}

func walletRefund(id string, price int) {
	_, _ = pool.Exec(context.Background(), `UPDATE shroombrew_wallets SET points = points + $2,
		updated_at = now() WHERE id = $1`, id, price)
	if price > 0 {
		_ = ledgerAdd(context.Background(), pool, id, price, "refund", "")
	}
}

func writeShopPage(w http.ResponseWriter, title, content string) {
	writeShopPageOpts(w, title, content, true)
}

func writeShopPageOpts(w http.ResponseWriter, title, content string, topHelp bool) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// These pages show live balances and change with each deploy; the
	// console's browser would otherwise reuse an old copy.
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(shopShellOpts(title, content, topHelp)))
}

func (s *storefront) pointsPage(w http.ResponseWriter, r *http.Request) {
	id, err := walletID(w, r)
	if err != nil {
		http.Error(w, "Wallet unavailable", 500)
		return
	}
	if r.Method == http.MethodPost {
		if _, err := walletAdd(id); err != nil {
			http.Error(w, "Wallet unavailable", 500)
			return
		}
		http.Redirect(w, r, "/points", http.StatusSeeOther)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", 405)
		return
	}
	balance, err := walletBalance(id)
	if err != nil {
		http.Error(w, "Wallet unavailable", 500)
		return
	}
	content := fmt.Sprintf(`<div class="panel plain"><p class="center">Wii Points: <span class="big">%d</span></p><p class="center">Add 100 free Shroombrew points each time you press the button. No real money is involved.</p><form method="post" action="/points"><p class="center">%s</p></form></div><div class="foot">%s</div>`, balance, uiSubmit("", "", "Add 100 Wii Points"), uiButton("/oss/serv/W_03.html", "Back"))
	writeShopPage(w, "Add Wii Points", content)
}

// balanceWallet is the wallet whose balance a page shows ("" if there is none
// to be had), and whether to look it up at all. A console's first pages ask
// for the balance while its report (/device/register) is still under way. If
// this answer came last with a wallet cookie of its own, it would replace the
// console's wallet by a new, empty one, so until the console is known this
// neither makes a wallet nor touches the cookie.
func balanceWallet(w http.ResponseWriter, r *http.Request) (string, bool) {
	if isWiiClient(r) {
		if reg, err := r.Cookie("shroombrew_reg"); err != nil || reg.Value != "1" {
			c, err := r.Cookie("shroombrew_wallet")
			if err != nil || !validWalletID(c.Value) {
				return "", false
			}
			return c.Value, true
		}
	}
	id, err := walletID(w, r)
	if err != nil {
		return "", true
	}
	return id, true
}

func (s *storefront) balanceJS(w http.ResponseWriter, r *http.Request) {
	balance := 0
	if id, ask := balanceWallet(w, r); ask {
		if id == "" {
			http.Error(w, "Wallet unavailable", 500)
			return
		}
		var err error
		if balance, err = walletBalance(id); err != nil {
			http.Error(w, "Wallet unavailable", 500)
			return
		}
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	fmt.Fprintf(w, `var shroombrewPoints=%d;try{if(parent!==window)parent.points=shroombrewPoints;}catch(e){} (function(){var n=document.getElementById('currentBalance');if(n)n.innerHTML=shroombrewPoints;})();`, balance)
}

func (s *storefront) simpleInfo(w http.ResponseWriter, r *http.Request) {
	title := "Shroombrew Help"
	text := "Browse homebrew titles, add free Wii Points, and use the Download to SD button to get a pairing code for the Shroombrew Installer in the Homebrew Channel."
	switch r.URL.Path {
	case "/oss/serv/W_02.html", "/news":
		title = "Important Info"
		text = "Welcome to Shroombrew! Browse homebrew and use free Wii Points. Downloads use the Shroombrew Installer on your SD card."
	case "/activity":
		title = "Account Activity"
		text = "Your free Wii Points balance and downloads are part of this Shroombrew wallet."
	case "/downloaded":
		title = "Titles You've Downloaded"
		text = "Completed downloads appear on the SD card in the apps folder. Open them from the Homebrew Channel."
	case "/settings":
		title = "Settings and Features"
		text = "Shroombrew is a community homebrew catalog. Use Add Wii Points to earn free play credits."
	case "/controllers":
		title = "Compatible Controllers"
		id := strings.ToUpper(r.URL.Query().Get("titleId"))
		for _, app := range s.apps {
			if classicTitleIDForApp(app) == id {
				text = app.fullName() + ": " + strings.Join(app.Peripherals, ", ")
				break
			}
		}
	}
	body := `<p>` + html.EscapeString(text) + `</p>`
	if item, ok := pickedNews(r); ok && (r.URL.Path == "/oss/serv/W_02.html" || r.URL.Path == "/news") {
		body = newsHTML(item, "en")
	}
	content := `<div class="panel plain">` + body + `</div><div class="foot"><a class="opt" href="javascript:history.back()">Back</a>` + uiButton("/oss/serv/W_03.html", "Shop Home") + `</div>`
	writeShopPage(w, title, content)
}

// pruneEmptyWallets deletes wallet rows that hold no points, have not changed
// for two days and that no other table refers to. Reading a balance creates
// the row, so every cookie-less request used to leave one behind. A deleted
// row is the same as one never created: the next visit makes it again.
// The referring tables come from the database's own foreign keys, so a
// wallet anything points at is never touched.
func pruneEmptyWallets(ctx context.Context) (int64, error) {
	rows, err := pool.Query(ctx, `
	 SELECT quote_ident(n.nspname) || '.' || quote_ident(t.relname), quote_ident(a.attname)
	   FROM pg_constraint c
	   JOIN pg_class t ON t.oid = c.conrelid
	   JOIN pg_namespace n ON n.oid = t.relnamespace
	   JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = ANY(c.conkey)
	  WHERE c.contype = 'f' AND c.confrelid = 'shroombrew_wallets'::regclass`)
	if err != nil {
		return 0, err
	}
	var guards []string
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			rows.Close()
			return 0, err
		}
		guards = append(guards, fmt.Sprintf(" AND NOT EXISTS (SELECT 1 FROM %s x WHERE x.%s = w.id)", table, column))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	res, err := pool.Exec(ctx, `DELETE FROM shroombrew_wallets w WHERE w.points = 0 AND w.updated_at < now() - interval '2 days'`+strings.Join(guards, ""))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

func startWalletPruner() {
	go func() {
		for {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			if n, err := pruneEmptyWallets(ctx); err != nil {
				log.Printf("wallet prune: %v", err)
			} else if n > 0 {
				log.Printf("wallet prune: removed %d empty wallets", n)
			}
			cancel()
			time.Sleep(time.Hour)
		}
	}()
}
