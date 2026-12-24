package main

import (
	"testing"
	"time"
)

func TestWeeklyFriday(t *testing.T) {
	for now, want := range map[string]string{
		"2026-12-25T16:59:00Z": "2026-12-18T17:00:00Z",
		"2026-12-25T17:00:00Z": "2026-12-25T17:00:00Z",
		"2026-12-26T00:00:00Z": "2026-12-25T17:00:00Z",
		"2026-12-31T23:00:00Z": "2026-12-25T17:00:00Z",
		"2027-01-01T18:00:00Z": "2027-01-01T17:00:00Z",
	} {
		n, _ := time.Parse(time.RFC3339, now)
		if got := weeklyFriday(n).Format(time.RFC3339); got != want {
			t.Errorf("%s: %s, want %s", now, got, want)
		}
	}
}

func TestWeeklyNews(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	friday := weeklyFriday(now)
	s := &storefront{apps: []catalogApp{
		{Name: "Zebra", Slug: "z", Category: "games", Added: friday.Add(-time.Hour).Unix()},
		{Name: "apple", Slug: "a", Category: "games", Added: friday.AddDate(0, 0, -6).Unix()},
		{Name: "Old", Slug: "o", Category: "games", Added: friday.AddDate(0, 0, -8).Unix()},
		{Name: "Next week", Slug: "n", Category: "games", Added: friday.Add(time.Hour).Unix()},
	}}
	item, ok := s.weeklyNews(now)
	if !ok || item.Body.in("de") != "apple\nZebra" || item.Title.in("de") != "Neu in dieser Woche" || item.Date != "2026-12-25" || !item.isNew(now) {
		t.Fatalf("%v %+v", ok, item)
	}
	if _, ok := s.weeklyNews(now.AddDate(0, 0, 14)); ok {
		t.Error("a week without new titles has no line")
	}
}

func TestFullName(t *testing.T) {
	for _, c := range [][3]string{{"The Legend of Zelda™:", "Ocarina of Time™", "The Legend of Zelda™: Ocarina of Time™"}, {"Tetris", "", "Tetris"}} {
		if got := (catalogApp{Name: c[0], Subtitle: c[1]}).fullName(); got != c[2] {
			t.Errorf("%q, want %q", got, c[2])
		}
	}
}
