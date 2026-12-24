package main

// Important Info on the shop's start page (W_01) lists the same updates as the
// box on shroombrew.org: the newest ones from the website's news.json, each
// with the golden NEW badge for its first week, then the usual welcome lines.
// W_02 shows the one picked. The list is fetched from the website every ten
// minutes, so editing news.json there is enough; until a fetch works, the copy
// in site/community is used.

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	newsFile  = "./site/community/news.json"
	newsEvery = 10 * time.Minute
	newsWeek  = 7 * 24 * time.Hour
)

// newsText is either one string or one per language: {"en": "...", "de": "..."}.
type newsText struct {
	plain  string
	byLang map[string]string
}

func (t *newsText) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, &t.plain); err == nil {
		return nil
	}
	return json.Unmarshal(b, &t.byLang)
}

func (t newsText) in(lang string) string {
	if s := t.byLang[lang]; s != "" {
		return s
	}
	if s := t.byLang["en"]; s != "" {
		return s
	}
	return t.plain
}

type newsItem struct {
	Date  string   `json:"date"`
	Title newsText `json:"title"`
	Body  newsText `json:"body"`
	Link  string   `json:"link"`
}

// isNew is true for the first week after the update's date.
func (n newsItem) isNew(now time.Time) bool {
	d, err := time.Parse("2006-01-02", n.Date)
	if err != nil {
		return false
	}
	age := now.Sub(d)
	return age > -24*time.Hour && age < newsWeek
}

var (
	newsMu      sync.Mutex
	newsList    []newsItem
	newsChecked time.Time
	newsBusy    bool
	newsClient  = &http.Client{Timeout: 10 * time.Second}
)

// currentNews returns the newest list there is and refreshes a stale one in
// the background, so no page waits for the website.
func currentNews() []newsItem {
	list := websiteNews()
	if weeklyUpdate != nil {
		if item, ok := weeklyUpdate(time.Now()); ok {
			return append([]newsItem{item}, list...)
		}
	}
	return list
}

func websiteNews() []newsItem {
	newsMu.Lock()
	defer newsMu.Unlock()
	if newsList == nil {
		newsList = readNewsFile()
	}
	if time.Since(newsChecked) > newsEvery && !newsBusy {
		newsBusy = true
		go refreshNews()
	}
	return newsList
}

func refreshNews() {
	list, err := fetchNews()
	if err != nil {
		fmt.Printf("news: %v\n", err)
	}
	newsMu.Lock()
	defer newsMu.Unlock()
	newsBusy = false
	// Also after a failure, so a website that is down is not asked on every page.
	newsChecked = time.Now()
	if err == nil && len(list) > 0 {
		newsList = list
	}
}

func fetchNews() ([]newsItem, error) {
	resp, err := newsClient.Get("https://" + publicSite() + "/news.json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("news.json: HTTP %d", resp.StatusCode)
	}
	var list []newsItem
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256<<10)).Decode(&list); err != nil {
		return nil, fmt.Errorf("news.json: %v", err)
	}
	return list, nil
}

func readNewsFile() []newsItem {
	list := []newsItem{}
	if b, err := os.ReadFile(newsFile); err == nil {
		_ = json.Unmarshal(b, &list)
	}
	return list
}

// importantInfoLines are W_01's four lines: updates first, then the welcome
// lines. W_01 puts them in with document.write, so they are HTML here; the
// page swaps its own [NEW] marker for the badge.
func importantInfoLines(lang string, welcome []string) []string {
	lines := []string{}
	now := time.Now()
	for _, item := range currentNews() {
		title := item.Title.in(lang)
		if title == "" || len(lines) == 4 {
			continue
		}
		line := html.EscapeString(title)
		if item.isNew(now) {
			line = "[NEW]" + line
		}
		lines = append(lines, line)
	}
	for _, line := range welcome {
		if len(lines) < 4 {
			lines = append(lines, html.EscapeString(line))
		}
	}
	return lines
}

