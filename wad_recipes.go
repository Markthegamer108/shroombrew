package main

import (
	"strconv"
	"strings"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
)

var wiiLinkRecipes = makeWiiLinkRecipes()

func recipeID(id, tid string, version uint16, folder string, patches ...wadpatch.ContentPatch) wadpatch.Recipe {
	return wadpatch.Recipe{ID: id, TitleID: tid, Version: version, PatcherFolder: folder, Patches: patches}
}

func patch(index uint16, name string) wadpatch.ContentPatch {
	return wadpatch.ContentPatch{ContentIndex: index, Name: name}
}

func makeWiiLinkRecipes() map[string]wadpatch.Recipe {
	out := make(map[string]wadpatch.Recipe, 52)
	add := func(r wadpatch.Recipe) {
		out[r.ID] = r
	}
	for _, spec := range []struct {
		id, tid string
	}{
		{"us", "0001000248414645"}, {"pal", "0001000248414650"}, {"japan", "000100024841464a"},
	} {
		r := recipeID("wiilink-forecast-"+spec.id, spec.tid, 7, "forecast", patch(1, "Forecast_1"), patch(5, "Forecast_5"))
		add(r)
	}
	for _, spec := range []struct {
		id, tid string
	}{
		{"us", "0001000248414745"}, {"pal", "0001000248414750"}, {"japan", "000100024841474a"},
	} {
		add(recipeID("wiilink-news-"+spec.id, spec.tid, 7, "news", patch(1, "News_1")))
	}
	for _, spec := range []struct {
		id, tid, suffix string
		ticket          bool
	}{
		{"us", "0001000148415445", "USA", true},
		{"pal", "0001000148415450", "PAL", true},
		{"japan", "000100014841544a", "Japan", false},
	} {
		r := recipeID("wiilink-nintendo-channel-"+spec.id, spec.tid, 1792, "nc", patch(1, "NC_1_"+spec.suffix))
		r.TicketFromPatcher = spec.ticket
		add(r)
	}
	for _, spec := range []struct {
		id, tid, suffix string
		ticket          bool
	}{
		{"us", "0001000148414a45", "USA", true},
		{"pal", "0001000148414a50", "PAL", true},
		{"japan", "0001000148414a4a", "Japan", false},
	} {
		r := recipeID("wiilink-everybody-votes-"+spec.id, spec.tid, 512, "evc", patch(1, "EVC_1_"+spec.suffix))
		r.TicketFromPatcher = spec.ticket
		add(r)
	}
	for _, spec := range []struct {
		id, tid, suffix string
		ticket          bool
	}{
		{"us", "0001000148415045", "USA", true},
		{"pal", "0001000148415050", "PAL", true},
		{"japan", "000100014841504a", "Japan", false},
	} {
		r := recipeID("wiilink-check-mii-out-"+spec.id, spec.tid, 512, "cmoc",
			patch(1, "CMOC_1_"+spec.suffix), patch(4, "CMOC_4_"+spec.suffix))
		r.TicketFromPatcher = spec.ticket
		add(r)
	}

	// Wii Room is one Japanese title ID with separate WiiLink language
	// releases. These recipes are selected from the console's registered
	// country; each language remains pinned to the same official TMD version.
	wiiRoomID := "000100014843494a"
	wiiRoomLangs := []struct {
		id, label string
		indices   []uint16
	}{
		{"japan", "Japan", []uint16{1, 2}},
		{"english", "English", []uint16{0, 1, 2}},
		{"spanish", "Spanish", []uint16{0, 1, 2}},
		{"french", "French", []uint16{0, 1, 2}},
		{"german", "German", []uint16{0, 1, 2}},
		{"italian", "Italian", []uint16{0, 1, 2}},
		{"dutch", "Dutch", []uint16{0, 1, 2}},
		{"portuguese", "Portuguese", []uint16{0, 1, 2, 3, 4, 13}},
		{"russian", "Russian", []uint16{0, 1, 2, 3, 4, 9, 12, 13, 14}},
	}
	for _, lang := range wiiRoomLangs {
		r := recipeID("wiilink-wii-room-"+lang.id, wiiRoomID, 1025, "WiinoMa")
		if lang.id == "japan" {
			r.Patches = []wadpatch.ContentPatch{patch(1, "WiinoMa_1_Universal"), patch(2, "WiinoMa_2_Japan")}
		} else {
			r.TMDFromPatcher = true
			for _, index := range lang.indices {
				name := "WiinoMa_" + strings.ToUpper(strconv.FormatUint(uint64(index), 16)) + "_" + lang.label
				switch index {
				case 0:
					name = "WiinoMa_0_Universal"
				case 1:
					if lang.id == "portuguese" {
						name = "WiinoMa_1_Portuguese"
					} else if lang.id == "russian" {
						name = "WiinoMa_1_Russian"
					} else {
						name = "WiinoMa_1_Universal"
					}
				case 2:
					name = "WiinoMa_2_" + lang.label
				case 12:
					name = "WiinoMa_C_Russian"
				case 13:
					if lang.id == "portuguese" {
						name = "WiinoMa_D_Portuguese"
					} else {
						name = "WiinoMa_D_Russian"
					}
				case 14:
					name = "WiinoMa_E_Russian"
				}
				r.Patches = append(r.Patches, patch(index, name))
			}
		}
		add(r)
	}

	digicamJapan := recipeID("wiilink-digicam-japan", "000100014843444a", 1024, "Digicam", patch(1, "Digicam_1_Japan"))
	add(digicamJapan)
	digicamEnglish := recipeID("wiilink-digicam-english", "000100014843444a", 1024, "Digicam",
		patch(0, "Digicam_0_English"), patch(1, "Digicam_1_English"), patch(2, "Digicam_2_English"))
	digicamEnglish.TMDFromPatcher = true
	add(digicamEnglish)

	demaeJapan := recipeID("wiilink-demae-japan", "000100014843484a", 512, "Demae", patch(1, "Demae_1_Japan"))
	add(demaeJapan)
	demaeEnglish := recipeID("wiilink-demae-english", "000100014843484a", 512, "Demae",
		patch(0, "Demae_0_English"), patch(1, "Demae_1_English"), patch(2, "Demae_2_English"))
	demaeEnglish.TMDFromPatcher = true
	add(demaeEnglish)

	ktv := recipeID("wiilink-kirby-tv", "0001000148434d50", 257, "ktv", patch(2, "ktv_2"))
	ktv.TicketFromPatcher = true
	ktv.TMDFromPatcher = true
	add(ktv)
	for _, spec := range []struct {
		id, tid, suffix string
	}{
		{"us", "0001000148434645", "USA"},
		{"pal", "0001000148434650", "PAL"},
		{"japan", "000100014843464a", "Japan"},
	} {
		add(recipeID("wiilink-wii-speak-"+spec.id, spec.tid, 512, "ws", patch(1, "WiiSpeak_1_"+spec.suffix)))
	}

	dominos := recipeID("wiilink-dominos", "000100014843484a", 512, "Dominos",
		patch(0, "Dominos_0"), patch(1, "Dominos_1"), patch(2, "Dominos_2"))
	dominos.TMDFromPatcher = true
	add(dominos)
	justEat := recipeID("wiilink-just-eat", "000100014843484a", 512, "eater",
		patch(0, "JustEat_0_English"), patch(1, "JustEat_1_English"), patch(2, "JustEat_2_English"))
	justEat.TMDFromPatcher = true
	add(justEat)

	youtubeTicket := "https://patching.revivemii.xyz/tickets/0001000148435845.tik"
	youtubeUS := wadpatch.Recipe{
		ID:          "revivemii-youtube-us",
		TitleID:     "0001000148435845",
		Version:     1536,
		BuildKind:   "revivemii-youtube",
		TicketURL:   youtubeTicket,
		ReplaceHost: "http://ytv2.nossl.revivemii.xyz",
	}
	add(youtubeUS)
	youtubeEU := youtubeUS
	youtubeEU.ID = "revivemii-youtube-eu"
	euRegion := uint16(3)
	youtubeEU.Region = &euRegion
	youtubeEU.Fakesign = true
	add(youtubeEU)
	return out
}

