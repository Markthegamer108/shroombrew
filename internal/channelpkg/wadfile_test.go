package channelpkg

import (
	"bytes"
	"testing"

	"github.com/wii-tools/wadlib"
)

// A stored package turns back into a WAD with the same title, version and
// contents, which loads like any other WAD (Dolphin's Install WAD reads it).
func TestPackageWADRoundTrip(t *testing.T) {
	const title = "00010001a1b2c3d5"
	payload := bytes.Repeat([]byte("dolphin-install-wad-"), 4000)
	built, err := BuildChannel(Channel{Slug: "Demo", Name: "Demo App", Author: "Shroombrew", Version: "1.0",
		IconPNG: testIcon(t), Payload: payload, TitleID: 0x00010001a1b2c3d5, TitleVersion: 7})
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if _, err := Publish(built, root, "Demo", title); err != nil {
		t.Fatal(err)
	}
	out, err := PackageWAD(root, title)
	if err != nil {
		t.Fatal(err)
	}
	// header: size 0x20, then type "Is" and version 0, as Nintendo's WADs
	if !bytes.Equal(out[:8], []byte{0, 0, 0, 0x20, 'I', 's', 0, 0}) {
		t.Fatalf("WAD header % x", out[:8])
	}
	orig, err := wadlib.LoadWAD(built)
	if err != nil {
		t.Fatal(err)
	}
	got, err := wadlib.LoadWAD(out)
	if err != nil {
		t.Fatalf("rebuilt WAD does not load: %v", err)
	}
	if got.TMD.TitleID != orig.TMD.TitleID || got.TMD.TitleVersion != 7 || len(got.Data) != len(orig.Data) {
		t.Fatalf("rebuilt WAD: title %016x v%d, %d contents", got.TMD.TitleID, got.TMD.TitleVersion, len(got.Data))
	}
	for i := range orig.Data {
		a, err := orig.GetContent(i)
		if err != nil {
			t.Fatal(err)
		}
		b, err := got.GetContent(i)
		if err != nil {
			t.Fatalf("content %d: %v", i, err)
		}
		if !bytes.Equal(a, b) {
			t.Fatalf("content %d differs after the round trip", i)
		}
	}
	if _, err := PackageWAD(root, "0001000111111111"); err == nil {
		t.Fatal("a missing package produced a WAD")
	}
}
