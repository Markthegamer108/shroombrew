package main

import (
	"testing"
	"time"
)

func TestPurchaseGrants(t *testing.T) {
	const tid = "00010001ABCDEF99"
	if hasPurchaseGrant("198.51.100.7", tid) {
		t.Fatal("grant before any visit")
	}
	grantPurchase("198.51.100.7", tid)
	if !hasPurchaseGrant("198.51.100.7", "00010001abcdef99") {
		t.Fatal("grant not found (title ID case must not matter)")
	}
	if hasPurchaseGrant("198.51.100.8", tid) {
		t.Fatal("grant leaked to another address")
	}
	purchaseGrants.Lock()
	purchaseGrants.m[purchaseGrantKey("198.51.100.7", tid)] = time.Now().Add(-2 * purchaseGrantTTL)
	purchaseGrants.Unlock()
	if hasPurchaseGrant("198.51.100.7", tid) {
		t.Fatal("expired grant accepted")
	}
}

func TestPurchaseAllowedNeedsGrantForPricedTitles(t *testing.T) {
	s := &storefront{}
	priced := catalogApp{Slug: "priced-test"}
	priced.Shop.TitleId = "00010001ABCDEF98"
	s.apps = []catalogApp{priced}
	tid := classicTitleIDForApp(priced)
	if classicPriceFor(priced) == 0 {
		t.Skip("test app is free under the current price rules")
	}
	if s.purchaseAllowed("203.0.113.5", tid, "USA", "US") {
		t.Fatal("priced title issued without a grant")
	}
	grantPurchase("203.0.113.5", tid)
	if !s.purchaseAllowed("203.0.113.5", tid, "USA", "US") {
		t.Fatal("granted title refused")
	}
	if !s.purchaseAllowed("203.0.113.5", "0001000200000001", "USA", "US") {
		t.Fatal("a title outside the catalogue should not need a grant")
	}
}
