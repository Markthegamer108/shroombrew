package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func regionRequest(region, country string) *http.Request {
	r := httptest.NewRequest("GET", "/", nil)
	if region != "" {
		r.AddCookie(&http.Cookie{Name: "shroombrew_region", Value: region})
	}
	if country != "" {
		r.AddCookie(&http.Cookie{Name: "shroombrew_country", Value: country})
	}
	return r
}

func TestYouTubeRecipeUsesCoarseEURegion(t *testing.T) {
	for _, country := range []string{"AU", "PL", "CZ", "RU", "GB", "DE", "UK"} {
		app := catalogApp{Slug: "youtube", Shop: Shop{TitleId: "0001000148435850"}}
		if got := recipeForCountry(app, country); got != "revivemii-youtube-eu" {
			t.Errorf("YouTube recipe for %s = %q, want EU", country, got)
		}
	}
	for _, country := range []string{"US", "CA", "MX", "BR", "JP", "KR"} {
		app := catalogApp{Slug: "youtube", Shop: Shop{TitleId: "0001000148435845"}}
		if got := recipeForCountry(app, country); got != "revivemii-youtube-us" {
			t.Errorf("YouTube recipe for %s = %q, want US", country, got)
		}
	}

	s := &storefront{}
	yt := catalogApp{
		Slug: "youtube", Licensed: true,
		Shop: Shop{TitleId: "0001000148435845"},
		Variants: []catalogVariant{
			{RegionGroup: "US", TitleID: "0001000148435845", Zip: "https://example.test/us.wad"},
			{RegionGroup: "EU", TitleID: "0001000148435850", Zip: "https://example.test/eu.wad"},
		},
	}
	for _, country := range []string{"AU", "PL", "CZ", "RU"} {
		got := s.regionApp(yt, regionRequest("EU", country))
		if got.recipeID != "revivemii-youtube-eu" {
			t.Errorf("EU %s YouTube recipe = %q", country, got.recipeID)
		}
	}
}

func TestRegionWorldReleaseBeatsUSAFallback(t *testing.T) {
	s := &storefront{}
	app := catalogApp{
		Slug: "world-and-usa", Licensed: true,
		Shop: Shop{TitleId: "0001000148414141"},
		Variants: []catalogVariant{
			{RegionGroup: "US", TitleID: "0001000148414141", Zip: "https://example.test/usa.wad"},
			{RegionGroup: "OTHER", TitleID: "0001000148414142", Zip: "https://example.test/world.wad"},
		},
	}
	for _, region := range []string{"JP", "EU", "KR"} {
		got := s.regionApp(app, regionRequest(region, ""))
		if got.Shop.TitleId != "0001000148414142" {
			t.Errorf("%s console selected %s, want World release", region, got.Shop.TitleId)
		}
	}
	got := s.regionApp(app, regionRequest("US", "US"))
	if got.Shop.TitleId != "0001000148414141" {
		t.Errorf("US console selected %s, want USA release", got.Shop.TitleId)
	}
}

func TestRegionPrefersCountryReleaseInUSGroup(t *testing.T) {
	s := &storefront{}
	app := catalogApp{
		Slug: "north-america", Licensed: true,
		Shop: Shop{TitleId: "0001000148414141"},
		Variants: []catalogVariant{
			{Region: "usa", RegionGroup: "US", TitleID: "0001000148414141", Zip: "https://example.test/usa.wad"},
			{Region: "canada", RegionGroup: "US", TitleID: "0001000148414143", Zip: "https://example.test/ca.wad"},
			{Region: "mexico", RegionGroup: "US", TitleID: "0001000148414144", Zip: "https://example.test/mx.wad"},
		},
	}
	for country, want := range map[string]string{
		"CA": "0001000148414143",
		"MX": "0001000148414144",
		"US": "0001000148414141",
	} {
		got := s.regionApp(app, regionRequest("US", country))
		if got.Shop.TitleId != want {
			t.Errorf("US-group %s selected %s, want %s", country, got.Shop.TitleId, want)
		}
	}
}

func TestWorldOnlyTitlesAvailableInEveryRegion(t *testing.T) {
	app := catalogApp{
		Slug: "world-only", Licensed: true,
		Shop: Shop{TitleId: "0001000148414141"},
		Variants: []catalogVariant{
			{Region: "world", RegionGroup: "OTHER", TitleID: "0001000148414142", Zip: "https://example.test/world.wad"},
		},
	}
	for _, region := range []string{"US", "EU", "JP", "KR"} {
		if !availableIn(app, region) {
			t.Errorf("World-only title unavailable in %s", region)
		}
	}
}
