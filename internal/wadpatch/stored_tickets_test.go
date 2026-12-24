package wadpatch

import (
	"os"
	"path/filepath"
	"testing"
)

// Finds stored packages whose ticket a console would refuse:
// SHOP_CHANNELS=/opt/shroombrew/channels go test -v -run TestStoredTickets
func TestStoredTickets(t *testing.T) {
	root := os.Getenv("SHOP_CHANNELS")
	if root == "" {
		t.Skip("set SHOP_CHANNELS")
	}
	a, _ := filepath.Glob(filepath.Join(root, "*", "ticket.bin"))
	b, _ := filepath.Glob(filepath.Join(root, "recipes", "*", "ticket.bin"))
	good := 0
	for _, path := range append(a, b...) {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		chain, _ := os.ReadFile(filepath.Join(filepath.Dir(path), "certs.bin"))
		ticket, err := ParseTicket(raw)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		if ticket.IsFakesigned() || ticketGenuine(chain, ticket.Dump()) {
			good++
		} else {
			t.Errorf("a console would refuse %s", path)
		}
	}
	t.Logf("%d of %d fine", good, len(a)+len(b))
}
