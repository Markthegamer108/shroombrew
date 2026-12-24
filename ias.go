//	Copyright (C) 2018-2020 CornierKhan1
//
//	WiiSOAP is SOAP Server Software, designed specifically to handle Wii Shop Channel SOAP.
//
//    This program is free software: you can redistribute it and/or modify
//    it under the terms of the GNU Affero General Public License as published
//    by the Free Software Foundation, either version 3 of the License, or
//    (at your option) any later version.
//
//    This program is distributed in the hope that it will be useful,
//    but WITHOUT ANY WARRANTY; without even the implied warranty of
//    MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
//    GNU Affero General Public License for more details.
//
//    You should have received a copy of the GNU Affero General Public License
//    along with this program.  If not, see http://www.gnu.org/licenses/.

package main

import (
	"bufio"
	"crypto/md5"
	cryptorand "crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	wiino "github.com/RiiConnect24/wiino/golang"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v4"
	"log"
	"math"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
)

// syncTokenMatches accepts the raw token, ST-raw, or WT-md5 forms used by
// different EC client paths.
func syncTokenMatches(requestToken, storedToken string) bool {
	if subtle.ConstantTimeCompare([]byte(requestToken), []byte(storedToken)) == 1 {
		return true
	}
	if strings.HasPrefix(requestToken, "ST-") &&
		subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(requestToken, "ST-")), []byte(storedToken)) == 1 {
		return true
	}
	if strings.HasPrefix(requestToken, "WT-") {
		sum := fmt.Sprintf("%x", md5.Sum([]byte(storedToken)))
		return subtle.ConstantTimeCompare([]byte(strings.TrimPrefix(requestToken, "WT-")), []byte(sum)) == 1
	}
	return false
}

// registrationCountry returns the console's own country. The upstream server
// hard-coded "DE", which made US/JP consoles see an account-country mismatch
// and loop back to the country-change page after registering.
func registrationCountry(e *Envelope) string {
	if c := strings.TrimSpace(e.Country()); c != "" {
		return c
	}
	return "US"
}

const (
	// serial_number gets the fingerprint, serial_sealed the sealed serial
	// (serial_privacy.go).
	PrepareUserStatement = `INSERT INTO userbase
		(device_id, device_token, device_token_hashed, account_id, region, serial_number, serial_sealed)
	VALUES ($1, $2, $3, $4, $5, $6, $7)`
	// A Wii number can have several accounts, one per serial number (see
	// initUserbaseKey), so this returns every row for it.
	SyncUserStatement = `SELECT 
		account_id, device_token, serial_number
	FROM userbase WHERE 
		region = $1 AND
		device_id = $2`
	// $2 is the plain serial (rows from before fingerprints), $4 its fingerprint.
	CheckUserStatement = `SELECT
		1
	FROM userbase WHERE
		device_id = $1 AND
		serial_number IN ($2, $4) AND
		region = $3`
)

// initUserbaseKey makes an account belong to a Wii number *and* serial number.
// One account per Wii number made a second console with the same number (a
// Dolphin NAND built from a real Wii's keys, or every Dolphin install using
// Dolphin's built-in keys) collide with the first. A different serial now gets
// its own account; the same serial still gets the account it already owns.
// The new index is created before the old one is dropped, so the table is
// never without a uniqueness rule. Existing rows are not changed.
func initUserbaseKey() error {
	if err := initSerialColumns(); err != nil {
		return err
	}
	_, err := pool.Exec(ctx, `
	 CREATE UNIQUE INDEX IF NOT EXISTS userbase_device_serial_uindex ON userbase(device_id, serial_number);
	 DROP INDEX IF EXISTS userbase_device_id_uindex;`)
	return err
}

