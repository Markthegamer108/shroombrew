package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestShopManualEntryWorld(t *testing.T) {
	cases := []struct{ lang, country, region, want string }{
		{"en", "", "US", "manual/NOA/startup.html"},
		{"fr", "CA", "US", "manual/NOA/startup_fra.html"},
		{"de", "", "EU", "manual/NOE/startup_ger.html"},
		{"en", "DE", "EU", "manual/NOE/startup_noe.html"},
		{"en", "AU", "EU", "manual/NOE/startup_aus.html"},
		{"it", "", "EU", "manual/NOE/startup_ita.html"},
		{"ja", "", "JP", "manual/NCL/index/index_Frameset.html"},
		{"zh-tw", "", "US", "manual/NOA/startup.html"},
	}
	for _, c := range cases {
		if got := shopManualEntryWorld(c.lang, c.country, c.region); got != c.want {
			t.Errorf("%v: got %s", c, got)
		}
	}
	// Without the Korean archive installed, Korean falls back to the world guide.
	r := httptest.NewRequest("GET", "/manual?titleId=0001000248414241", nil)
	r.AddCookie(&http.Cookie{Name: "shroombrew_lang", Value: "ko"})
	if id, _ := shopManualEntry(r); id == "" {
		t.Fatal("no guide title")
	}
}

func TestManualTitleIDMustBeHex(t *testing.T) {
	for _, id := range []string{"../../../../etc/", "0001000248414241x", "000100024841424G", ""} {
		if validTitleID(id) {
			t.Errorf("%q accepted", id)
		}
		if _, ok := findManual(id, "en"); ok {
			t.Errorf("findManual(%q) found something", id)
		}
	}
	if !validTitleID("000100024841424b") || !validTitleID("0001000248414241") {
		t.Error("real title IDs rejected")
	}
}
