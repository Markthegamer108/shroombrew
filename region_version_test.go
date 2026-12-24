package main

import "testing"

// Each region's release is built with its own version: with the American one
// the European Sonic ("source WAD TMD version 2 does not match pinned version
// 1") and half of all other regional releases could not be prepared.
func TestRegionalReleaseKeepsItsVersion(t *testing.T) {
	one, two := 1, 2
	app := catalogApp{Slug: "sonic", Category: "Virtual Console", Licensed: true}
	app.Shop.TitleId, app.Shop.Version = "000100014d414845", 1
	app.URL.Zip = "https://repo.mariocube.com/us.wad"
	app.Variants = []catalogVariant{
		{RegionGroup: "US", Region: "usa", TitleID: "000100014d414845", Zip: "https://repo.mariocube.com/us.wad", TitleVersion: &one},
		{RegionGroup: "EU", Region: "europe", TitleID: "000100014d414850", Zip: "https://repo.mariocube.com/eu.wad", TitleVersion: &two},
		{RegionGroup: "JP", Region: "japan", TitleID: "000100014d41484a", Zip: "https://repo.mariocube.com/jp.wad"},
	}
	s := &storefront{}
	for region, want := range map[string]uint16{"US": 1, "EU": 2, "JP": 1} {
		got, ok := recipeForApp(s.selectAppForRegion(app, region, ""))
		if !ok || got.Version != want {
			t.Errorf("%s: recipe %+v, want version %d", region, got, want)
		}
	}
	if isReleaseVersion(app, 1) || !isReleaseVersion(app, 2) {
		t.Error("isReleaseVersion does not know the regional releases")
	}
}
