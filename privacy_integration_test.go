package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	wiino "github.com/RiiConnect24/wiino/golang"
	"github.com/jackc/pgx/v4/pgxpool"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/seal"
)

// privacyDB connects to the disposable test database and makes the WiiSOAP
// tables the way database.sql does.
func privacyDB(t *testing.T) {
	t.Helper()
	configPath := os.Getenv("SHOP_INTEGRATION_CONFIG")
	if configPath == "" {
		t.Skip("set SHOP_INTEGRATION_CONFIG for the database check")
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	var cfg Config
	if err = xml.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	u := &url.URL{Scheme: "postgres", User: url.UserPassword(cfg.SQLUser, cfg.SQLPass), Host: cfg.SQLAddress, Path: "/" + cfg.SQLDB}
	testPool, err := pgxpool.Connect(ctx, u.String())
	if err != nil {
		t.Fatal("database unavailable")
	}
	before := pool
	pool = testPool
	t.Cleanup(func() { pool = before; testPool.Close() })
	if _, err = pool.Exec(ctx, `
	 CREATE TABLE IF NOT EXISTS userbase (device_id bigint NOT NULL, device_token varchar(21) NOT NULL,
	  device_token_hashed varchar(32) NOT NULL, account_id integer NOT NULL PRIMARY KEY, region varchar(3), serial_number varchar(12));
	 CREATE UNIQUE INDEX IF NOT EXISTS userbase_device_token_uindex ON userbase(device_token);
	 CREATE TABLE IF NOT EXISTS owned_titles (account_id integer NOT NULL, title_id varchar(16) NOT NULL, version integer,
	  item_id integer, date_purchased timestamp NOT NULL DEFAULT now());`); err != nil {
		t.Fatal(err)
	}
	initTestSecrets(t)
	for _, f := range []func() error{initUserbaseKey, initShopWallets, initShopPurchases, initPlayRewards, initCommunity} {
		if err = f(); err != nil {
			t.Fatal(err)
		}
	}
	mode := deviceCertMode
	deviceCertMode = "off"
	t.Cleanup(func() { deviceCertMode = mode })
}

func validDeviceCode(t *testing.T) string {
	for id := uint64(1000000000000000 + rand.Int63n(1e12)); ; id++ {
		if wiino.NWC24CheckUserID(id) == 0 {
			return fmt.Sprint(id)
		}
	}
}

var xmlField = func(name string) *regexp.Regexp { return regexp.MustCompile("<" + name + ">([^<]*)</" + name + ">") }

func iasCall(t *testing.T, action string, handler func(*Envelope), fields string) (errorCode string, reply string) {
	t.Helper()
	body := `<?xml version="1.0"?><soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ias="urn:ias.wsapi.broadon.com"><soapenv:Body><ias:` + action + `>` +
		`<ias:Version>2.0</ias:Version><ias:MessageId>1</ias:MessageId>` + fields + `</ias:` + action + `></soapenv:Body></soapenv:Envelope>`
	e, err := NewEnvelope("ias", action, []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	handler(e)
	_, reply = e.becomeXML()
	m := xmlField("ErrorCode").FindStringSubmatch(reply)
	if m == nil {
		t.Fatalf("%s: no ErrorCode in %s", action, reply)
	}
	return m[1], reply
}

func field(t *testing.T, reply, name string) string {
	t.Helper()
	m := xmlField(name).FindStringSubmatch(reply)
	if m == nil {
		t.Fatalf("no %s in %s", name, reply)
	}
	return m[1]
}

func TestSerialPrivacyAndRemoveAccountIntegration(t *testing.T) {
	privacyDB(t)
	bg := context.Background()
	key, _ := seal.GenerateKey()
	pub := filepath.Join(t.TempDir(), "owner.pub")
	_ = os.WriteFile(pub, []byte(key.Public().String()+"\n"), 0o644)
	t.Setenv("SHROOMBREW_OWNER_KEY", pub)
	if err := initOwnerKey(); err != nil || ownerKey == nil {
		t.Fatalf("owner key: %v", err)
	}
	t.Cleanup(func() { ownerKey = nil })

	device := 900000000 + rand.Int63n(90000000)
	serial := fmt.Sprintf("TS%09d", rand.Int63n(1e9))
	id := func(d int64) string {
		return fmt.Sprintf("<ias:DeviceId>%d</ias:DeviceId><ias:Country>US</ias:Country><ias:Language>en</ias:Language>", d)
	}
	reg := func(d int64, s string) string {
		return id(d) + `<ias:Region>USA</ias:Region><ias:RegisterRegion>USA</ias:RegisterRegion>` +
			`<ias:SerialNumber>` + s + `</ias:SerialNumber><ias:DeviceCode>` + validDeviceCode(t) + `</ias:DeviceCode>`
	}

	// 1. A new console: the database gets a fingerprint and a sealed copy.
	code, reply := iasCall(t, "Register", register, reg(device, serial))
	if code != "0" {
		t.Fatalf("Register: %s", reply)
	}
	account := field(t, reply, "AccountId")
	var stored, sealed string
	if err := pool.QueryRow(bg, `SELECT serial_number, serial_sealed FROM userbase WHERE device_id=$1`, device).Scan(&stored, &sealed); err != nil {
		t.Fatal(err)
	}
	if stored != serialRef(serial) || stored == serial {
		t.Fatalf("serial_number = %q, want the fingerprint", stored)
	}
	if got, err := seal.OpenValue(sealed, key); err != nil || got != serial {
		t.Fatalf("sealed copy opens to %q, %v", got, err)
	}

	// 2. It is recognised by its serial, and registering again (ec.cfg lost)
	// hands back the same account.
	code, reply = iasCall(t, "SyncRegistration", syncRegistration, id(device)+`<ias:Region>USA</ias:Region><ias:SerialNumber>`+serial+`</ias:SerialNumber>`)
	if code != "0" || field(t, reply, "AccountId") != account {
		t.Fatalf("SyncRegistration: %s", reply)
	}
	if code, reply = iasCall(t, "Register", register, reg(device, serial)); code != "0" || field(t, reply, "AccountId") != account {
		t.Fatalf("second Register: %s", reply)
	}
	if code, _ = iasCall(t, "SyncRegistration", syncRegistration, id(device)+`<ias:Region>USA</ias:Region><ias:SerialNumber>XX000000000</ias:SerialNumber>`); code == "0" {
		t.Fatal("a wrong serial recovered the account")
	}

	// 3. An account from before fingerprints keeps working and is converted;
	// a device that must stay as it is, is left alone.
	legacy, kept := device+1, device+2
	legacySerial, keptSerial := fmt.Sprintf("LG%09d", rand.Int63n(1e9)), fmt.Sprintf("KP%09d", rand.Int63n(1e9))
	legacyAccount, keptAccount := 100000000+rand.Int63n(800000000), 100000000+rand.Int63n(800000000)
	for _, r := range []struct {
		d, a int64
		s    string
	}{{legacy, legacyAccount, legacySerial}, {kept, keptAccount, keptSerial}} {
		tok := RandString(21)
		if _, err := pool.Exec(bg, `INSERT INTO userbase(device_id, device_token, device_token_hashed, account_id, region, serial_number) VALUES($1,$2,$3,$4,'USA',$5)`,
			r.d, tok, "00000000000000000000000000000000", r.a, r.s); err != nil {
			t.Fatal(err)
		}
	}
	if code, reply = iasCall(t, "Register", register, reg(legacy, legacySerial)); code != "0" || field(t, reply, "AccountId") != fmt.Sprint(legacyAccount) {
		t.Fatalf("Register of an old account: %s", reply)
	}
	var rows int
	_ = pool.QueryRow(bg, `SELECT count(*) FROM userbase WHERE device_id=$1`, legacy).Scan(&rows)
	if rows != 1 {
		t.Fatalf("old account has %d rows after registering again, want 1", rows)
	}
	legacyWallet, _, err := registerDeviceWallet(bg, deviceInfo{ID: fmt.Sprint(legacy), Serial: legacySerial}.key(), "", deviceInfo{ID: fmt.Sprint(legacy), Serial: legacySerial}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = adminPrivacy(bg, []string{"seal-serials", "--keep-device", fmt.Sprint(kept), "--yes"}); err != nil {
		t.Fatal(err)
	}
	_ = pool.QueryRow(bg, `SELECT serial_number, serial_sealed FROM userbase WHERE device_id=$1`, legacy).Scan(&stored, &sealed)
	if got, _ := seal.OpenValue(sealed, key); stored != serialRef(legacySerial) || got != legacySerial {
		t.Fatalf("old account not converted: %q", stored)
	}
	_ = pool.QueryRow(bg, `SELECT serial_number FROM userbase WHERE device_id=$1`, kept).Scan(&stored)
	if stored != keptSerial {
		t.Fatalf("--keep-device row changed to %q", stored)
	}
	var linked int64
	_ = pool.QueryRow(bg, `SELECT account_id FROM shroombrew_devices WHERE wallet=$1`, legacyWallet).Scan(&linked)
	if linked != legacyAccount {
		t.Fatalf("old wallet linked to account %d, want %d", linked, legacyAccount)
	}
	if code, reply = iasCall(t, "SyncRegistration", syncRegistration, id(legacy)+`<ias:Region>USA</ias:Region><ias:SerialNumber>`+legacySerial+`</ias:SerialNumber>`); code != "0" {
		t.Fatalf("converted account not recognised: %s", reply)
	}

	// 4. Remove Wii Shop Channel Account deletes the account and its wallet;
	// a gift someone else sent it goes back to them; their wallet stays.
	info := deviceInfo{ID: fmt.Sprint(device), Serial: serial}
	var acct int64
	fmt.Sscan(account, &acct)
	wallet, _, err := registerDeviceWallet(bg, info.key(), "", info, acct)
	if err != nil {
		t.Fatal(err)
	}
	friend := randomWalletForTest(t)
	if _, err = walletBalance(friend); err != nil {
		t.Fatal(err)
	}
	if _, err = ensureFriend(bg, wallet); err != nil {
		t.Fatal(err)
	}
	if _, err = ensureFriend(bg, friend); err != nil {
		t.Fatal(err)
	}
	var before int
	_ = pool.QueryRow(bg, `SELECT points FROM shroombrew_wallets WHERE id=$1`, friend).Scan(&before)
	steps := []string{
		`UPDATE shroombrew_friends SET referred_by=$1 WHERE wallet=$2`,
		`INSERT INTO shroombrew_gifts(id, from_wallet, to_wallet, slug, price) VALUES(md5(random()::text), $2, $1, 'demo', 50)`,
		`INSERT INTO shroombrew_purchases(wallet, slug, price) SELECT $1, 'demo', 100 WHERE $2::text IS NOT NULL`,
		`INSERT INTO shroombrew_prefs(wallet, key, value) SELECT $1, 'lang', 'de' WHERE $2::text IS NOT NULL`,
	}
	for _, q := range steps {
		if _, err = pool.Exec(bg, q, wallet, friend); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if _, err = pool.Exec(bg, `INSERT INTO owned_titles(account_id, title_id, version) VALUES($1, '0001000144454d4f', 1)`, acct); err != nil {
		t.Fatal(err)
	}
	if _, err = adminPrivacy(bg, []string{"data", serial}); err != nil {
		t.Fatalf("data: %v", err)
	}
	if code, reply = iasCall(t, "Unregister", unregister, id(device)+`<ias:Region>USA</ias:Region><ias:AccountId>`+account+`</ias:AccountId>`); code != "0" {
		t.Fatalf("Unregister: %s", reply)
	}
	count := func(q string, args ...interface{}) int {
		var n int
		if err := pool.QueryRow(bg, q, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	for q, want := range map[string]int{
		`SELECT count(*) FROM userbase WHERE device_id=$1`:                                0,
		`SELECT count(*) FROM owned_titles WHERE account_id=$2`:                           0,
		`SELECT count(*) FROM shroombrew_wallets WHERE id=$3`:                             0,
		`SELECT count(*) FROM shroombrew_devices WHERE wallet=$3`:                         0,
		`SELECT count(*) FROM shroombrew_gifts WHERE to_wallet=$3`:                        0,
		`SELECT count(*) FROM shroombrew_purchases WHERE wallet=$3`:                       0,
		`SELECT count(*) FROM shroombrew_wallets WHERE id=$4`:                             1,
		`SELECT count(*) FROM shroombrew_friends WHERE wallet=$4 AND referred_by IS NULL`: 1,
	} {
		if got := count(q+` AND $1::bigint IS NOT NULL AND $2::bigint IS NOT NULL AND $3::text IS NOT NULL AND $4::text IS NOT NULL`, device, acct, wallet, friend); got != want {
			t.Errorf("%s = %d, want %d", q, got, want)
		}
	}
	var after int
	_ = pool.QueryRow(bg, `SELECT points FROM shroombrew_wallets WHERE id=$1`, friend).Scan(&after)
	if after != before+50 {
		t.Errorf("sender has %d points after the refund, want %d", after, before+50)
	}

	// 5. The operator's forget by serial number, for someone who asks.
	if _, err = adminPrivacy(bg, []string{"forget", legacySerial, "--yes"}); err != nil {
		t.Fatal(err)
	}
	if n := count(`SELECT count(*) FROM userbase WHERE device_id=$1`, legacy); n != 0 {
		t.Fatalf("forget left %d rows", n)
	}
	if n := count(`SELECT count(*) FROM shroombrew_wallets WHERE id=$1`, legacyWallet); n != 0 {
		t.Fatal("forget left the wallet")
	}
	_, _ = pool.Exec(bg, `DELETE FROM userbase WHERE device_id=$1`, kept)
	var friendFC string
	_ = pool.QueryRow(bg, `SELECT code FROM shroombrew_friends WHERE wallet=$1`, friend).Scan(&friendFC)
	if _, err = adminPrivacy(bg, []string{"forget-wallet", friendFC, "--yes"}); err != nil {
		t.Fatal(err)
	}
}
