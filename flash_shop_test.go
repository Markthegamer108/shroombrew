package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A Flash title is a whole channel: it can go to Wii System Memory without an
// SD Card, unlike homebrew, whose files live on the card.
func TestFlashTitleMayGoToSystemMemory(t *testing.T) {
	for _, tc := range []struct {
		app  catalogApp
		nand bool
	}{{catalogApp{Name: "Movie", Flash: true}, true}, {catalogApp{Name: "App"}, false}, {catalogApp{Name: "Game", Licensed: true}, true}} {
		w := httptest.NewRecorder()
		writeDestinationChoice(w, httptest.NewRequest("GET", "/", nil), tc.app, "0001000153465848", 1)
		if got := strings.Contains(w.Body.String(), "destination=nand"); got != tc.nand {
			t.Errorf("%s: Wii System Memory offered %v, want %v", tc.app.Name, got, tc.nand)
		}
	}
	if got := classicTitleFor(catalogApp{Slug: "movie", Name: "Movie", Category: "Flash", Flash: true, Added: time.Now().Unix()}); got.Console != "Flash" || got.Points != "0" {
		t.Errorf("shop shows %q for %s Wii Points", got.Console, got.Points)
	}
}
