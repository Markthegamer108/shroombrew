package channelpkg

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/wii-tools/wadlib"
)

// keyFixture is fixture() with the ticket's common key index set before the
// title key is encrypted, so the contents really are encrypted for that key.
func keyFixture(t *testing.T, title uint64, key wadlib.KeyType) []byte {
	t.Helper()
	w := new(wadlib.WAD)
	if e := w.LoadTMD(wadlib.TMDTemplate); e != nil {
		t.Fatal(e)
	}
	if e := w.LoadTicket(wadlib.TicketTemplate); e != nil {
		t.Fatal(e)
	}
	w.TMD.TitleID = title
	w.Ticket.TitleID = title
	w.TMD.TitleVersion = 1
	w.Ticket.TitleVersion = 1
	w.TMD.BootIndex = 0
	w.TMD.NumberOfContents = 1
	w.TMD.Contents = []wadlib.ContentRecord{{ID: 10, Index: 0, Type: 1}}
	w.Ticket.KeyType = key
	w.Ticket.UpdateTitleKey([16]byte{1, 2, 3})
	w.CertificateChain = wadlib.CertChainTemplate
	w.Data = []wadlib.WADFile{{Record: &w.TMD.Contents[0]}}
	if e := w.UpdateContent(0, []byte("synthetic test data only, not executable")); e != nil {
		t.Fatal(e)
	}
	b, e := w.GetWAD(wadlib.WADType(0x4973))
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func importedTicket(t *testing.T, raw []byte) []byte {
	t.Helper()
	temp := t.TempDir()
	input := filepath.Join(temp, "test.wad")
	if err := os.WriteFile(input, raw, 0600); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(temp, "store")
	m, err := Import(input, root)
	if err != nil {
		t.Fatal(err)
	}
	ticket, err := os.ReadFile(filepath.Join(root, m.TitleID, "ticket.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if !IsFakesigned(ticket[:ticketSize]) {
		t.Fatal("imported ticket is not fakesigned")
	}
	return ticket
}

// Archive WADs with junk in the common key index (Everybody Votes had 20) must
// come out with index 0 and the same title key, still fakesigned.
func TestImportNormalizesBadCommonKeyIndex(t *testing.T) {
	// wadlib decrypts unknown indexes with the common key, which is what the
	// broken archive WADs were really encrypted with.
	raw := keyFixture(t, 0x0001000154455354, wadlib.KeyType(20))
	ticket := importedTicket(t, raw)
	if ticket[0x1f1] != 0 {
		t.Fatalf("common key index = %d, want 0", ticket[0x1f1])
	}
	w := new(wadlib.WAD)
	if err := w.LoadTicket(ticket); err != nil {
		t.Fatal(err)
	}
	if w.Ticket.GetTitleKey() != [16]byte{1, 2, 3} {
		t.Fatal("normalizing the common key index changed the title key")
	}
}

// Real Korean tickets (index 1) are left alone.
func TestImportKeepsKoreanCommonKeyIndex(t *testing.T) {
	ticket := importedTicket(t, keyFixture(t, 0x000100015445534b, wadlib.KeyType(wadlib.KeyTypeKoren)))
	if ticket[0x1f1] != 1 {
		t.Fatalf("common key index = %d, want 1", ticket[0x1f1])
	}
	w := new(wadlib.WAD)
	if err := w.LoadTicket(ticket); err != nil {
		t.Fatal(err)
	}
	if w.Ticket.GetTitleKey() != [16]byte{1, 2, 3} {
		t.Fatal("Korean title key changed on import")
	}
}

// A valid but wrong index (the Korean key's in a Japanese ticket, as in the
// archived Samba de Amigo DLC) is replaced by the one that fits the contents.
func TestImportRepairsWrongCommonKeyIndex(t *testing.T) {
	raw := keyFixture(t, 0x000100015445534a, wadlib.KeyTypeCommon)
	align := func(n uint32) uint32 { return (n + 63) &^ 63 }
	at := 64 + align(binary.BigEndian.Uint32(raw[8:])) + align(binary.BigEndian.Uint32(raw[12:]))
	raw[at+0x1f1] = 1
	if ticket := importedTicket(t, raw); ticket[0x1f1] != 0 {
		t.Fatalf("common key index = %d, want 0", ticket[0x1f1])
	}
}
