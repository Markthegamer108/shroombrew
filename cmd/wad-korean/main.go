// Command wad-korean builds the Korean Wii Shop Channel variant of a Shroombrew
// WAD: the same contents as the World build (already patched), but with title
// ID 000100024841424B (HABK) and the Korean banner from the Korean shop WAD.
// Korean Wiis expect HABK; the World WAD is HABA for every other console.
//
//	wad-korean <world.wad> <korean-base.wad> <out.wad>
package main

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"os"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
	"github.com/wii-tools/wadlib"
)

const (
	worldTitle  = 0x0001000248414241 // HABA
	koreanTitle = 0x000100024841424B // HABK
	bannerIndex = 0                  // content 0x5D, the only Korean difference
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: wad-korean <world.wad> <korean-base.wad> <out.wad>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(worldPath, koreanPath, outPath string) error {
	w, err := wadlib.LoadWADFromFile(worldPath)
	if err != nil {
		return fmt.Errorf("load world WAD: %w", err)
	}
	if w.TMD.TitleID != worldTitle || w.Ticket.TitleID != worldTitle {
		return fmt.Errorf("input is not the World Wii Shop Channel (title %016X)", w.TMD.TitleID)
	}
	kor, err := wadlib.LoadWADFromFile(koreanPath)
	if err != nil {
		return fmt.Errorf("load Korean base WAD: %w", err)
	}
	if kor.TMD.TitleID != koreanTitle || kor.Ticket.TitleID != koreanTitle {
		return fmt.Errorf("base is not the Korean Wii Shop Channel (title %016X)", kor.TMD.TitleID)
	}
	banner, err := kor.GetContent(bannerIndex)
	if err != nil {
		return fmt.Errorf("read Korean banner: %w", err)
	}
	if sum := sha1.Sum(banner); !bytes.Equal(sum[:], kor.TMD.Contents[bannerIndex].Hash[:]) {
		return fmt.Errorf("Korean banner does not match its TMD hash")
	}
	if err = w.UpdateContent(bannerIndex, banner); err != nil {
		return fmt.Errorf("replace banner: %w", err)
	}
	// wadlib derives the title key with the title ID as the AES IV, so changing
	// the title ID changes the key the ticket yields. Re-encrypt the same title
	// key under HABK; the contents stay encrypted with the key the world build
	// already used (the banner above was written with it too).
	titleKey := w.Ticket.GetTitleKey()
	w.TMD.TitleID = koreanTitle
	w.Ticket.TitleID = koreanTitle
	w.Ticket.UpdateTitleKey(titleKey)
	if got := w.Ticket.GetTitleKey(); got != titleKey {
		return fmt.Errorf("title key changed while retitling the ticket")
	}

	tmd, err := w.GetTMD()
	if err != nil {
		return err
	}
	if err = channelpkg.FakesignTMDAt(tmd, channelpkg.FakesignFieldTMD); err != nil {
		return err
	}
	if err = w.LoadTMD(tmd); err != nil {
		return err
	}
	for i := range w.TMD.Contents {
		c := &w.TMD.Contents[i]
		for j := range w.Data {
			if w.Data[j].Record != nil && w.Data[j].Record.Index == c.Index {
				w.Data[j].Record = c
			}
		}
	}
	ticket, err := w.GetTicket()
	if err != nil {
		return err
	}
	if err = channelpkg.FakesignTicket(ticket); err != nil {
		return err
	}
	if err = w.LoadTicket(ticket); err != nil {
		return err
	}
	if tmd, err = w.GetTMD(); err != nil || !channelpkg.IsFakesigned(tmd) {
		return fmt.Errorf("rebuilt TMD is not fakesigned")
	}
	if ticket, err = w.GetTicket(); err != nil || !channelpkg.IsFakesigned(ticket) {
		return fmt.Errorf("rebuilt ticket is not fakesigned")
	}
	raw, err := w.GetWAD(w.Header.WADType)
	if err != nil {
		return err
	}
	if err = os.WriteFile(outPath, raw, 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %s -> %s, %d bytes\n", outPath, "HABA", "HABK", len(raw))
	return nil
}
