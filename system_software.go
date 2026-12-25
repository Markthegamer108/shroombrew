package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
)

// Every title names the system software (IOS) it runs on. When a console does
// not have it, the Wii Shop Channel fetches it from the same content server
// before the title, so without these files such a console gets error 204056.
//
// The files are Nintendo's own, unchanged and signed, and come from Nintendo's
// update server. system_software.json lists every file by size and SHA-256; nothing
// else is ever passed on. They are kept in channels/.ios, so the shop does not
// depend on Nintendo's server once they are there.

//go:embed system_software.json
var systemIOSList []byte

type systemIOS struct {
	Version int                `json:"version"`
	Files   map[string]iosFile `json:"files"`
}

type iosFile struct {
	Size   int64
	SHA256 string
}

func (f *iosFile) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, &[]any{&f.Size, &f.SHA256})
}

var systemIOSTitles = func() map[string]systemIOS {
	var m map[string]systemIOS
	if err := json.Unmarshal(systemIOSList, &m); err != nil {
		panic(err)
	}
	return m
}()

var systemIOSPattern = regexp.MustCompile(`^00000001000000[0-9a-f]{2}$`)

type systemIOSStore struct {
	dir    string // where the files are kept
	source string // Nintendo's content server
	client *http.Client
	mu     sync.Mutex
}

func newSystemIOSStore(channelsRoot string) *systemIOSStore {
	return &systemIOSStore{dir: filepath.Join(channelsRoot, ".ios"), source: wadpatch.DefaultNUSBase, client: &http.Client{Timeout: 45 * time.Second}}
}

// file returns one listed file, from disk or, the first time, from Nintendo.
func (s *systemIOSStore) file(ctx context.Context, titleID, name string) ([]byte, error) {
	title := systemIOSTitles[titleID]
	if name == fmt.Sprintf("tmd.%d", title.Version) {
		name = "tmd"
	}
	want, ok := title.Files[name]
	if !ok {
		return nil, os.ErrNotExist
	}
	path := filepath.Join(s.dir, titleID, name)
	if data, err := os.ReadFile(path); err == nil && want.matches(data) {
		return data, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if data, err := os.ReadFile(path); err == nil && want.matches(data) {
		return data, nil // fetched while waiting
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.source+"/"+titleID+"/"+name, nil)
	if err != nil {
		return nil, err
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s/%s: %s", titleID, name, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, want.Size+1))
	if err != nil {
		return nil, err
	}
	if !want.matches(data) {
		return nil, fmt.Errorf("%s/%s: not the listed file", titleID, name)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
		if err = os.WriteFile(path+".new", data, 0o644); err == nil {
			err = os.Rename(path+".new", path)
		}
		if err != nil {
			log.Printf("system software %s/%s not kept: %v", titleID, name, err)
		}
	}
	return data, nil
}

func (f iosFile) matches(data []byte) bool {
	sum := sha256.Sum256(data)
	return int64(len(data)) == f.Size && hex.EncodeToString(sum[:]) == f.SHA256
}

// warm fetches whatever is not on disk yet.
func (s *systemIOSStore) warm() {
	for id, title := range systemIOSTitles {
		for name := range title.Files {
			if _, err := s.file(context.Background(), id, name); err != nil {
				log.Printf("system software: %v", err)
			}
		}
	}
}

// ServeHTTP answers .../<system title ID>/<file>. The console asks below the
// address it was given for the title, so a recipe's prefix may come first.
func (s *systemIOSStore) ServeHTTP(w http.ResponseWriter, r *http.Request, titleID, name string) {
	data, err := s.file(r.Context(), titleID, strings.ToLower(name))
	if os.IsNotExist(err) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("system software: %v", err)
		http.Error(w, "Temporarily unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
}
