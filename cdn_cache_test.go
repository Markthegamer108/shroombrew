package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicSiteStaysFresh(t *testing.T) {
	for _, tc := range []struct{ host, cc, want string }{
		{"shop.shroombrew.org", "no-cache", "private, no-cache"},
		{"shop.shroombrew.org", "no-cache, must-revalidate", "private, no-cache, must-revalidate"},
		{"shop.shroombrew.org", "no-store, no-cache", "no-store, no-cache"},
		{"shop.shroombrew.org", "public, max-age=3600", "public, max-age=3600"},
		{"oss-auth.wiirw.bot.nu", "no-cache", "no-cache"},
	} {
		h := publicSiteFresh(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", tc.cc)
			_, _ = w.Write([]byte("x"))
		}))
		r := httptest.NewRequest("GET", "http://"+tc.host+"/oss/oss/common/js/oss.js", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if got := w.Header().Get("Cache-Control"); got != tc.want {
			t.Errorf("%s %q: got %q, want %q", tc.host, tc.cc, got, tc.want)
		}
	}
}
