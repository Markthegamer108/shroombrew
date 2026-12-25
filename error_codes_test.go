package main

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestErrorCodes(t *testing.T) {
	seen := map[string]bool{}
	for _, e := range errorCodes {
		if !regexp.MustCompile(`^SB-[1-9]\d\d$`).MatchString(e.Code) || seen[e.Code] || e.What == "" || e.Fix == "" {
			t.Errorf("bad or repeated entry %+v", e)
		}
		seen[e.Code] = true
	}
	for n, want := range map[int]string{209600: "SB-401", 204035: "SB-202", 204056: "SB-201", 52130: "SB-402", 209648: "SB-301", 209640: "SB-306", 205901: "SB-501", 205942: "SB-410", 209592: "SB-408", 123456: "SB-900"} {
		if got := codeForNumber(n); got != want {
			t.Errorf("%d is %s, want %s", n, got, want)
		}
	}
	// every code the server uses has an entry
	src, err := os.ReadFile("download_errors.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range append(regexp.MustCompile(`SB-\d{3}`).FindAllString(string(src), -1), codeForStatus(404), codeForStatus(403), codeForStatus(500)) {
		if !seen[c] {
			t.Errorf("%s has no entry in error_codes.json", c)
		}
	}
}

// The console's scripts carry the list as numbers: they must match the file.
func TestErrorCodeScripts(t *testing.T) {
	var rules []string
	for _, e := range errorCodes {
		for _, r := range strings.Fields(e.Nintendo) {
			lo, hi, ok := strings.Cut(r, "-")
			if !ok {
				hi = lo
			}
			n, _ := strconv.Atoi(e.Code[3:])
			rules = append(rules, strconv.Itoa(n), lo, hi)
		}
	}
	want := "function sbCode(n){var r=[" + strings.Join(rules, ",") + "]"
	for _, f := range []string{"wii-site/oss/oss/common/js/error.js", "shop/archive/native-download.js"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("%s is out of date: run tools/errorcodes.py", f)
		}
	}
}
