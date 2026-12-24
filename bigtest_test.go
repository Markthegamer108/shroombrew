package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
)

func TestBigChannel(t *testing.T) {
	if _, err := os.Stat("catalog.json"); os.IsNotExist(err) {
		t.Skip("needs the server's catalog.json")
	}
	os.Setenv("SHROOMBREW_DIRECT_SD", "1")
	os.Setenv("SHROOMBREW_NATIVE_EC", "1")
	s, err := newStorefront("catalog.json")
	if err != nil { t.Fatal(err) }
	app, ok := s.bySlug["OceanPop"]
	if !ok { t.Fatal("OceanPop not in catalog") }
	if !canSynthesize(app) { t.Fatal("OceanPop cannot be synthesized (over cap?)") }
	// build into a scratch directory, not the server's ./channels
	s.channelsRoot = t.TempDir()
	start := time.Now()
	if err = s.ensureChannel(context.Background(), app); err != nil { t.Fatal(err) }
	elapsed := time.Since(start)
	if !s.hasNativeSDPackage(app) { t.Fatal("built channel not recognized") }
	id := strings.ToLower(classicTitleIDForApp(app))
	m, err := channelpkg.Load(s.channelsRoot, id)
	if err != nil { t.Fatal(err) }
	tot := int64(0)
	entries, _ := os.ReadDir(filepath.Join(s.channelsRoot, id))
	for _, e := range entries {
		if fi, err := e.Info(); err == nil { tot += fi.Size() }
	}
	t.Logf("SUCCESS: %s v%d kind=%q built in %s, package %d bytes", m.TitleID, m.Version, m.Kind, elapsed.Round(time.Millisecond), tot)
}
