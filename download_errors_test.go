package main

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/wadpatch"
)

func TestDownloadProblems(t *testing.T) {
	wrap := func(err error) error { return fmt.Errorf("download app package: %w", err) }
	for _, tc := range []struct {
		err  error
		code string
	}{
		{errStillPreparing, "SB-101"},
		{wrap(&wadpatch.SourceError{Err: errors.New("connection reset")}), "SB-102"},
		{wrap(context.DeadlineExceeded), "SB-102"},
		{wrap(&wadpatch.SourceError{Status: 503, Err: errors.New("busy")}), "SB-103"},
		{wrap(&wadpatch.SourceError{Status: 404, Err: errors.New("gone")}), "SB-104"},
		{errors.New("missing boot content"), "SB-105"},
		{wrap(&os.PathError{Op: "write", Path: "x", Err: syscall.EDQUOT}), "SB-106"},
	} {
		p := problemFor(tc.err)
		if p.Code != tc.code {
			t.Errorf("%v: %s, want %s", tc.err, p.Code, tc.code)
		}
		if archiveLiterals[p.Reason] == "" {
			t.Errorf("%s: reason has no translation key: %q", p.Code, p.Reason)
		}
	}
	w := httptest.NewRecorder()
	writeDownloadProblem(w, httptest.NewRequest("POST", "/wii-install/title/0001000154455354", nil), catalogApp{Name: "Demo"}, 0, problemFor(&wadpatch.SourceError{Status: 503, Err: errors.New("busy")}), nil)
	for _, want := range []string{`"ErrorCode":"SB-103"`, `"ErrorStatus":503`, "reported error {n}"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("error page is missing %s", want)
		}
	}
}