// pickedNews is the update behind W_02.html?info=N, when line N is one.
func pickedNews(r *http.Request) (newsItem, bool) {
	n, err := strconv.Atoi(r.URL.Query().Get("info"))
	if err != nil || n < 1 || n > 4 {
		return newsItem{}, false
	}
	shown := 0
	for _, item := range currentNews() {
		if item.Title.in(langFor(r)) == "" {
			continue
		}
		shown++
		if shown == n {
			return item, true
		}
	}
	return newsItem{}, false
}

// newsHTML is an update as shown on W_02: title, date, text.
func newsHTML(item newsItem, lang string) string {
	esc := html.EscapeString
	return `<p class="blue"><b>` + esc(item.Title.in(lang)) + `</b></p><p class="small">` + esc(item.Date) + `</p><p>` + esc(item.Body.in(lang)) + `</p>`
}

// welcomeInfo are the lines after the updates in Important Info, with the text
// W_02 shows for each.
var welcomeInfo = []struct{ Title, Body string }{
	{"Welcome to Shroombrew!", "Shroombrew brings the Wii Shop Channel back: Virtual Console, WiiWare and Wii Channels, plus homebrew made by the Wii community.\n\nWii Points are free. Select the Wii Points box at the bottom of the screen to add some."},
	{"Browse homebrew for your Wii.", "Select Homebrew on the Shop's start page to browse games, utilities, emulators and more. Homebrew is saved to your SD Card, and you can also put it on the Wii Menu.\n\nHomebrew needs the patched IOS80 listed in the Shroombrew install process."},
	{"Homebrew for everyone.", "Every homebrew title in the Shop is free to download and comes from its authors' public releases."},
	{"Download apps as Wii Menu channels.", "After a homebrew download to the SD Card, the Shop asks whether to also put it on the Wii Menu, so you can start it like any other channel."},
}

func welcomeInfoTitles() []string {
	titles := make([]string, len(welcomeInfo))
	for i, line := range welcomeInfo {
		titles[i] = line.Title
	}
	return titles
}

// importantInfoText is what W_02 shows for Important Info line n (1-4), in
// the same order as importantInfoLines: the updates, then the welcome lines.
func importantInfoText(lang string, n int) (date, body string, ok bool) {
	if n < 1 || n > 4 {
		return "", "", false
	}
	shown := 0
	for _, item := range currentNews() {
		if item.Title.in(lang) == "" {
			continue
		}
		if shown++; shown == n {
			return item.Date, item.Body.in(lang), true
		}
		if shown == 4 {
			return "", "", false
		}
	}
	if i := n - shown - 1; i < len(welcomeInfo) {
		return "", welcomeInfo[i].Body, true
	}
	return "", "", false
}

var importantInfoPage = regexp.MustCompile(`^/oss/serv/W_02_([1-4])\.html$`)

var importantInfoTextDiv = regexp.MustCompile(`(?s)(<div id="text"[^>]*class="textImportantInfo"[^>]*>).*?(</div>)`)

// importantInfoFrame fills Nintendo's W_02_1 (the framed text under the
// headline on W_02) with line n's text. Paragraphs are split by blank lines,
// as in the original letter.
func importantInfoFrame(page, lang string, n int) string {
	date, body, ok := importantInfoText(lang, n)
	if !ok {
		body = ""
	}
	paragraphs := []string{}
	if date != "" {
		paragraphs = append(paragraphs, html.EscapeString(date))
	}
	for _, p := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n\n") {
		if p = strings.TrimSpace(p); p != "" {
			paragraphs = append(paragraphs, strings.ReplaceAll(html.EscapeString(p), "\n", "<br>"))
		}
	}
	text := strings.Join(paragraphs, "\n<br></br>\n")
	return importantInfoTextDiv.ReplaceAllStringFunc(page, func(div string) string {
		m := importantInfoTextDiv.FindStringSubmatch(div)
		return m[1] + text + m[2]
	})
}
