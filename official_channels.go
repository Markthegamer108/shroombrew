package main

// Some homebrew authors made a Wii Menu channel for their app themselves.
// Those channels only start an app that is already on the SD card. The shop's
// channel also brings the app along, so it takes the author's banner, icon and
// sound and keeps its own starter. official_channels.json says where each one
// was published and pins the file; tools/official_banners.py makes both.

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

//go:embed official_channels.json
var officialChannelsJSON []byte

type officialChannel struct {
	Source    string `json:"source"`
	WADSHA256 string `json:"wad_sha256"`
	Size      int    `json:"size"`
	SHA256    string `json:"sha256"`
}

var officialChannels = func() map[string]officialChannel {
	m := map[string]officialChannel{}
	checkError(json.Unmarshal(officialChannelsJSON, &m))
	return m
}()

var officialChannelsDir = "official-channels"

// officialBanner is the first content of the author's own channel, or nil.
func officialBanner(slug string) []byte {
	c, ok := officialChannels[slug]
	if !ok {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(officialChannelsDir, slug+".bnr"))
	if err != nil {
		log.Printf("official channel %s: %v", slug, err)
		return nil
	}
	if sum := sha256.Sum256(data); len(data) != c.Size || hex.EncodeToString(sum[:]) != c.SHA256 {
		log.Printf("official channel %s: not the listed file", slug)
		return nil
	}
	return data
}
