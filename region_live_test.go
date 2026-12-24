package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

// Builds real regional releases from their WADs. Needs the network:
// SHOP_REGION_CATALOG=catalog.json SHOP_REGION_SLUGS=a,b go test -run TestRegionalBuilds
func TestRegionalBuilds(t *testing.T) {
	path := os.Getenv("SHOP_REGION_CATALOG")
	if path == "" {
		t.Skip("set SHOP_REGION_CATALOG to build real releases")
	}
	t.Setenv("SHROOMBREW_DIRECT_SD", "1")
	t.Setenv("SHROOMBREW_NATIVE_EC", "1")
	s, err := newStorefront(path)
	if err != nil {
		t.Fatal(err)
	}
	s.channelsRoot = t.TempDir()
	for _, slug := range strings.Split(os.Getenv("SHOP_REGION_SLUGS"), ",") {
		base, ok := s.bySlug[slug]
		if !ok {
			t.Errorf("%s: not in the catalog", slug)
			continue
		}
		for _, v := range base.Variants {
			if v.RegionGroup != "EU" && v.RegionGroup != "JP" {
				continue
			}
			app := s.selectAppForRegion(base, v.RegionGroup, "")
			start := time.Now()
			err := s.ensureChannel(context.Background(), app)
			ready := err == nil && s.hasNativeSDPackage(app)
			t.Logf("%s %s %s v%d: ready=%v err=%v (%s)", slug, v.RegionGroup, app.Shop.TitleId, app.Shop.Version, ready, err, time.Since(start).Round(time.Second))
			if !ready {
				t.Errorf("%s %s could not be prepared", slug, v.RegionGroup)
			}
		}
	}
}
