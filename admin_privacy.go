package main

// Operator commands for people's data requests (GDPR Articles 15 and 17) and
// for converting old plain serial numbers. See admin.go for how to run them.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v4"
)

const adminPrivacyUsage = `  data <serial number>           everything stored about that console, as JSON (a data request)
  data-wallet <friend code>      the same for a wallet without a console (a computer)
  forget <serial number> --yes   delete that console's accounts, wallets and history
  forget-wallet <friend code> --yes   delete a wallet and its history
  seal-serials [--keep-device ID]... [--yes]
                                 replace plain serial numbers with fingerprints and sealed copies
`

type accountRow struct {
	DeviceID  int64  `json:"device_id"`
	AccountID int64  `json:"account_id"`
	Region    string `json:"region"`
}

func accountsForSerial(ctx context.Context, q pgx.Tx, serial string) ([]accountRow, error) {
	rows, err := q.Query(ctx, `SELECT device_id, account_id, region FROM userbase WHERE serial_number IN ($1, $2) ORDER BY account_id`, serial, serialRef(serial))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []accountRow
	for rows.Next() {
		var a accountRow
		if err = rows.Scan(&a.DeviceID, &a.AccountID, &a.Region); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// queryJSON runs a query and returns its rows as JSON objects.
func queryJSON(ctx context.Context, q pgx.Tx, sql string, args ...interface{}) ([]map[string]interface{}, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]interface{}{}
	fields := rows.FieldDescriptions()
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		m := map[string]interface{}{}
		for i, f := range fields {
			if t, ok := vals[i].(time.Time); ok {
				vals[i] = t.UTC().Format(time.RFC3339)
			}
			m[string(f.Name)] = vals[i]
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func walletReport(ctx context.Context, tx pgx.Tx, wallet string) (map[string]interface{}, error) {
	r := map[string]interface{}{}
	parts := []struct{ name, sql string }{
		{"wallet", `SELECT points, updated_at FROM shroombrew_wallets WHERE id=$1`},
		{"friend_code", `SELECT code, created_at, referred_by IS NOT NULL AS joined_with_a_friend_code FROM shroombrew_friends WHERE wallet=$1`},
		{"console", `SELECT language, region, country, first_seen, last_seen FROM shroombrew_devices WHERE wallet=$1`},
		{"purchases", `SELECT slug, price, version, created_at, delivered_at FROM shroombrew_purchases WHERE wallet=$1 ORDER BY created_at`},
		{"points_history", `SELECT delta, balance, reason, ref, created_at FROM shroombrew_ledger WHERE wallet=$1 ORDER BY id`},
		{"gifts_sent", `SELECT slug, price, message, from_name, state, created_at, resolved_at FROM shroombrew_gifts WHERE from_wallet=$1 ORDER BY created_at`},
		{"gifts_received", `SELECT slug, price, message, from_name, state, created_at, resolved_at FROM shroombrew_gifts WHERE to_wallet=$1 ORDER BY created_at`},
		{"settings", `SELECT key, value FROM shroombrew_prefs WHERE wallet=$1 ORDER BY key`},
		{"play_rewards", `SELECT slug, at FROM shroombrew_play_rewards WHERE wallet=$1 ORDER BY at`},
		{"website_sessions", `SELECT created_at, last_seen FROM shroombrew_remote WHERE wallet=$1 ORDER BY created_at`},
		{"cards_redeemed", `SELECT points, redeemed_at FROM shroombrew_cards WHERE redeemed_by=$1 ORDER BY redeemed_at`},
	}
	for _, p := range parts {
		v, err := queryJSON(ctx, tx, p.sql, wallet)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.name, err)
		}
		r[p.name] = v
	}
	return r, nil
}

func printJSON(v interface{}) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func hasFlag(a []string, flag string) bool { return slices.Contains(a, flag) }

// adminPrivacy runs the commands in adminPrivacyUsage; handled is false for
// any other command.
func adminPrivacy(ctx context.Context, a []string) (handled bool, err error) {
	if len(a) == 0 {
		return false, nil
	}
	switch a[0] {
	case "data", "data-wallet", "forget", "forget-wallet", "seal-serials":
	default:
		return false, nil
	}
	if a[0] != "seal-serials" && len(a) < 2 {
		return true, fmt.Errorf("%s needs a serial number or friend code", a[0])
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return true, err
	}
	defer tx.Rollback(ctx)
	switch a[0] {
	case "data", "forget":
		accounts, err := accountsForSerial(ctx, tx, a[1])
		if err != nil {
			return true, err
		}
		if len(accounts) == 0 {
			return true, fmt.Errorf("no console with that serial number is registered")
		}
		if a[0] == "forget" {
			if !hasFlag(a, "--yes") {
				fmt.Printf("%d account(s) would be deleted with their wallets and history. Add --yes to delete.\n", len(accounts))
				return true, nil
			}
			var n forgotten
			for _, acc := range accounts {
				if err = forgetAccount(ctx, tx, acc.DeviceID, acc.AccountID, &n); err != nil {
					return true, err
				}
			}
			if err = tx.Commit(ctx); err != nil {
				return true, err
			}
			fmt.Printf("deleted: %d account(s), %d wallet(s), %d purchase(s), %d gift(s); %d waiting gift(s) went back to their senders\n",
				n.Accounts, n.Wallets, n.Purchases, n.Gifts, n.Refunded)
			fmt.Println("Old daily backups still hold it until they expire (14 days); tell the person so.")
			return true, nil
		}
		report := []map[string]interface{}{}
		for _, acc := range accounts {
			owned, err := queryJSON(ctx, tx, `SELECT title_id, version, date_purchased FROM owned_titles WHERE account_id=$1 ORDER BY date_purchased`, acc.AccountID)
			if err != nil {
				return true, err
			}
			entry := map[string]interface{}{
				"wii_device_id": acc.DeviceID, "shop_account": acc.AccountID, "region": acc.Region,
				"serial_number": "stored only as a fingerprint and an encrypted copy",
				"owned_titles":  owned,
			}
			wallets, err := accountWallets(ctx, tx, acc.DeviceID, acc.AccountID)
			if err != nil {
				return true, err
			}
			ws := []map[string]interface{}{}
			for _, w := range wallets {
				r, err := walletReport(ctx, tx, w)
				if err != nil {
					return true, err
				}
				ws = append(ws, r)
			}
			entry["wallets"] = ws
			report = append(report, entry)
		}
		return true, printJSON(map[string]interface{}{"exported_at": time.Now().UTC().Format(time.RFC3339), "accounts": report})
	case "data-wallet", "forget-wallet":
		w, err := adminWallet(ctx, a[1])
		if err != nil {
			return true, err
		}
		if a[0] == "data-wallet" {
			r, err := walletReport(ctx, tx, w)
			if err != nil {
				return true, err
			}
			return true, printJSON(map[string]interface{}{"exported_at": time.Now().UTC().Format(time.RFC3339), "wallet": r})
		}
		if !hasFlag(a, "--yes") {
			fmt.Println("this wallet would be deleted with its history. Add --yes to delete.")
			return true, nil
		}
		var n forgotten
		if err = forgetWallet(ctx, tx, w, &n); err != nil {
			return true, err
		}
		if err = tx.Commit(ctx); err != nil {
			return true, err
		}
		fmt.Printf("deleted: %d wallet(s), %d purchase(s), %d gift(s); %d waiting gift(s) went back to their senders\n", n.Wallets, n.Purchases, n.Gifts, n.Refunded)
		return true, nil
	}
	// seal-serials
	if ownerKey == nil {
		return true, fmt.Errorf("owner.pub is missing: without it the serials could only be fingerprinted, not sealed")
	}
	keep := map[int64]bool{}
	for i := 1; i < len(a); i++ {
		if a[i] == "--keep-device" && i+1 < len(a) {
			id, err := strconv.ParseInt(a[i+1], 10, 64)
			if err != nil {
				return true, fmt.Errorf("--keep-device needs a device ID")
			}
			keep[id] = true
			i++
		}
	}
	rows, err := tx.Query(ctx, `SELECT device_id, account_id, serial_number FROM userbase WHERE serial_number NOT LIKE 'h1:%'`)
	if err != nil {
		return true, err
	}
	type plain struct {
		device, account int64
		serial          string
	}
	var todo []plain
	for rows.Next() {
		var p plain
		if err = rows.Scan(&p.device, &p.account, &p.serial); err != nil {
			rows.Close()
			return true, err
		}
		todo = append(todo, p)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return true, err
	}
	linked, converted, kept := 0, 0, 0
	for _, p := range todo {
		// Remember which wallet is this account's while the plain serial
		// (part of the wallet's key) is still known, so deleting the
		// account later finds it.
		key := deviceInfo{ID: strconv.FormatInt(p.device, 10), Serial: p.serial}.key()
		if key != "" {
			tag, err := tx.Exec(ctx, `UPDATE shroombrew_devices SET account_id=$2 WHERE device_key=$1 AND account_id IS NULL`, key, p.account)
			if err != nil {
				return true, err
			}
			linked += int(tag.RowsAffected())
		}
		if keep[p.device] {
			kept++
			continue
		}
		sealed := sealSerial(p.serial)
		if sealed == nil {
			return true, fmt.Errorf("sealing failed; nothing was changed")
		}
		if _, err = tx.Exec(ctx, `UPDATE userbase SET serial_number=$3, serial_sealed=$4 WHERE device_id=$1 AND account_id=$2`, p.device, p.account, serialRef(p.serial), *sealed); err != nil {
			return true, err
		}
		converted++
	}
	if !hasFlag(a, "--yes") {
		fmt.Printf("would convert %d serial number(s), keep %d as they are, and link %d wallet(s) to their account. Add --yes to do it.\n", converted, kept, linked)
		return true, nil
	}
	if err = tx.Commit(ctx); err != nil {
		return true, err
	}
	fmt.Printf("converted %d serial number(s), kept %d as they are, linked %d wallet(s) to their account\n", converted, kept, linked)
	fmt.Println("Run VACUUM FULL userbase as postgres so the old values leave the table files too.")
	return true, nil
}
