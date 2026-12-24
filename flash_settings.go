package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/flashpkg"
)

// flashSettings are one Flash title's own settings, written in flash.json as
//
//	"flash_settings": {
//	  "quality": "low",                          low, medium (default) or high; low is fastest
//	  "zoom": "auto",                            see flashpkg.Options.Zoom
//	  "buttons": {"b": "space", "nunchuk z": "p"},  see flashpkg.Buttons
//	  "saves": ["store"],                        the movie's SharedObject.getLocal names
//	  "files": "mygame"                          more files of the game: flash/mygame/
//	}
//
// All of them are optional: without them a game gets the pointer, the D-pad as
// arrow keys and the whole stage on screen.
type flashSettings struct {
	Quality string            `json:"quality,omitempty"`
	Zoom    string            `json:"zoom,omitempty"`
	Buttons map[string]string `json:"buttons,omitempty"`
	Saves   []string          `json:"saves,omitempty"`
	Files   string            `json:"files,omitempty"`
}

func (f flashSettings) quality() string {
	switch f.Quality {
	case "low", "high":
		return f.Quality
	}
	return "medium"
}

var flashFolder = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,80}$`)

// flashFiles reads the further files of a game made of several, from
// flash/<folder>/ beside the catalogue.
func (s *storefront) flashFiles(folder string) ([]flashpkg.Asset, error) {
	if folder == "" {
		return nil, nil
	}
	if !flashFolder.MatchString(folder) {
		return nil, fmt.Errorf("%q is not a folder name", folder)
	}
	root := filepath.Join(s.flashRoot, folder)
	var out []flashpkg.Asset
	total := 0
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is not a plain file", d.Name())
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if total += len(data); total > flashpkg.MaxSWF || len(out) >= 2000 {
			return errors.New("too many or too large files")
		}
		out = append(out, flashpkg.Asset{Path: filepath.ToSlash(rel), Data: data})
		return nil
	})
	return out, err
}
