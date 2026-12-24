package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// Codes are short, unambiguous and always match what the page accepts.
func TestPCCodes(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 500; i++ {
		c, err := newPCCode()
		if err != nil {
			t.Fatal(err)
		}
		if !pcCodeRe.MatchString(c) || strings.ContainsAny(c, "01IO") {
			t.Fatalf("bad code %q", c)
		}
		seen[c] = true
	}
	if len(seen) < 495 {
		t.Fatalf("only %d distinct codes in 500", len(seen))
	}
	for _, bad := range []string{"", "abc234", "ABC23", "ABC2345", "ABC0O1", "../../x"} {
		if pcCodeRe.MatchString(bad) {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestPCWADName(t *testing.T) {
	for in, want := range map[string]string{
		"Photo Channel 1.1":     "Photo_Channel_1.1.wad",
		"Kirby™ TV Channel":     "Kirby_TV_Channel.wad",
		`../"evil"\name`:        "evilname.wad",
		"":                      "title.wad",
		strings.Repeat("a", 99): strings.Repeat("a", 60) + ".wad",
	} {
		if got := pcWADName(in); got != want {
			t.Errorf("pcWADName(%q) = %q, want %q", in, got, want)
		}
	}
}

// Unknown or malformed codes never reach the database or a WAD.
func TestPCCodePageRejectsBadCodes(t *testing.T) {
	s := &storefront{}
	for _, path := range []string{"/d/ABC0O1", "/d/xyz", "/d/../../etc/passwd/wad", "/d/ABC234X/wad"} {
		rec := httptest.NewRecorder()
		s.pcCodePage(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 404 {
			t.Errorf("%s: status %d, want 404", path, rec.Code)
		}
		if strings.HasSuffix(path, "/wad") && rec.Header().Get("Content-Disposition") != "" {
			t.Errorf("%s: sent a file", path)
		}
	}
}
