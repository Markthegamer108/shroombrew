package channelpkg

import (
	"os"
	"path/filepath"
	"testing"
)

// Photo Channel 1.1 is a system title (00010002-HAYA). Only the listed system
// channels may be imported, only when named, and never the Wii Shop Channel.
func TestSystemChannelImport(t *testing.T) {
	root := filepath.Join(t.TempDir(), "store")
	m, err := ImportChannel(fixture(t, 0x0001000248415941), root, "0001000248415941")
	if err != nil {
		t.Fatalf("Photo Channel 1.1: %v", err)
	}
	if _, err = Load(root, m.TitleID); err != nil {
		t.Fatalf("stored Photo Channel 1.1 does not load: %v", err)
	}
	for _, tc := range []struct {
		name     string
		title    uint64
		expected string
	}{
		{"Wii Shop Channel", 0x0001000248414241, "0001000248414241"},
		{"News Channel", 0x0001000248414750, "0001000248414750"},
		{"IOS", 0x0000000100000038, "0000000100000038"},
		{"Photo WAD for another title", 0x0001000248415941, "0001000248414141"},
	} {
		if _, err := ImportChannel(fixture(t, tc.title), root, tc.expected); err == nil {
			t.Errorf("%s imported", tc.name)
		}
	}
	// An unnamed import (the operator's import-channel tool) stays application-only.
	input := filepath.Join(t.TempDir(), "photo.wad")
	if err := writeFile(input, fixture(t, 0x0001000248415941)); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(input, filepath.Join(t.TempDir(), "store")); err == nil {
		t.Error("unnamed import accepted a system title")
	}
	if Installable("0001000248414241") || Importable("0001000248414750") || !Installable("0001000248414750") || !Installable("000100024841594B") {
		t.Error("recipe system titles must be installable without accepting stock WAD imports")
	}
}

func writeFile(name string, b []byte) error { return os.WriteFile(name, b, 0o600) }
