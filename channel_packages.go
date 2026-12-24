package main

import (
	"errors"
	"strings"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
)

// loadAppPackage loads the package for the release selected on app. Recipe
// packages live in their own slot per recipe, so titles that share a title ID
// (YouTube USA/PAL, Wii Room languages, ...) never replace one another.
func (s *storefront) loadAppPackage(app catalogApp) (channelpkg.Manifest, error) {
	if recipe, ok := recipeForApp(app); ok {
		m, err := channelpkg.LoadRecipe(s.channelsRoot, recipe.ID)
		if err != nil {
			return m, err
		}
		if !channelPackageMatches(app, m) {
			return channelpkg.Manifest{}, errors.New("stored recipe package does not match the selected release")
		}
		return m, nil
	}
	id := strings.ToLower(classicTitleIDForApp(app))
	m, err := channelpkg.Load(s.channelsRoot, id)
	if err != nil {
		return m, err
	}
	if !channelPackageMatches(app, m) {
		return channelpkg.Manifest{}, errors.New("stored package does not match the selected release")
	}
	return m, nil
}

// nativePackageForTitle resolves an ECS PurchaseTitle request, which carries
// the title ID plus the console's region and country but no recipe ID. It
// applies the same selection as regionApp and loads that exact recipe slot.
func (s *storefront) nativePackageForTitle(titleID, region, country string) (channelpkg.Manifest, error) {
	titleID = strings.ToLower(strings.TrimSpace(titleID))
	if !channelpkg.Installable(titleID) {
		return channelpkg.Manifest{}, errors.New("invalid title ID")
	}
	catalogMatch := false
	matches := make(map[string]catalogApp)
	for _, app := range s.apps {
		selected := s.selectAppForRegion(app, region, country)
		selectedID := classicTitleIDForApp(selected)
		if !strings.EqualFold(selectedID, titleID) {
			continue
		}
		// ECS requests contain no application or recipe selector. Never let
		// catalog order decide which package is issued for a shared title ID.
		matches[selected.Slug] = selected
	}
	if len(matches) > 1 {
		return channelpkg.Manifest{}, errors.New("title ID is ambiguous across catalog apps")
	}
	for _, selected := range matches {
		if recipe, ok := recipeForApp(selected); ok {
			catalogMatch = true
			m, err := channelpkg.LoadRecipe(s.channelsRoot, recipe.ID)
			if err == nil && channelPackageMatches(selected, m) {
				return m, nil
			}
			continue
		}
		catalogMatch = true
		m, err := channelpkg.Load(s.channelsRoot, titleID)
		if err == nil && channelPackageMatches(selected, m) {
			return m, nil
		}
	}
	// A package imported outside the catalog (for example a system channel)
	// is still usable, but a legacy recipe package stored under a title ID is
	// not: recipe releases must be selected through their own slot.
	if !catalogMatch {
		if m, err := channelpkg.Load(s.channelsRoot, titleID); err == nil && m.Recipe == "" {
			return m, nil
		}
	}
	return channelpkg.Manifest{}, errors.New("native channel package is not available")
}