func defaultRecipeID(titleID, slug string) string {
	tid := strings.ToLower(titleID)
	switch tid {
	case "0001000248414645":
		return "wiilink-forecast-us"
	case "0001000248414650":
		return "wiilink-forecast-pal"
	case "000100024841464a":
		return "wiilink-forecast-japan"
	case "0001000248414745":
		return "wiilink-news-us"
	case "0001000248414750":
		return "wiilink-news-pal"
	case "000100024841474a":
		return "wiilink-news-japan"
	case "0001000148415445":
		return "wiilink-nintendo-channel-us"
	case "0001000148415450":
		return "wiilink-nintendo-channel-pal"
	case "000100014841544a":
		return "wiilink-nintendo-channel-japan"
	case "0001000148414a45":
		return "wiilink-everybody-votes-us"
	case "0001000148414a50":
		return "wiilink-everybody-votes-pal"
	case "0001000148414a4a":
		return "wiilink-everybody-votes-japan"
	case "0001000148415045":
		return "wiilink-check-mii-out-us"
	case "0001000148415050":
		return "wiilink-check-mii-out-pal"
	case "000100014841504a":
		return "wiilink-check-mii-out-japan"
	case "000100014843494a":
		return "wiilink-wii-room-english"
	case "000100014843444a":
		return "wiilink-digicam-english"
	case "000100014843484a":
		switch {
		case strings.Contains(strings.ToLower(slug), "domino"):
			return "wiilink-dominos"
		case strings.Contains(strings.ToLower(slug), "just-eat"), strings.Contains(strings.ToLower(slug), "justeat"):
			return "wiilink-just-eat"
		default:
			return "wiilink-demae-english"
		}
	case "0001000148434d50":
		return "wiilink-kirby-tv"
	case "0001000148434645":
		return "wiilink-wii-speak-us"
	case "0001000148434650":
		return "wiilink-wii-speak-pal"
	case "000100014843464a":
		return "wiilink-wii-speak-japan"
	case "0001000148435845":
		return "revivemii-youtube-us"
	case "0001000148435850":
		return "revivemii-youtube-eu"
	default:
		return ""
	}
}

