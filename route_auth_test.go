package main

import (
	"errors"
	"math"
	"testing"

	"github.com/jackc/pgx/v4"
)

func TestAuthErrorCode(t *testing.T) {
	for _, tc := range []struct {
		err  error
		just bool
		want int
	}{{nil, false, 903}, {pgx.ErrNoRows, false, 903}, {pgx.ErrNoRows, true, 901}, {errors.New("connection refused"), false, 901}} {
		if got := authErrorCode(tc.err, tc.just); got != tc.want {
			t.Errorf("authErrorCode(%v, %v) = %d, want %d", tc.err, tc.just, got, tc.want)
		}
	}
	const id = 4444000007
	if justRegistered(id) {
		t.Fatal("registered before Register")
	}
	noteRegistered(id)
	if !justRegistered(id) || justRegistered(id+1) {
		t.Fatal("registration not remembered for this console alone")
	}
}

func TestOwnLogin(t *testing.T) {
	const raw = "abcdefghijklmnopqrstu"
	if got, ok := ownLogin("ST-"+raw, 123456780); !ok || got != raw {
		t.Fatalf("own login refused: %q %v", got, ok)
	}
	for _, tc := range []struct {
		token   string
		account int64
	}{{"", 5}, {raw, 5}, {"WT-5d41402abc4b2a76b9719d911017c592", 5}, {"ST-" + raw + "v", 5}, {"ST-abc", 5}, {"ST-abcdefghij klmnopqrst", 5}, {"ST-" + raw, 0}, {"ST-" + raw, math.MaxInt32 + 1}} {
		if _, ok := ownLogin(tc.token, tc.account); ok {
			t.Errorf("accepted %q / %d", tc.token, tc.account)
		}
	}
}
