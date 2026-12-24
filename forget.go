package main

// Deleting a person's data (GDPR Article 17).
//
// On the console it is Nintendo's own "Remove Wii Shop Channel Account" in
// Settings (S_08 -> S_09 -> S_10): the person types the console's serial
// number, the shop checks it against the console and calls IAS Unregister,
// which arrives here authenticated by the console's device token and account.
// The operator can do the same for someone who asks by message:
// `shroombrew admin forget <serial> --yes` (see admin.go).
//
// Everything that belongs to the account goes: its IAS registration, owned
// titles, the console's wallet with its points, purchases, history, friend
// code, gifts, settings and website sessions. Gifts others sent it that were
// still waiting go back to their senders. Nothing that belongs to someone
// else is removed: a wallet belongs to exactly one console (the unique key on
// shroombrew_devices.wallet), and other people's friend lists only lose the
// link to it.

import (
	"context"
	"errors"
	"log"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v4"
)

// forgotten counts what a deletion removed, for the operator's output.
type forgotten struct {
	Accounts, Wallets, Purchases, Gifts, Refunded int
}

// forgetWallet removes one wallet and everything tied to it.
func forgetWallet(ctx context.Context, tx pgx.Tx, wallet string, n *forgotten) error {
	// Gifts sent to this wallet and not yet opened: the points go back.
	rows, err := tx.Query(ctx, `SELECT from_wallet, price, slug FROM shroombrew_gifts WHERE to_wallet=$1 AND state='pending' AND from_wallet<>$1`, wallet)
	if err != nil {
		return err
	}
	type refund struct {
		from, slug string
		price      int
	}
	var refunds []refund
	for rows.Next() {
		var r refund
		if err = rows.Scan(&r.from, &r.price, &r.slug); err != nil {
			rows.Close()
			return err
		}
		refunds = append(refunds, r)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return err
	}
	for _, r := range refunds {
		if err = addPoints(ctx, tx, r.from, r.price, "gift_refund", r.slug); err != nil {
			return err
		}
		n.Refunded++
	}
	var purchases int64
	_ = tx.QueryRow(ctx, `SELECT count(*) FROM shroombrew_purchases WHERE wallet=$1`, wallet).Scan(&purchases)
	n.Purchases += int(purchases)
	steps := []string{
		`UPDATE shroombrew_friends SET referred_by=NULL WHERE referred_by=$1`,
		`UPDATE shroombrew_cards SET redeemed_by=NULL WHERE redeemed_by=$1`,
		`DELETE FROM shroombrew_gifts WHERE from_wallet=$1 OR to_wallet=$1`,
		`DELETE FROM shroombrew_friends WHERE wallet=$1`,
		`DELETE FROM shroombrew_ledger WHERE wallet=$1`,
		`DELETE FROM shroombrew_prefs WHERE wallet=$1`,
		`DELETE FROM shroombrew_links WHERE wallet=$1`,
		`DELETE FROM shroombrew_remote WHERE wallet=$1`,
		`DELETE FROM shroombrew_purchases WHERE wallet=$1`,
		`DELETE FROM shroombrew_download_requests WHERE wallet=$1`,
		`DELETE FROM shroombrew_play_rewards WHERE wallet=$1`,
		`DELETE FROM shroombrew_devices WHERE wallet=$1`,
	}
	for _, q := range steps {
		tag, err := tx.Exec(ctx, q, wallet)
		if err != nil {
			return err
		}
		if q == steps[2] {
			n.Gifts += int(tag.RowsAffected())
		}
	}
	// Made on first use, so it may not exist yet.
	var pcCodes *string
	if err = tx.QueryRow(ctx, `SELECT to_regclass('shroombrew_pc_codes')::text`).Scan(&pcCodes); err != nil {
		return err
	}
	if pcCodes != nil {
		if _, err = tx.Exec(ctx, `DELETE FROM shroombrew_pc_codes WHERE wallet=$1`, wallet); err != nil {
			return err
		}
	}
	tag, err := tx.Exec(ctx, `DELETE FROM shroombrew_wallets WHERE id=$1`, wallet)
	if err != nil {
		return err
	}
	n.Wallets += int(tag.RowsAffected())
	return nil
}

// accountWallets finds the wallets of a console's account: the ones its
// pages linked while proving the account, and, for wallets linked before
// that was recorded, the one keyed by the console's plain serial.
func accountWallets(ctx context.Context, tx pgx.Tx, deviceID, accountID int64) ([]string, error) {
	keys := []string{}
	var serial string
	if err := tx.QueryRow(ctx, `SELECT serial_number FROM userbase WHERE device_id=$1 AND account_id=$2`, deviceID, accountID).Scan(&serial); err == nil {
		if serial != "" && !serialIsFingerprint(serial) {
			keys = append(keys, deviceInfo{ID: strconv.FormatInt(deviceID, 10), Serial: serial}.key())
		}
	} else if err != pgx.ErrNoRows {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT wallet FROM shroombrew_devices WHERE account_id=$1 OR device_key = ANY($2)`, accountID, keys)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var w string
		if err = rows.Scan(&w); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func serialIsFingerprint(s string) bool { return strings.HasPrefix(s, serialRefPrefix) }

// forgetAccount removes an IAS account, its owned titles and its wallets.
func forgetAccount(ctx context.Context, tx pgx.Tx, deviceID, accountID int64, n *forgotten) error {
	wallets, err := accountWallets(ctx, tx, deviceID, accountID)
	if err != nil {
		return err
	}
	for _, w := range wallets {
		if err = forgetWallet(ctx, tx, w, n); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, `DELETE FROM owned_titles WHERE account_id=$1`, accountID); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `DELETE FROM userbase WHERE device_id=$1 AND account_id=$2`, deviceID, accountID)
	if err != nil {
		return err
	}
	n.Accounts += int(tag.RowsAffected())
	return nil
}

// unregister is IAS Unregister: "Remove Wii Shop Channel Account" on the
// console. The route has already checked the device token and account.
func unregister(e *Envelope) {
	accountID, err := e.AccountId()
	if err != nil || accountID <= 0 {
		e.Error(7, "missing account", errors.New("unregister without an account ID"))
		return
	}
	deviceID := int64(e.DeviceId())
	tx, err := pool.Begin(ctx)
	if err != nil {
		e.Error(7, "database error", err)
		return
	}
	defer tx.Rollback(ctx)
	var n forgotten
	if err = forgetAccount(ctx, tx, deviceID, accountID, &n); err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		log.Printf("ias Unregister: deleting the account failed: %v", err)
		e.Error(7, "database error", errors.New("failed to remove the account"))
		return
	}
	// Counts only; never who it was.
	log.Printf("ias Unregister: account removed at the console's request (%d account, %d wallet, %d purchases, %d gifts, %d refunded)",
		n.Accounts, n.Wallets, n.Purchases, n.Gifts, n.Refunded)
}
