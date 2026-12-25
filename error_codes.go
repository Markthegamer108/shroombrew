package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// error_codes.json is the one list of Shroombrew's error codes: what each means,
// what helps, and which of Nintendo's numbers it stands for. The scripts on the
// console get theirs from it with tools/errorcodes.py; the website and Shroomba
// read the same file.
//
//go:embed error_codes.json
var errorCodesJSON []byte

type errorCode struct {
	Code     string `json:"code"`
	Nintendo string `json:"nintendo"` // numbers and ranges, separated by spaces
	What     string `json:"what"`
	Fix      string `json:"fix"`
}

var errorCodes = func() (l []errorCode) {
	if err := json.Unmarshal(errorCodesJSON, &l); err != nil {
		panic(err)
	}
	return l
}()

// codeForNumber is the code that stands for one of Nintendo's numbers. The first
// entry naming it wins, as on the console.
func codeForNumber(n int) string {
	for _, e := range errorCodes {
		for _, r := range strings.Fields(e.Nintendo) {
			lo, hi, ok := strings.Cut(r, "-")
			if !ok {
				hi = lo
			}
			a, _ := strconv.Atoi(lo)
			b, _ := strconv.Atoi(hi)
			if n >= a && n <= b {
				return e.Code
			}
		}
	}
	return "SB-900"
}

// codeForStatus is the code of an error page the server itself answers with.
func codeForStatus(status int) string {
	switch {
	case status == http.StatusNotFound, status == http.StatusGone:
		return "SB-404"
	case status == http.StatusForbidden:
		return "SB-409"
	}
	return "SB-405"
}
