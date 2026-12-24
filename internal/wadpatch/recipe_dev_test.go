package wadpatch

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"os"
	"testing"
	"time"
)

func TestDevLiveForecastRecipe(t *testing.T) {
	if os.Getenv("SHROOMBREW_TEST_NUS") != "1" {
		t.Skip("set SHROOMBREW_TEST_NUS=1 to fetch the approved NUS/WiiLink fixtures")
	}
	recipe := Recipe{
		ID:            "dev-forecast-us",
		TitleID:       "0001000248414645",
		Version:       7,
		PatcherFolder: "forecast",
		Patches: []ContentPatch{
			{ContentIndex: 1, Name: "Forecast_1"},
			{ContentIndex: 5, Name: "Forecast_5"},
		},
	}
	title, err := Build(context.Background(), &http.Client{Timeout: 45 * time.Second}, recipe)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []struct {
		index uint16
		size  uint64
		sha1  string
	}{
		{1, 1926048, "68539a04de5db5dbb4e293245fac71ecf2c0eecf"},
		{5, 14688, "7473a9836e6fcb8135d8d97dab3cf2745a883f6c"},
	} {
		plain, err := title.ContentPlain(int(expected.index))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha1.Sum(plain)
		if uint64(len(plain)) != expected.size || hex.EncodeToString(sum[:]) != expected.sha1 {
			t.Fatalf("Forecast content %d len=%d sha1=%x", expected.index, len(plain), sum)
		}
	}
}

func TestDevLiveReviveMiiYouTubeRecipes(t *testing.T) {
	if os.Getenv("SHROOMBREW_TEST_NUS") != "1" {
		t.Skip("set SHROOMBREW_TEST_NUS=1 to fetch the approved NUS/ReviveMii fixtures")
	}
	us := Recipe{
		ID:          "dev-revivemii-youtube-us",
		TitleID:     "0001000148435845",
		Version:     1536,
		BuildKind:   "revivemii-youtube",
		TicketURL:   "https://patching.revivemii.xyz/tickets/0001000148435845.tik",
		ReplaceHost: "http://ytv2.nossl.revivemii.xyz",
	}
	region := uint16(3)
	eu := us
	eu.ID = "dev-revivemii-youtube-eu"
	eu.Region = &region
	eu.Fakesign = true

	client := &http.Client{Timeout: 45 * time.Second}
	for _, tc := range []struct {
		name        string
		recipe      Recipe
		region      uint16
		checkRegion bool
		reference   string
	}{
		{name: "USA", recipe: us, reference: "yt-revive-us.wad"},
		{name: "Europe", recipe: eu, region: region, checkRegion: true, reference: "yt-revive-eu.wad"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			title, err := Build(context.Background(), client, tc.recipe)
			if err != nil {
				t.Fatal(err)
			}
			if title.TMD.TitleIDHex() != us.TitleID || title.Ticket.TitleIDHex() != us.TitleID {
				t.Fatalf("built title/ticket IDs = %s/%s; want USA base ID %s",
					title.TMD.TitleIDHex(), title.Ticket.TitleIDHex(), us.TitleID)
			}
			if tc.checkRegion && title.TMD.Region != tc.region {
				t.Fatalf("TMD region = %d; want %d", title.TMD.Region, tc.region)
			}
			appPosition, err := contentPosition(title, 1)
			if err != nil {
				t.Fatal(err)
			}
			gotApp, err := title.ContentPlain(appPosition)
			if err != nil {
				t.Fatal(err)
			}
			reference, err := LoadWAD(readFixture(t, "/tmp/opencode/patchers/"+tc.reference))
			if err != nil {
				t.Fatal(err)
			}
			referenceApp, err := reference.ContentPlain(mustContentPosition(t, reference, 1))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(gotApp, referenceApp) {
				t.Fatal("live WiiWare-patched YouTube app content differs from its reference")
			}
			archivePosition, err := contentPosition(title, 2)
			if err != nil {
				t.Fatal(err)
			}
			archiveData, err := title.ContentPlain(archivePosition)
			if err != nil {
				t.Fatal(err)
			}
			archive, err := LoadU8(archiveData)
			if err != nil {
				t.Fatal(err)
			}
			pcf, err := archive.OpenFile("config/common.pcf")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(pcf.Data, []byte("relax=2")) || bytes.Contains(pcf.Data, []byte("dummy=1")) {
				t.Fatal("live YouTube config did not receive the ReviveMii setting")
			}
			swf, err := archive.OpenFile("trusted/wii_shim.swf")
			if err != nil {
				t.Fatal(err)
			}
			body, err := inflateSWFBody(swf.Data)
			if err != nil {
				t.Fatal(err)
			}
			if got := bytes.Count(body, []byte(tc.recipe.ReplaceHost)); got != 2 {
				t.Fatalf("patched SWF contains %d ReviveMii URLs; want 2", got)
			}
		})
	}
}

func mustContentPosition(t *testing.T, title *Title, index uint16) int {
	t.Helper()
	position, err := contentPosition(title, index)
	if err != nil {
		t.Fatal(err)
	}
	return position
}
