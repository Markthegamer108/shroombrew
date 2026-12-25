package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOfficialBanner(t *testing.T) {
	old := officialChannelsDir
	defer func() { officialChannelsDir = old }()
	officialChannelsDir = t.TempDir()
	if len(officialChannels) < 20 {
		t.Fatal("list:", len(officialChannels))
	}
	if officialBanner("wiimc") != nil || officialBanner("no-such-app") != nil {
		t.Fatal("banner without a file")
	}
	os.WriteFile(filepath.Join(officialChannelsDir, "wiimc.bnr"), []byte("something else"), 0o600)
	if officialBanner("wiimc") != nil {
		t.Fatal("a file that isn't the listed one was used")
	}
}
