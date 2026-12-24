// Command channelfx-wad puts the special-day renderer into the Shroombrew Wii
// Shop Channel WAD: it swaps the main DOL (content index 1) for one patched by
// tools-src/channelfx/patch_dol.py and, when given, the "arc" archive
// (content index 2) for one whose sound archive carries the special-day
// music (tools-src/channelfx/bgm_brsar.py + u8_replace.py), then fakesigns
// the TMD and ticket as the project's other channel tools do.
//
//	channelfx-wad <in.wad> <patched-main.dol> <out.wad> [arc.u8]
//
// The input must hold the exact DOL and arc the patches were made for, so a
// patch is never put into a channel it doesn't fit.
package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
	"github.com/wii-tools/wadlib"
)

// The Wii Shop Channel 21.0 main DOL that patch_dol.py expects, and the arc
// (content 2) bgm_brsar.py's sound archive goes into.
const (
	originalDOL = "d77e891cc346"
	originalArc = "0f0e730df3c9"
)

func main() {
	if len(os.Args) != 4 && len(os.Args) != 5 {
		fmt.Fprintln(os.Stderr, "usage: channelfx-wad <in.wad> <patched-main.dol> <out.wad> [arc.u8]")
		os.Exit(2)
	}
	arc := ""
	if len(os.Args) == 5 {
		arc = os.Args[4]
	}
	if err := run(os.Args[1], os.Args[2], os.Args[3], arc); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// contentSlot finds the WAD data slot of the content with this index.
func contentSlot(w *wadlib.WAD, index uint16) int {
	for i := range w.Data {
		if w.Data[i].Record != nil && w.Data[i].Record.Index == index {
			return i
		}
	}
	return -1
}

// replaceArc swaps content 2 after checking it is the arc the new one was
// made from.
func replaceArc(w *wadlib.WAD, arcPath string) (int, []byte, error) {
	arc, err := os.ReadFile(arcPath)
	if err != nil {
		return -1, nil, err
	}
	slot := contentSlot(w, 2)
	if slot < 0 {
		return -1, nil, errors.New("the WAD has no content with index 2 (arc)")
	}
	old, err := w.GetContent(slot)
	if err != nil {
		return -1, nil, fmt.Errorf("read the arc: %w", err)
	}
	sum := sha1.Sum(old)
	if got := hex.EncodeToString(sum[:])[:len(originalArc)]; got != originalArc {
		return -1, nil, fmt.Errorf("the arc is %s, not the %s the sound archive is for", got, originalArc)
	}
	if len(arc) < 32 || !bytes.Equal(arc[:4], []byte{0x55, 0xAA, 0x38, 0x2D}) {
		return -1, nil, errors.New("the arc given is not a U8 archive")
	}
	if bytes.Equal(old, arc) {
		return -1, nil, errors.New("the arc given is the original")
	}
	return slot, arc, w.UpdateContent(slot, arc)
}

func run(in, dolPath, out, arcPath string) error {
	w, err := wadlib.LoadWADFromFile(in)
	if err != nil {
		return fmt.Errorf("load WAD: %w", err)
	}
	dol, err := os.ReadFile(dolPath)
	if err != nil {
		return err
	}
	slot := -1
	for i := range w.Data {
		if w.Data[i].Record != nil && w.Data[i].Record.Index == 1 {
			slot = i
		}
	}
	if slot < 0 {
		return errors.New("the WAD has no content with index 1 (the main DOL)")
	}
	old, err := w.GetContent(slot)
	if err != nil {
		return fmt.Errorf("read the main DOL: %w", err)
	}
	sum := sha1.Sum(old)
	if got := hex.EncodeToString(sum[:])[:len(originalDOL)]; got != originalDOL {
		return fmt.Errorf("the main DOL is %s, not the %s this patch is for", got, originalDOL)
	}
	if len(dol) < 256 {
		return errors.New("the DOL given is too short to be a DOL")
	}
	if bytes.Equal(old[:256], dol[:256]) {
		return errors.New("the DOL given is not patched (same header as the original)")
	}
	if err = w.UpdateContent(slot, dol); err != nil {
		return err
	}
	arcSlot, arc := -1, []byte(nil)
	if arcPath != "" {
		if arcSlot, arc, err = replaceArc(w, arcPath); err != nil {
			return err
		}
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
		return errors.New("the rebuilt TMD is not fakesigned; installing would fail")
	}
	if ticket, err = w.GetTicket(); err != nil || !channelpkg.IsFakesigned(ticket) {
		return errors.New("the rebuilt ticket is not fakesigned; installing would fail")
	}
	// Read the new DOL back through the WAD to be sure it decrypts and matches.
	back, err := w.GetContent(slot)
	if err != nil || !bytes.Equal(back, dol) {
		return fmt.Errorf("the patched DOL doesn't read back from the WAD: %v", err)
	}
	if arcSlot >= 0 {
		if back, err := w.GetContent(arcSlot); err != nil || !bytes.Equal(back, arc) {
			return fmt.Errorf("the new arc doesn't read back from the WAD: %v", err)
		}
	}
	raw, err := w.GetWAD(w.Header.WADType)
	if err != nil {
		return err
	}
	if err = os.WriteFile(out, raw, 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: main DOL %d -> %d bytes, %d bytes total\n", out, len(old), len(dol), len(raw))
	return nil
}