// registrationFor picks this console's row among a Wii number's accounts:
// the one whose device token the request carries, or else the one with the
// request's serial number. A Wii number alone never selects an account.
func registrationFor(e *Envelope) (accountId int64, deviceToken, serialNumber string, err error) {
	rows, err := pool.Query(ctx, SyncUserStatement, e.Region(), e.DeviceId())
	if err != nil {
		return 0, "", "", err
	}
	defer rows.Close()
	reqToken, _ := e.getKey("DeviceToken")
	reqSerial, _ := e.getKey("SerialNumber")
	found := false
	for rows.Next() {
		var id int64
		var token, serial string
		if err = rows.Scan(&id, &token, &serial); err != nil {
			return 0, "", "", err
		}
		if reqToken != "" {
			if syncTokenMatches(reqToken, token) {
				return id, token, serial, nil
			}
		} else if serialMatches(serial, reqSerial) {
			return id, token, serial, nil
		}
		found = true
	}
	if err = rows.Err(); err != nil {
		return 0, "", "", err
	}
	if !found {
		return 0, "", "", pgx.ErrNoRows
	}
	if reqToken != "" {
		return 0, "", "", errors.New("device token does not match")
	}
	return 0, "", "", errors.New("missing or mismatched serial number")
}

func checkRegistration(e *Envelope) {
	serialNo, err := e.getKey("SerialNumber")
	if err != nil {
		e.Error(5, "missing serial number", err)
		return
	}

	// We'll utilize our sync user statement.
	query := pool.QueryRow(ctx, CheckUserStatement, e.DeviceId(), serialNo, e.Region(), serialRef(serialNo))
	err = query.Scan(nil)

	// Formulate our response
	e.AddKVNode("OriginalSerialNumber", serialNo)
	// The console fills ECDeviceInfo.accountCountry and extAccountId from this
	// reply. Without them a registered console can still report "device is not
	// registered" (-4042) when a purchase starts.
	e.AddKVNode("Country", registrationCountry(e))
	e.AddKVNode("ExtAccountId", "")

	if err != nil {
		// We're either unregistered, or a database error occurred.
		if err == pgx.ErrNoRows {
			e.AddKVNode("DeviceStatus", DeviceStatusUnregistered)
		} else {
			log.Printf("error executing statement: %v\n", err)
			e.Error(5, "server-side error", err)
		}
	} else {
		// Already registered. The shop only asks when it has lost its account
		// ID or device token (ec.cfg), and "registered" sends it on to
		// GetRegistrationInfo, which carries no serial number to check (only a
		// device certificate). "Unregistered" sends it through the terms page
		// to Register instead, which checks the serial number and hands back
		// the account the console already owns.
		e.AddKVNode("DeviceStatus", DeviceStatusUnregistered)
	}
}

func getChallenge(e *Envelope) {
	// The official Wii Shop Channel requests a Challenge from the server, and promptly disregards it.
	// (Sometimes, it may not request a challenge at all.) No attempt is made to validate the response.
	// It then uses another hard-coded value in place of this returned value entirely in any situation.
	// For this reason, we consider it irrelevant.
	e.AddKVNode("Challenge", SharedChallenge)
}

func getRegistrationInfo(e *Envelope) {
	// GetRegistrationInfo is SyncRegistration with authentication and an additional key.
	syncRegistration(e)

	// This _must_ be POINTS.
	// It does not appear to be observed by any known client,
	// but is sent by Nintendo in official requests.
	e.AddKVNode("Currency", "POINTS")
}

func getWhitelistedSerialNumbers() ([]string, error) {
	file, err := os.Open("whitelist.txt")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// Read each line
	var sns []string
	for scanner.Scan() {
		sns = append(sns, scanner.Text())

	}

	// Check for errors during scanning
	if err = scanner.Err(); err != nil {
		return nil, err
	}

	return sns, nil
}

func serialWhitelisted(serialNumber string) error {
	if !whitelistEnabled {
		return nil
	}
	sns, err := getWhitelistedSerialNumbers()
	if err != nil {
		return err
	}
	// serialNumber is what a console sent, or a stored fingerprint.
	if !slices.ContainsFunc(sns, func(s string) bool { return s != "" && (s == serialNumber || serialRef(s) == serialNumber) }) {
		return errors.New("console is not whitelisted")
	}
	return nil
}

