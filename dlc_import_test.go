package main

import (
	"testing"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
	"github.com/wii-tools/wadlib"
)

// dlcLayoutWAD is a WAD whose TMD's boot index names no content, as in the
// catalogue's DLC WADs (Phoenix Wright's: contents 0 and 1, boot index 511).
func dlcLayoutWAD(t *testing.T, title uint64) []byte {
	t.Helper()
	w := new(wadlib.WAD)
	if err := w.LoadTMD(wadlib.TMDTemplate); err != nil {
		t.Fatal(err)
	}
	if err := w.LoadTicket(wadlib.TicketTemplate); err != nil {
		t.Fatal(err)
	}
	w.TMD.TitleID, w.Ticket.TitleID = title, title
	w.TMD.BootIndex, w.TMD.NumberOfContents = 511, 1
	w.TMD.Contents = []wadlib.ContentRecord{{ID: 0, Index: 0, Type: 1}}
	w.Ticket.UpdateTitleKey([16]byte{1, 2, 3})
	w.CertificateChain = wadlib.CertChainTemplate
	w.Data = []wadlib.WADFile{{Record: &w.TMD.Contents[0]}}
	if err := w.UpdateContent(0, []byte("synthetic DLC data")); err != nil {
		t.Fatal(err)
	}
	b, err := w.GetWAD(wadlib.WADType(0x4973))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The licensed sample's DLC (Phoenix Wright's, My Dolphin's, ...) failed with
// "missing boot content": DLC is data for a game and is never launched.
func TestImportAcceptsDLCWithoutBootContent(t *testing.T) {
	root := t.TempDir()
	if _, err := channelpkg.ImportChannel(dlcLayoutWAD(t, 0x0001000577475345), root, "0001000577475345"); err != nil {
		t.Fatalf("DLC: %v", err)
	}
	if _, err := channelpkg.ImportChannel(dlcLayoutWAD(t, 0x0001000154455354), root, "0001000154455354"); err == nil {
		t.Fatal("a channel without its boot content was accepted")
	}
}
