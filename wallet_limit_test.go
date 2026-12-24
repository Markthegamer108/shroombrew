package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestNewWalletLimit: one network may create maxNewWalletsPerNet wallets per
// window; after that new wallets are refused, while existing wallets and
// other networks keep working.
func TestNewWalletLimit(t *testing.T) {
	privacyDB(t)
	before := walletLimiter
	walletLimiter = newRateLimiter()
	t.Cleanup(func() { walletLimiter = before })

	request := func(addr, cookie string) (string, error) {
		r := httptest.NewRequest(http.MethodGet, "/points/buy", nil)
		r.RemoteAddr = addr
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: "shroombrew_wallet", Value: cookie})
		}
		return walletID(httptest.NewRecorder(), r)
	}
	var made []string
	t.Cleanup(func() {
		for _, id := range made {
			_, _ = pool.Exec(ctx, `DELETE FROM shroombrew_wallets WHERE id=$1`, id)
		}
	})
	const addr = "198.51.100.7:4000"
	var first string
	for i := 0; i < maxNewWalletsPerNet; i++ {
		id, err := request(addr, "")
		if err != nil {
			t.Fatalf("wallet %d refused: %v", i+1, err)
		}
		made = append(made, id)
		if first == "" {
			first = id
		}
		var n int
		if err = pool.QueryRow(ctx, `SELECT count(*) FROM shroombrew_wallets WHERE id=$1`, id).Scan(&n); err != nil || n != 1 {
			t.Fatalf("wallet row %s not created (n=%d, err=%v)", id, n, err)
		}
	}
	if _, err := request(addr, ""); err != errWalletLimit {
		t.Fatalf("over the limit: err = %v, want errWalletLimit", err)
	}
	// A made-up cookie is a new wallet too.
	if _, err := request(addr, "0123456789abcdef0123456789abcdef"); err != errWalletLimit {
		t.Fatalf("made-up cookie over the limit: err = %v, want errWalletLimit", err)
	}
	// An existing wallet still works from the same network.
	if id, err := request(addr, first); err != nil || id != first {
		t.Fatalf("existing wallet: id=%q err=%v", id, err)
	}
	// Another network is not affected.
	id, err := request("203.0.113.9:4000", "")
	if err != nil {
		t.Fatalf("other network refused: %v", err)
	}
	made = append(made, id)
	// Loopback (local tools, tests) is not counted; public traffic comes via
	// nginx with X-Real-IP, which counts against the real address.
	for i := 0; i < maxNewWalletsPerNet+1; i++ {
		id, err := request("127.0.0.1:4000", "")
		if err != nil {
			t.Fatalf("loopback refused: %v", err)
		}
		made = append(made, id)
	}
	r := httptest.NewRequest(http.MethodGet, "/points/buy", nil)
	r.RemoteAddr = "127.0.0.1:4000"
	r.Header.Set("X-Real-IP", "198.51.100.7")
	if _, err := walletID(httptest.NewRecorder(), r); err != errWalletLimit {
		t.Fatalf("proxied over-limit client: err = %v, want errWalletLimit", err)
	}
}