func recipeForApp(app catalogApp) (wadpatch.Recipe, bool) {
	id := app.recipeID
	if id == "" {
		id = defaultRecipeID(classicTitleIDForApp(app), app.Slug)
	}
	if recipe, ok := wiiLinkRecipes[id]; ok {
		return recipe, true
	}
	// WiiWare and Virtual Console WAD games use the Wiimmfi WAD patch at
	// request time. Their title ID and version come from the catalog release;
	// no patched WAD or game contents are checked into the repository.
	// Version 0 is a real title version (453 catalog games); it is pinned by
	// the source WAD's TMD, so it needs one. Without a recipe these games
	// fell through to the SD-only ZIP job and skipped the destination choice.
	wadURL := strings.TrimSpace(app.URL.Zip)
	// They always need the WAD: Nintendo's servers never had tickets for paid
	// games. The version is only a note; the WAD's own is used.
	if isWiimmfiWADGame(app) && app.Shop.Version >= 0 && app.Shop.Version <= 0xffff && wadURL != "" {
		titleID := strings.ToLower(strings.TrimSpace(app.Shop.TitleId))
		if !channelpkg.TitlePattern.MatchString(titleID) {
			return wadpatch.Recipe{}, false
		}
		return wadpatch.Recipe{
			ID:        "wiimmfi-wad-game-" + titleID,
			TitleID:   titleID,
			Version:   uint16(app.Shop.Version),
			BuildKind: "wiimmfi-wad-game",
			WADURL:    wadURL,
		}, true
	}
	return wadpatch.Recipe{}, false
}

func isWiimmfiWADGame(app catalogApp) bool {
	if !app.Licensed {
		return false
	}
	if strings.HasSuffix(strings.ToLower(strings.TrimSpace(app.URL.Zip)), ".zip") {
		return false
	}
	return app.Category == "WiiWare" || app.Category == "Virtual Console"
}

// recipeVersionMatches reports whether a stored package is the recipe's
// release: the same version, or built from the very WAD the catalog names.
func recipeVersionMatches(m channelpkg.Manifest, recipe wadpatch.Recipe) bool {
	return m.Version == recipe.Version || recipe.WADURL != "" && m.Source == recipe.WADURL
}

func recipeManifestMatchesTitle(manifest channelpkg.Manifest, titleID string) bool {
	if manifest.Kind != "channel" || manifest.SDApp != "" || manifest.Recipe == "" {
		return false
	}
	recipe, ok := wiiLinkRecipes[manifest.Recipe]
	if ok {
		return strings.EqualFold(recipe.TitleID, titleID)
	}
	return strings.EqualFold(manifest.TitleID, titleID) &&
		manifest.Recipe == "wiimmfi-wad-game-"+strings.ToLower(titleID)
}

func recipeForCountry(app catalogApp, country string) string {
	tid := strings.ToLower(classicTitleIDForApp(app))
	country = strings.ToUpper(strings.TrimSpace(country))
	switch tid {
	case "0001000148435845", "0001000148435850":
		return youtubeRecipeForCountry(country)
	}
	if strings.EqualFold(app.Slug, "youtube") {
		return youtubeRecipeForCountry(country)
	}
	switch tid {
	case "000100014843494a":
		switch country {
		case "JP":
			return "wiilink-wii-room-japan"
		case "ES":
			return "wiilink-wii-room-spanish"
		case "FR":
			return "wiilink-wii-room-french"
		case "DE":
			return "wiilink-wii-room-german"
		case "IT":
			return "wiilink-wii-room-italian"
		case "NL":
			return "wiilink-wii-room-dutch"
		case "BR", "PT":
			return "wiilink-wii-room-portuguese"
		case "RU":
			return "wiilink-wii-room-russian"
		default:
			return "wiilink-wii-room-english"
		}
	case "000100014843444a":
		if country == "JP" {
			return "wiilink-digicam-japan"
		}
		return "wiilink-digicam-english"
	case "000100014843484a":
		switch {
		case strings.Contains(strings.ToLower(app.Slug), "domino"):
			return "wiilink-dominos"
		case strings.Contains(strings.ToLower(app.Slug), "just-eat"), strings.Contains(strings.ToLower(app.Slug), "justeat"):
			return "wiilink-just-eat"
		case country == "JP":
			return "wiilink-demae-japan"
		default:
			return "wiilink-demae-english"
		}
	default:
		return defaultRecipeID(tid, app.Slug)
	}
}

func youtubeRecipeForCountry(country string) string {
	if regionGroupForCountry(country) == "EU" {
		return "revivemii-youtube-eu"
	}
	return "revivemii-youtube-us"
}
