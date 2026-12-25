package channelpkg

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestForwarderDOL(t *testing.T) {
	dol, err := ForwarderDOL("sd:/apps/Demo_App/boot.dol", "1.0.0+deadbeef")
	if err != nil {
		t.Fatal(err)
	}
	if len(dol) != len(forwarderProgram) {
		t.Fatalf("patched DOL is %d bytes, was %d", len(dol), len(forwarderProgram))
	}
	if n := bytes.Count(dol, []byte(forwarderMagic)); n != 1 {
		t.Fatalf("found %d config blocks", n)
	}
	at := bytes.Index(dol, []byte(forwarderMagic)) + len(forwarderMagic)
	area := dol[at : at+forwarderConfigArea]
	if !bytes.HasPrefix(area, []byte("sd:/apps/Demo_App/boot.dol\x001.0.0+deadbeef\x00")) {
		t.Fatalf("config block is %q", area[:64])
	}
	if !bytes.Equal(area[len("sd:/apps/Demo_App/boot.dol\x001.0.0+deadbeef\x00"):], make([]byte, forwarderConfigArea-len("sd:/apps/Demo_App/boot.dol\x001.0.0+deadbeef\x00"))) {
		t.Fatal("config padding was not cleared")
	}

	for _, path := range []string{"", "sd:/apps/x", "/apps/x/boot.dol", "sd:/apps/../boot.dol", "sd:/apps/x/boot.elf"} {
		if _, err := ForwarderDOL(path, "1"); err == nil {
			t.Fatalf("accepted path %q", path)
		}
	}
	if _, err := ForwarderDOL("sd:/apps/x/boot.dol", ""); err == nil {
		t.Fatal("accepted an empty marker")
	}
}

// The Wii Menu starts a channel at 0x80003400 in real mode and ignores the
// DOL's entry point, so the forwarder needs a branch to its start code there.
func TestForwarderStartsFromWiiMenu(t *testing.T) {
	const menuEntry = 0x80003400
	word := func(at uint32) uint32 { return binary.BigEndian.Uint32(forwarderProgram[at:]) }
	entry := word(0xe0)
	for i := uint32(0); i < 7; i++ {
		off, addr, size := word(i*4), word(72+i*4), word(144+i*4)
		if size == 0 || addr > menuEntry || addr+size <= menuEntry {
			continue
		}
		op := word(off + menuEntry - addr)
		if op>>26 != 18 || op&3 != 0 {
			t.Fatalf("instruction at %#x is %#x, want a relative branch", menuEntry, op)
		}
		if to := menuEntry + uint32(int32(op<<6)>>6)&^3; to != entry {
			t.Fatalf("branch goes to %#x, the program starts at %#x", to, entry)
		}
		return
	}
	t.Fatalf("no code at %#x: the channel would crash when opened", menuEntry)
}
