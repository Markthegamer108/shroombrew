package main

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v4/pgxpool"
)

// needCommunityDB connects the disposable database, as the community test does.
func needCommunityDB(t *testing.T) {
	t.Helper()
	path := os.Getenv("SHOP_INTEGRATION_CONFIG")
	if path == "" {
		t.Skip("set SHOP_INTEGRATION_CONFIG for the database check")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cfg Config
	if err = xml.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	u := &url.URL{Scheme: "postgres", User: url.UserPassword(cfg.SQLUser, cfg.SQLPass), Host: cfg.SQLAddress, Path: "/" + cfg.SQLDB}
	p, err := pgxpool.Connect(ctx, u.String())
	if err != nil {
		t.Fatal("database unavailable")
	}
	before := pool
	pool = p
	t.Cleanup(func() { pool = before; p.Close() })
	initTestSecrets(t)
	for _, f := range []func() error{initShopWallets, initShopPurchases, initCommunity} {
		if err = f(); err != nil {
			t.Fatal(err)
		}
	}
}

func newTestWallet(t *testing.T, points int) string {
	t.Helper()
	id := randomWalletForTest(t)
	if _, err := walletBalance(id); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE shroombrew_wallets SET points=$2 WHERE id=$1`, id, points); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestCleanGiftName(t *testing.T) {
	for in, want := range map[string]string{
		"Mark": "Mark", " a\nb\x00 ": "ab", "abcdefghijklmnop": "abcdefghij", "\u202eevil": "evil", "": "",
	} {
		if got := cleanGiftName(in); got != want {
			t.Errorf("cleanGiftName(%q) = %q, want %q", in, got, want)
		}
	}
}

// Sending through the screens' own requests: friends, a wrong code, the
// answers B_22 reads, the message and Mii name, and the return after 45 days.
func TestGiftScreens(t *testing.T) {
	needCommunityDB(t)
	s, bg := testShop(t), context.Background()
	gap := giftSendGap
	giftSendGap = 0
	t.Cleanup(func() { giftSendGap = gap })
	var app catalogApp
	for _, a := range s.apps {
		if _, ok := s.downloadTarget(a); ok && classicPriceFor(a) > 0 && len(classicTitleIDForApp(a)) == 16 {
			app = a
			break
		}
	}
	if app.Slug == "" {
		t.Skip("no title with a price in the test catalog")
	}
	price := classicPriceFor(app)
	alice, bob := newTestWallet(t, price), newTestWallet(t, 0)
	code, err := ensureFriend(bg, bob)
	if err != nil {
		t.Fatal(err)
	}
	tid := classicTitleIDForApp(app)
	post := func(v url.Values) *httptest.ResponseRecorder {
		v.Set("csrf", csrfToken(alice))
		v.Set("titleId", tid)
		r := httptest.NewRequest("POST", "/gift", strings.NewReader(v.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.AddCookie(&http.Cookie{Name: "shroombrew_wallet", Value: alice})
		w := httptest.NewRecorder()
		s.giftPage(w, r)
		return w
	}
	if w := post(url.Values{"action": {"friend"}, "code": {"AAAA-BBBB-CCCC"}}); !strings.Contains(w.Header().Get("Location"), "G_03.html?kind=err") {
		t.Fatalf("wrong code went to %q", w.Header().Get("Location"))
	}
	if w := post(url.Values{"action": {"friend"}, "code": {strings.ToLower(code)}}); !strings.HasSuffix(w.Header().Get("Location"), "&recipient="+code) {
		t.Fatalf("friend code went to %q", w.Header().Get("Location"))
	}
	send := url.Values{"code": {code}, "message": {"Hi\r\n<b>"}, "from": {"Alice"}}
	if w := post(send); w.Body.String() != "OK\n0" {
		t.Fatalf("send answered %q", w.Body.String())
	}
	if w := post(send); !strings.HasPrefix(w.Body.String(), "NO\n") {
		t.Fatalf("second send answered %q", w.Body.String())
	}
	in, _, err := s.listGifts(bg, bob)
	if err != nil || len(in) != 1 || in[0].Message != "Hi\n<b>" || !strings.HasPrefix(in[0].sender(), "Alice (") {
		t.Fatalf("gift arrived as %+v, %v", in, err)
	}
	if list, err := giftFriends(bg, alice); err != nil || len(list) != 1 || list[0].Code != code {
		t.Fatalf("alice's friends: %+v, %v", list, err)
	}
	if list, err := giftFriends(bg, bob); err != nil || len(list) != 1 || list[0].Name != "Alice" {
		t.Fatalf("bob's friends: %+v, %v", list, err)
	}
	if n, err := s.returnOldGifts(bg); err != nil || n != 0 {
		t.Fatalf("a new gift was returned (%d, %v)", n, err)
	}
	if _, err = pool.Exec(bg, `UPDATE shroombrew_gifts SET created_at=now()-interval '46 days' WHERE id=$1`, in[0].ID); err != nil {
		t.Fatal(err)
	}
	if n, err := s.returnOldGifts(bg); err != nil || n != 1 {
		t.Fatalf("old gift not returned (%d, %v)", n, err)
	}
	if p, _ := walletBalance(alice); p != price {
		t.Fatalf("alice has %d points, want %d", p, price)
	}
}

func TestGiftScreenSlots(t *testing.T) {
	s := testShop(t)
	r := httptest.NewRequest("GET", "/oss/serv/B_22.html?titleId=nonsense&recipient=x", nil)
	w := httptest.NewRecorder()
	if _, ok := s.giftPageFill(w, r, "/oss/serv/B_22.html", "{{SB_ID}}"); ok || w.Code != http.StatusSeeOther {
		t.Fatalf("unknown title was shown (%d)", w.Code)
	}
}
