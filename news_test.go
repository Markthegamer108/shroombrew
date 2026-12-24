package main

import (
	"encoding/json"
	"html"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func setNews(t *testing.T, raw string) {
	t.Helper()
	var list []newsItem
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		t.Fatal(err)
	}
	newsMu.Lock()
	newsList, newsChecked = list, time.Now() // no fetch from the website in tests
	newsMu.Unlock()
}

func TestImportantInfoLines(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	setNews(t, `[
		{"date": "`+today+`", "title": "Fish & <Chips>", "body": "x"},
		{"date": "2020-01-01", "title": {"en": "Old one", "de": "Altes"}, "body": "y"}
	]`)
	got := importantInfoLines("de", []string{"Welcome", "Second", "Third"})
	want := []string{"[NEW]Fish &amp; &lt;Chips&gt;", "Altes", "Welcome", "Second"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestPickedNews(t *testing.T) {
	setNews(t, `[{"date": "2026-12-04", "title": "First", "body": "One"}, {"date": "2026-12-03", "title": "Second", "body": "Two"}]`)
	item, ok := pickedNews(httptest.NewRequest("GET", "/oss/serv/W_02.html?info=2", nil))
	if !ok || item.Title.in("en") != "Second" {
		t.Fatalf("info=2 gave %+v, %v", item, ok)
	}
	// Line 3 is a welcome line, not an update; W_02 keeps its usual page.
	if _, ok := pickedNews(httptest.NewRequest("GET", "/oss/serv/W_02.html?info=3", nil)); ok {
		t.Fatal("info=3 should not be an update")
	}
	if out := newsHTML(item, "en"); !strings.Contains(out, "Second") || !strings.Contains(out, "2026-12-03") {
		t.Fatalf("newsHTML: %s", out)
	}
}

func TestNewsIsNewForAWeek(t *testing.T) {
	item := newsItem{Date: "2026-12-04"}
	at := func(s string) time.Time { d, _ := time.Parse("2006-01-02 15:04", s); return d }
	for when, want := range map[string]bool{"2026-12-04 09:00": true, "2026-12-10 23:59": true, "2026-12-11 00:01": false, "2026-12-02 12:00": false} {
		if got := item.isNew(at(when)); got != want {
			t.Errorf("isNew at %s = %v, want %v", when, got, want)
		}
	}
}

// W_02 is Nintendo's page; the frame under its headline is W_02_<n>.html,
// the original W_02_1 letter with line n's text in it.
func TestImportantInfoFrame(t *testing.T) {
	setNews(t, `[{"date": "2026-12-04", "title": "First", "body": "One <b>\n\nTwo"}, {"date": "2026-12-03", "title": "Second", "body": "Three"}]`)
	page := "<body onload=\"initPage();\">\r\n<div id=\"text\" style=\"overflow:hidden\" class=\"textImportantInfo\" >Dear Nintendo fans,\r\n<br></br>\r\nJanuary 30, 2019</div>\r\n</body>"
	got := importantInfoFrame(page, "en", 1)
	if strings.Contains(got, "Nintendo fans") || strings.Contains(got, "2019") {
		t.Fatalf("line 1 kept Nintendo's letter: %s", got)
	}
	if !strings.Contains(got, `class="textImportantInfo" >2026-12-04`+"\n<br></br>\nOne &lt;b&gt;\n<br></br>\nTwo</div>\r\n</body>") {
		t.Fatalf("line 1: %q", got)
	}
	// Lines 3 and 4 are the welcome lines that follow the two updates.
	if got := importantInfoFrame(page, "en", 3); !strings.Contains(got, ">"+html.EscapeString(strings.Split(welcomeInfo[0].Body, "\n\n")[0])) {
		t.Fatalf("line 3 should be the first welcome text: %s", got)
	}
	if got := importantInfoFrame(page, "en", 4); !strings.Contains(got, ">"+html.EscapeString(strings.Split(welcomeInfo[1].Body, "\n\n")[0])) {
		t.Fatalf("line 4 should be the second welcome text: %s", got)
	}
	if got := importantInfoLines("en", welcomeInfoTitles()); strings.Join(got, "|") != "First|Second|"+welcomeInfo[0].Title+"|"+welcomeInfo[1].Title {
		t.Fatalf("W_01's lines and W_02's texts disagree: %q", got)
	}
}
