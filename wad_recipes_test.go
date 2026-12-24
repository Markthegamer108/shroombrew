package main

import (
	"testing"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
)

func TestWiimmfiRecipeCoversGameWADCategories(t *testing.T) {
	app := catalogApp{
		Slug:     "sample-wiiware",
		Category: "WiiWare",
		Licensed: true,
		Shop:     Shop{TitleId: "00010001abcdef12", Version: 7},
	}
	app.URL.Zip = "https://repo.mariocube.com/WADs/sample.wad"
	recipe, ok := recipeForApp(app)
	if !ok {
		t.Fatal("licensed WiiWare title has no Wiimmfi recipe")
	}
	if recipe.ID != "wiimmfi-wad-game-00010001abcdef12" ||
		recipe.TitleID != "00010001abcdef12" ||
		recipe.Version != 7 ||
		recipe.BuildKind != "wiimmfi-wad-game" ||
		recipe.WADURL != app.URL.Zip {
		t.Fatalf("recipe = %+v", recipe)
	}

	manifest := channelpkg.Manifest{
		TitleID: recipe.TitleID,
		Version: recipe.Version,
		Kind:    "channel",
		Recipe:  recipe.ID,
	}
	if !recipeManifestMatchesTitle(manifest, recipe.TitleID) {
		t.Fatal("dynamic WiiWare recipe manifest was not recognized")
	}
	if channelPackageMatches(app, manifest) == false {
		t.Fatal("matching WiiWare recipe package was not recognized")
	}
	stale := manifest
	stale.Version = recipe.Version - 1
	if channelPackageMatches(app, stale) {
		t.Fatal("stale WiiWare recipe package version was accepted")
	}
	// The WAD's own version counts when the catalog has another one.
	stale.Source = recipe.WADURL
	if !channelPackageMatches(app, stale) {
		t.Fatal("package built from the catalog's own WAD was refused over its version")
	}

	for _, other := range []catalogApp{
		{Slug: "vc", Category: "Virtual Console", Licensed: true, Shop: Shop{TitleId: "00010001abcdef12", Version: 7}},
		{Slug: "dlc", Category: "DLC", Licensed: true, Shop: Shop{TitleId: "00010001abcdef12", Version: 7}},
		{Slug: "homebrew", Category: "WiiWare", Shop: Shop{TitleId: "00010001abcdef12", Version: 7}},
		{Slug: "unversioned", Category: "WiiWare", Licensed: true, Shop: Shop{TitleId: "00010001abcdef12"}},
		{Slug: "no-title-id", Category: "WiiWare", Licensed: true, Shop: Shop{Version: 7}},
	} {
		// "unversioned" has no source WAD: version 0 cannot be pinned.
		if other.Slug == "no-title-id" || other.Slug == "vc" {
			other.URL.Zip = "https://repo.mariocube.com/WADs/x/game.wad"
		}
		if other.Category == "Virtual Console" {
			got, ok := recipeForApp(other)
			if !ok || got.BuildKind != "wiimmfi-wad-game" {
				t.Errorf("licensed Virtual Console title has no Wiimmfi recipe: %+v", other)
			}
			continue
		}
		if got, ok := recipeForApp(other); ok && got.BuildKind == "wiimmfi-wad-game" {
			t.Errorf("%s unexpectedly received a Wiimmfi WAD-game recipe: %+v", other.Slug, got)
		}
		if other.Slug == "unversioned" || other.Slug == "no-title-id" {
			if _, ok := recipeForApp(other); ok {
				t.Fatalf("%s WiiWare title received an unpinned recipe", other.Slug)
			}
			if channelPackageMatches(other, channelpkg.Manifest{Kind: "channel", Version: 1}) {
				t.Fatal("unversioned WiiWare title accepted a cached stock WAD")
			}
			if _, ok := (&storefront{}).downloadTarget(other); ok {
				t.Fatal("unversioned WiiWare title fell back to an unpatched WAD")
			}
			if canSynthesize(other) {
				t.Fatal("unversioned WiiWare title was eligible for an unpatched build")
			}
			if !classicTitleFor(other).NotAvailable {
				t.Fatal("unversioned WiiWare title was shown as available")
			}
		}
	}
}

// Version 0 is a real title version (453 catalog WiiWare/VC games). The
// source WAD's TMD pins it, so such games get a recipe and reach the
// destination choice instead of falling through to the SD-only ZIP job.
func TestWiimmfiRecipeAcceptsVersionZeroWithSourceWAD(t *testing.T) {
	app := catalogApp{Slug: "v0", Category: "Virtual Console", Licensed: true, Shop: Shop{TitleId: "000100014a444445"}}
	app.URL.Zip = "https://repo.mariocube.com/WADs/x/game.wad"
	recipe, ok := recipeForApp(app)
	if !ok || recipe.Version != 0 || recipe.WADURL != app.URL.Zip || recipe.BuildKind != "wiimmfi-wad-game" {
		t.Fatalf("version-0 game recipe = %+v, %v", recipe, ok)
	}
	if !canSynthesize(app) {
		t.Fatal("version-0 game with a source WAD cannot be built")
	}
	if classicTitleFor(app).NotAvailable {
		t.Fatal("version-0 game with a source WAD was shown as unavailable")
	}
}

func TestRecipeCountrySelection(t *testing.T) {
	tests := []struct {
		name    string
		app     catalogApp
		country string
		want    string
	}{
		{
			name:    "youtube pal uses region-free revive recipe",
			app:     catalogApp{Slug: "youtube", Shop: Shop{TitleId: "0001000148435850"}},
			country: "GB",
			want:    "revivemii-youtube-eu",
		},
		{
			name:    "youtube usa",
			app:     catalogApp{Slug: "youtube", Shop: Shop{TitleId: "0001000148435845"}},
			country: "US",
			want:    "revivemii-youtube-us",
		},
		{
			name:    "forecast pal",
			app:     catalogApp{Shop: Shop{TitleId: "0001000248414650"}},
			country: "GB",
			want:    "wiilink-forecast-pal",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := recipeForCountry(tt.app, tt.country)
			if got != tt.want {
				t.Fatalf("recipeForCountry() = %q; want %q", got, tt.want)
			}
			if _, ok := wiiLinkRecipes[got]; !ok {
				t.Fatalf("recipe %q is not registered", got)
			}
		})
	}
}
