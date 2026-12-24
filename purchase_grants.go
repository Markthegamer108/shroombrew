package main

import (
	"strings"
	"sync"
	"time"
)

// ECS PurchaseTitle carries only the console's account and the title ID, and
// the shop charges points on its own pages before the console asks for the
// ticket. So that the SOAP call cannot hand out a priced title's ticket on its
// own, the native download page (served only to a wallet that owns the
// title, see mayDownload) records a short-lived grant for the console's
// address and that title. PurchaseTitle for a priced title needs it.

const purchaseGrantTTL = time.Hour

var purchaseGrants = struct {
	sync.Mutex
	m map[string]time.Time
}{m: map[string]time.Time{}}

func purchaseGrantKey(client, titleID string) string {
	return client + "|" + strings.ToLower(strings.TrimSpace(titleID))
}

func grantPurchase(client, titleID string) {
	now := time.Now()
	purchaseGrants.Lock()
	defer purchaseGrants.Unlock()
	if len(purchaseGrants.m) > 10000 {
		for k, t := range purchaseGrants.m {
			if now.Sub(t) > purchaseGrantTTL {
				delete(purchaseGrants.m, k)
			}
		}
	}
	purchaseGrants.m[purchaseGrantKey(client, titleID)] = now
}

func hasPurchaseGrant(client, titleID string) bool {
	purchaseGrants.Lock()
	defer purchaseGrants.Unlock()
	t, ok := purchaseGrants.m[purchaseGrantKey(client, titleID)]
	return ok && time.Since(t) < purchaseGrantTTL
}

// purchaseAllowed decides whether PurchaseTitle may issue this title's
// ticket: free titles and packages outside the catalogue always, priced
// titles only with a grant from the console's own download page.
func (s *storefront) purchaseAllowed(client, titleID, region, country string) bool {
	titleID = strings.ToLower(strings.TrimSpace(titleID))
	priced := false
	for _, app := range s.apps {
		selected := s.selectAppForRegion(app, region, country)
		if strings.EqualFold(classicTitleIDForApp(selected), titleID) && classicPriceFor(selected) > 0 {
			priced = true
			break
		}
	}
	return !priced || hasPurchaseGrant(client, titleID)
}