func syncRegistration(e *Envelope) {
	// Token recovery is unauthenticated by necessity (a console that lost
	// ec.cfg has no token yet). Require either the existing token or the
	// console's serial number so a device ID alone cannot disclose a reusable
	// ECS credential. A serial number is printed on the console, so recovery
	// by serial also needs the device certificate check that Register does;
	// the shop sends no certificate here and falls back to Register, which
	// checks it. Dolphin's shared built-in identity never recovers by serial.
	if tok, _ := e.getKey("DeviceToken"); tok == "" {
		if sharedDeviceID(int64(e.DeviceId())) {
			e.Error(7, "registration recovery is not available for this console", errors.New("shared Dolphin device ID"))
			return
		}
		if !checkRegisterCert(e) {
			return
		}
	}
	accountId, deviceToken, serialNumber, err := registrationFor(e)
	if err == pgx.ErrNoRows {
		e.Error(7, "An error occurred querying the database.", err)
		return
	} else if err != nil {
		e.Error(7, "invalid device token or serial number", err)
		return
	}

	if err = serialWhitelisted(serialNumber); err != nil {
		e.Error(7, "this console is not allowed to use the shop", err)
		return
	}

	e.AddKVNode("AccountId", strconv.FormatInt(accountId, 10))
	e.AddKVNode("DeviceToken", deviceToken)
	e.AddKVNode("DeviceTokenExpired", "false")
	// Shroombrew currently serves the German catalog and account state.  Returning
	// a different echoed country makes the original Shop client show its country
	// migration screen before it can reach the storefront.
	e.AddKVNode("Country", registrationCountry(e))
	e.AddKVNode("ExtAccountId", "")
	e.AddKVNode("DeviceStatus", "R")
}

// newAccountID returns a random nine-digit account identifier. Account IDs
// address wallets, so they must be as unpredictable as the device token.
func newAccountID() (int64, error) {
	n, err := cryptorand.Int(cryptorand.Reader, big.NewInt(900000000))
	if err != nil {
		return 0, err
	}
	return n.Int64() + 100000000, nil
}

// ownLogin returns the raw 21-character device token a Register request
// carries ("ST-" + token) if it and the account ID can be stored as they are.
func ownLogin(token string, account int64) (string, bool) {
	raw := strings.TrimPrefix(token, "ST-")
	if len(raw) != 21 || len(token) != 24 || account <= 0 || account > math.MaxInt32 {
		return "", false
	}
	for _, c := range []byte(raw) {
		if c <= ' ' || c > '~' {
			return "", false
		}
	}
	return raw, true
}

