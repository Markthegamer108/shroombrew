package main

// The weekly update: every Friday at 17:00 UTC the titles that joined the shop
// in the seven days before are listed together, as the first line of Important
// Info on the console and, through /api/new-this-week.json, by the Discord bot
// (shroomba/). A week without new titles has three picks from the catalogue
// for the bot instead; the console then shows no line.

import (
	"encoding/json"
	"hash/fnv"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

const weeklyHour = 17

// weeklyUpdate is the running shop's weeklyNews, set once at the start.
var weeklyUpdate func(time.Time) (newsItem, bool)

// weeklyFriday is the last update time at or before now.
func weeklyFriday(now time.Time) time.Time {
	now = now.UTC()
	t := time.Date(now.Year(), now.Month(), now.Day(), weeklyHour, 0, 0, 0, time.UTC)
	t = t.AddDate(0, 0, -int((now.Weekday()-time.Friday+7)%7))
	if t.After(now) {
		t = t.AddDate(0, 0, -7)
	}
	return t
}

// weeklyTitles are the titles added in the week before friday, by name.
func (s *storefront) weeklyTitles(friday time.Time) []catalogApp {
	from, to := friday.AddDate(0, 0, -7).Unix(), friday.Unix()
	list := []catalogApp{}
	for _, app := range s.apps {
		if app.Added > from && app.Added <= to && !(app.Category == "Channels" && !shopChannels[app.Slug]) {
			list = append(list, app)
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return strings.ToLower(list[i].fullName()) < strings.ToLower(list[j].fullName()) })
	return list
}

// weeklyPicks are three titles for a week without new ones: the same three all
// week, others the next.
func (s *storefront) weeklyPicks(friday time.Time) []catalogApp {
	week := strconv.FormatInt(friday.Unix(), 10)
	order := func(app catalogApp) uint64 {
		h := fnv.New64a()
		h.Write([]byte(week + app.Slug))
		return h.Sum64()
	}
	var picks []catalogApp
	for _, section := range []string{"Virtual Console", "WiiWare", "games"} {
		var best *catalogApp
		for i := range s.apps {
			app := &s.apps[i]
			if app.Category == section && (best == nil || order(*app) < order(*best)) && s.canPrepare(*app) {
				if _, ok := s.shopIconFor(*app); ok {
					best = app
				}
			}
		}
		if best != nil {
			picks = append(picks, *best)
		}
	}
	return picks
}

type weeklyTitle struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Icon     string `json:"icon"`
}

func (s *storefront) weeklyJSON(w http.ResponseWriter, r *http.Request) {
	friday := weeklyFriday(time.Now())
	if week, err := time.Parse("2006-01-02", r.URL.Query().Get("week")); err == nil {
		// An earlier week; the bot shows old posts in other languages with it.
		if t := weeklyFriday(week.Add(weeklyHour * time.Hour)); t.Before(friday) {
			friday = t
		}
	}
	apps, fresh := s.weeklyTitles(friday), true
	if len(apps) == 0 {
		apps, fresh = s.weeklyPicks(friday), false
	}
	list := []weeklyTitle{}
	for _, app := range apps {
		list = append(list, weeklyTitle{app.fullName(), app.Category, "https://shop." + publicSite() + "/icons/" + app.Slug + ".png"})
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	json.NewEncoder(w).Encode(map[string]any{"friday": friday.Format(time.RFC3339), "new": fresh, "titles": list})
}

var weeklyHeading = map[string]string{
	"en": "New this week", "de": "Neu in dieser Woche", "fr": "Nouveautés de la semaine", "es": "Novedades de la semana",
	"it": "Novità della settimana", "pt": "Novidades da semana", "nl": "Nieuw deze week", "ja": "今週の新着",
	"ko": "이번 주 신규 타이틀", "zh-cn": "本周上新", "zh-tw": "本週新上架",
}

// weeklyNews is the Important Info line for this week's new titles.
func (s *storefront) weeklyNews(now time.Time) (newsItem, bool) {
	friday := weeklyFriday(now)
	apps := s.weeklyTitles(friday)
	if len(apps) == 0 {
		return newsItem{}, false
	}
	names := []string{}
	for _, app := range apps {
		if len(names) == 20 { // the letter on W_02 is for reading, not a catalogue
			names = append(names, "...")
			break
		}
		names = append(names, app.fullName())
	}
	return newsItem{Date: friday.Format("2006-01-02"), Title: newsText{byLang: weeklyHeading}, Body: newsText{plain: strings.Join(names, "\n")}}, true
}
