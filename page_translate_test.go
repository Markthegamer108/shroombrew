package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTranslatePages(t *testing.T) {
	h := translatePages(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("ETag", `"abc"`)
		w.Write([]byte(`<html><head><script>var a="Back <b>Back</b>";</script></head><body><a title="Back"> Back
</a><b>Titles You’ve Downloaded</b><i>For 1-2 players</i><u>Released Feb 5, 2010</u><p>1,300 Wii Points</p><p>Doom &amp; Back</p><p>Action, Puzzle</p><p>Action / Adventure</p></body></html>`))
	}))
	get := func(lang string) (string, http.Header) {
		r := httptest.NewRequest("GET", "/oss/serv/W_03.html", nil)
		r.AddCookie(&http.Cookie{Name: "shroombrew_lang", Value: lang})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Body.String(), w.Header()
	}
	de, head := get("de")
	for _, want := range []string{`var a="Back <b>Back</b>"`, `title="Back"`, "> Zurück\n<", "Heruntergeladene Titel", "Für 1-2 Spieler", "Erschienen: 05.02.2010", "1,300 Wii-Punkte", "Doom &amp; Back", "Action, Puzzle<", "Action, Abenteuer", `/shroombrew-lang.js?l=de&amp;v=`} {
		if !strings.Contains(de, want) {
			t.Errorf("missing %q in %s", want, de)
		}
	}
	if head.Get("ETag") != `"abc-l"` {
		t.Error("ETag", head.Get("ETag"))
	}
	if en, _ := get("en"); strings.Contains(en, "shroombrew-lang.js") || !strings.Contains(en, "> Back\n<") {
		t.Error("English page changed")
	}
	if len(pageDicts) != 10 {
		t.Error("languages", len(pageDicts))
	}
}
