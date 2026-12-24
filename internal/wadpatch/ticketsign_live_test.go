package wadpatch

import (
	"context"
	"net/http"
	"os"
	"testing"
)

// Checks real tickets: SHOP_LIVE_TICKETS=1 go test -run TestRealTickets
func TestRealTickets(t *testing.T) {
	if os.Getenv("SHOP_LIVE_TICKETS") == "" {
		t.Skip("set SHOP_LIVE_TICKETS=1")
	}
	ctx := context.Background()
	chain, err := downloadCertChain(ctx, http.DefaultClient, DefaultNUSBase)
	if err != nil {
		t.Fatal(err)
	}
	for url, genuine := range map[string]bool{
		DefaultPatcherBase + "/evc/0001000148414a45.tik":              true,
		DefaultPatcherBase + "/nc/0001000148415445.tik":               true,
		DefaultPatcherBase + "/ktv/0001000148434d50.tik":              false,
		"https://patching.revivemii.xyz/tickets/0001000148435845.tik": false,
		DefaultNUSBase + "/0001000148434645/cetk":                     true,
	} {
		raw, err := getBounded(ctx, http.DefaultClient, url, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		ticket, err := ParseTicket(raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := ticketGenuine(chain, ticket.Dump()); got != genuine {
			t.Errorf("%s: genuine = %v, want %v", url, got, genuine)
		}
		title := &Title{CertChain: chain, Ticket: *ticket}
		if err = ensureTicketAccepted(title); err != nil {
			t.Fatal(err)
		}
		if genuine == title.Ticket.IsFakesigned() {
			t.Errorf("%s: fakesigned = %v", url, title.Ticket.IsFakesigned())
		}
	}
}
