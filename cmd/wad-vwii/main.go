// Command wad-vwii builds the Wii U (vWii) variant of a Shroombrew Wii Shop
// WAD. Nintendo's pages ask shop.isCompatibleMode whether they run on a Wii U;
// Nintendo's own vWii channel answers true, the Wii one always false. The rest
// of the channel is the same, so only that answer changes.
//
//	wad-vwii <wii.wad> <out.wad>
package main

import (
	"encoding/binary"
	"fmt"
	"os"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
	"github.com/wii-tools/wadlib"
)

const (
	dolIndex = 1          // content 0x5E, the channel's program
	flagAddr = 0x8002B89C // getter of shop.isCompatibleMode
	flagOld  = 0x886D9319 // lbz r3, -0x6ce7(r13)
	flagNew  = 0x38600001 // li r3, 1
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: wad-vwii <wii.wad> <out.wad>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// fileOffset finds an address of the running program in the DOL file.
func fileOffset(dol []byte, addr uint32) (uint32, error) {
	if len(dol) < 0x100 {
		return 0, fmt.Errorf("DOL is too short")
	}
	for i := 0; i < 18; i++ {
		off := binary.BigEndian.Uint32(dol[4*i:])
		load := binary.BigEndian.Uint32(dol[0x48+4*i:])
		size := binary.BigEndian.Uint32(dol[0x90+4*i:])
		if addr >= load && addr-load < size && uint64(off)+uint64(addr-load)+4 <= uint64(len(dol)) {
			return off + addr - load, nil
		}
	}
	return 0, fmt.Errorf("address %08X is not in the DOL", addr)
}

func run(inPath, outPath string) error {
	w, err := wadlib.LoadWADFromFile(inPath)
	if err != nil {
		return fmt.Errorf("load WAD: %w", err)
	}
	if id := w.TMD.TitleID; id != 0x0001000248414241 && id != 0x000100024841424B {
		return fmt.Errorf("not a Wii Shop Channel (title %016X)", id)
	}
	dol, err := w.GetContent(dolIndex)
	if err != nil {
		return fmt.Errorf("read DOL: %w", err)
	}
	off, err := fileOffset(dol, flagAddr)
	if err != nil {
		return err
	}
	if got := binary.BigEndian.Uint32(dol[off:]); got != flagOld {
		return fmt.Errorf("unexpected instruction %08X at %08X", got, flagAddr)
	}
	binary.BigEndian.PutUint32(dol[off:], flagNew)
	if err = w.UpdateContent(dolIndex, dol); err != nil {
		return fmt.Errorf("replace DOL: %w", err)
	}
	tmd, err := w.GetTMD()
	if err != nil {
		return err
	}
	if err = channelpkg.FakesignTMDAt(tmd, channelpkg.FakesignFieldTMD); err != nil {
		return err
	}
	if !channelpkg.IsFakesigned(tmd) {
		return fmt.Errorf("rebuilt TMD is not fakesigned")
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
	raw, err := w.GetWAD(w.Header.WADType)
	if err != nil {
		return err
	}
	return os.WriteFile(outPath, raw, 0o644)
}
