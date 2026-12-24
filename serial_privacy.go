package main

// Serial numbers are personal data, so the database never needs them in the
// clear. userbase.serial_number holds a keyed fingerprint ("h1:" and an
// HMAC-SHA256 made with secrets.key): enough to recognise a console that
// sends its serial again, useless for reading it back. userbase.serial_sealed
// holds the serial encrypted (AES-256-GCM, internal/seal) for the operator's
// public key, owner.pub. The server has no way to open it; only the operator's
// private key, kept off the server, can (`sbseal value KEYFILE sb1:...`).
//
// Rows made before this existed hold the plain serial until
// `shroombrew admin seal-serials` converts them, so every comparison accepts
// both forms.

import (
	"crypto/hmac"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/seal"
)

// ownerKey is the operator's public key; nil when owner.pub is missing, in
// which case serial numbers are kept as fingerprints only.
var ownerKey *seal.PublicKey

func initOwnerKey() error {
	path := os.Getenv("SHROOMBREW_OWNER_KEY")
	if path == "" {
		path = "./owner.pub"
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		ownerKey = nil
		log.Printf("no operator key at %s: serial numbers are stored as fingerprints only", path)
		return nil
	}
	if err != nil {
		return err
	}
	k, err := seal.ParsePublicKey(string(b))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	ownerKey = k
	log.Printf("operator key %s loaded: serial numbers are sealed for it", k.ID())
	return nil
}

const serialRefPrefix = "h1:"

// serialRef is what userbase.serial_number holds for a serial number.
func serialRef(serial string) string { return serialRefPrefix + hmacHex("serial", serial) }

// serialMatches reports whether a stored serial_number (fingerprint, or a
// plain serial from before the change) belongs to the serial a console sent.
func serialMatches(stored, given string) bool {
	if given == "" {
		return false
	}
	if strings.HasPrefix(stored, serialRefPrefix) {
		return hmac.Equal([]byte(stored), []byte(serialRef(given)))
	}
	return stored == given
}

// sealSerial returns the serial sealed for the operator, or nil (stored as
// NULL) without an operator key.
func sealSerial(serial string) *string {
	if ownerKey == nil {
		return nil
	}
	v, err := seal.SealValue(serial, ownerKey)
	if err != nil {
		log.Printf("sealing a serial number failed: %v", err)
		return nil
	}
	return &v
}

// initSerialColumns makes room for fingerprints (67 characters; the column
// was varchar(12)) and adds the sealed copy. Widening a varchar is a
// catalogue-only change in PostgreSQL: no row is rewritten.
func initSerialColumns() error {
	_, err := pool.Exec(ctx, `
	 DO $$ BEGIN
	  IF (SELECT character_maximum_length FROM information_schema.columns
	      WHERE table_schema = current_schema() AND table_name = 'userbase' AND column_name = 'serial_number') < 80 THEN
	   ALTER TABLE userbase ALTER COLUMN serial_number TYPE varchar(80);
	  END IF;
	 END $$;
	 ALTER TABLE userbase ADD COLUMN IF NOT EXISTS serial_sealed text;`)
	return err
}