func register(e *Envelope) {
	deviceCode, err := e.getKey("DeviceCode")
	if err != nil {
		e.Error(7, "missing device code", err)
		return
	}

	registerRegion, err := e.getKey("RegisterRegion")
	if err != nil {
		e.Error(7, "missing registration region", err)
		return
	}
	if registerRegion != e.Region() {
		e.Error(7, "mismatched region", errors.New("region does not match registration region"))
		return
	}

	serialNo, err := e.getKey("SerialNumber")
	if err != nil {
		e.Error(7, "missing serial number", err)
		return
	}

	if err = serialWhitelisted(serialNo); err != nil {
		e.Error(7, "this console is not allowed to use the shop", err)
		return
	}

	if !checkRegisterCert(e) {
		return
	}

	// Validate given friend code.
	userId, err := strconv.ParseUint(deviceCode, 10, 64)
	if err != nil {
		e.Error(7, "invalid friend code", err)
		return
	}
	if wiino.NWC24CheckUserID(userId) != 0 {
		e.Error(7, "invalid friend code", errors.New("the console's friend code check failed"))
		return
	}

	// Generate a device token, 21 characters...
	deviceToken := RandString(21)
	// ...and then its md5, because the Wii sends this for most requests.
	md5DeviceToken := fmt.Sprintf("%x", md5.Sum([]byte(deviceToken)))

	// A console that registered with another shop server sends the login it
	// has from there and keeps using it whatever we answer, so its new account
	// here gets that same login. The insert below refuses one already in use.
	reqToken, _ := e.getKey("DeviceToken")
	reqAccount, _ := e.AccountId()
	ownToken, adopt := ownLogin(reqToken, reqAccount)

	// A console registered before fingerprints has its plain serial stored.
	// Insert the same value, so the unique index finds that row (and the
	// console gets the account it owns) exactly as before.
	storedSerial := serialRef(serialNo)
	var legacy int
	if pool.QueryRow(ctx, `SELECT 1 FROM userbase WHERE device_id=$1 AND serial_number=$2`, e.DeviceId(), serialNo).Scan(&legacy) == nil {
		storedSerial = serialNo
	}

	var accountId int64
	var insertErr error
	for attempt := 0; attempt < 5; attempt++ {
		token, hashed := deviceToken, md5DeviceToken
		if adopt && attempt == 0 {
			accountId, token, hashed = reqAccount, ownToken, fmt.Sprintf("%x", md5.Sum([]byte(ownToken)))
		} else if accountId, insertErr = newAccountID(); insertErr != nil {
			log.Printf("error generating account ID: %v\n", insertErr)
			e.Error(7, "server-side error", insertErr)
			return
		}

		// Insert all of our obtained values to the database...
		_, insertErr = pool.Exec(ctx, PrepareUserStatement, e.DeviceId(), token, hashed, accountId, e.Region(), storedSerial, sealSerial(serialNo))
		if insertErr == nil {
			deviceToken = token
			if adopt && attempt == 0 {
				log.Printf("ias Register: new account keeps the login the console already has")
			}
			break
		}

		var driverErr *pgconn.PgError
		if errors.As(insertErr, &driverErr) && driverErr.Code == "23505" {
			if adopt && attempt == 0 {
				// Its old login may simply be taken here. The next attempt
				// uses a new one and handles a console that has an account.
				continue
			}
			// A console whose ec.cfg was lost asks to register again. Give it
			// the account and token it already owns: the one with this Wii
			// number and serial number. (Another serial with the same Wii
			// number gets its own account; a device ID alone must not
			// disclose a reusable ECS credential.)
			if sharedDeviceID(int64(e.DeviceId())) {
				// Every Dolphin install with the built-in keys has this
				// device ID and a valid certificate, so a serial number
				// (Dolphin derives it from the time) must not hand back
				// someone else's account.
				e.Error(7, "this Dolphin console is already registered; set a different serial number", errors.New("shared Dolphin device ID"))
				return
			}
			var existingAccount int64
			var existingToken string
			qerr := pool.QueryRow(ctx, `SELECT account_id, device_token FROM userbase WHERE device_id=$1 AND serial_number IN ($2, $4) AND region=$3`, e.DeviceId(), serialNo, e.Region(), serialRef(serialNo)).Scan(&existingAccount, &existingToken)
			if qerr == nil {
				noteRegistered(e.DeviceId())
				e.AddKVNode("AccountId", strconv.FormatInt(existingAccount, 10))
				e.AddKVNode("DeviceToken", existingToken)
				e.AddKVNode("DeviceTokenExpired", "false")
				e.AddKVNode("Country", registrationCountry(e))
				e.AddKVNode("ExtAccountId", "")
				e.AddKVNode("DeviceCode", deviceCode)
				return
			}
			// No row for this console: the collision was on the account ID.
			// Generate a new one and retry.
			continue
		}
		break
	}
	if insertErr != nil {
		log.Printf("error executing statement: %v\n", insertErr)
		e.Error(7, "database error", errors.New("failed to execute db operation"))
		return
	}

	noteRegistered(e.DeviceId())
	fmt.Println("The request is valid! Responding...")
	e.AddKVNode("AccountId", strconv.FormatInt(accountId, 10))
	e.AddKVNode("DeviceToken", deviceToken)
	e.AddKVNode("DeviceTokenExpired", "false")
	// Keep existing accounts on the same country as new registrations.
	e.AddKVNode("Country", registrationCountry(e))
	// Optionally, one can send back DeviceCode and ExtAccountId to update on device.
	// We send these back as-is regardless.
	e.AddKVNode("ExtAccountId", "")
	e.AddKVNode("DeviceCode", deviceCode)
}

// unregister (IAS Unregister) is in forget.go.
