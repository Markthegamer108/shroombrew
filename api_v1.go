package main

// Shroombrew native-channel API v1.
//
// Serves the installable Shroombrew channel (native Wii app, not the Opera
// storefront) over plain HTTP. The Wii has no modern TLS stack, so nginx
// proxies /api/v1/ without the HTTPS redirect (see nginx snippet in deploy).
// Responses are small, Content-Length delimited, HTTP/1.0 friendly.
//
//	GET /api/v1/apps[?section=&q=&category=&sort=&page=&per=]
//	GET /api/v1/apps/<slug>
//	GET /api/v1/icon/<slug>.png   (local icon cache)
//	GET /api/v1/zip/<slug>.zip    (disk-cached OSC proxy)

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type apiApp struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Author      string   `json:"author"`
	Category    string   `json:"category"`
	Version     string   `json:"version"`
	Short       string   `json:"short"`
	TitleID     string   `json:"title_id"`
	Peripherals []string `json:"peripherals,omitempty"`
}

type apiDetail struct {
	apiApp
	Long string `json:"long"`
}

func sectionMatch(section, category string) bool {
	switch section {
	case "vc":
		return category == "emulators"
	case "ww":
		return category == "games"
	case "channels":
		return category != "games" && category != "emulators"
	default:
		return true
	}
}

func (s *storefront) apiApps(section, query, category, order string) []catalogApp {
	var out []catalogApp
	for _, a := range s.apps {
		if !sectionMatch(section, a.Category) {
			continue
		}
		if category != "" && a.Category != category {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(a.fullName()+" "+a.Author+" "+a.Description.Short), strings.ToLower(query)) {
			continue
		}
		out = append(out, a)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if order == "new" && out[i].ReleaseDate != out[j].ReleaseDate {
			return out[i].ReleaseDate > out[j].ReleaseDate
		}
		return strings.ToLower(out[i].fullName()) < strings.ToLower(out[j].fullName())
	})
	return out
}

// apiTitleID returns the 16-hex title ID in the lowercase form the native
// channel uses to build CCS URLs (/ccs/download/<titleid>/tmd).
func apiTitleID(a catalogApp) string {
	return strings.ToLower(classicTitleIDForApp(a))
}

func toAPIApp(a catalogApp) apiApp {
	short := a.Description.Short
	if len(short) > 300 {
		short = short[:300]
	}
	return apiApp{
		Slug: a.Slug, Name: a.fullName(), Author: a.Author, Category: a.Category,
		Version: a.Version, Short: short, TitleID: apiTitleID(a),
		Peripherals: a.Peripherals,
	}
}

func writeAPIJSON(w http.ResponseWriter, v interface{}) {
	b, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "encoding error", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(b)
}

// apiV1Handler serves /api/v1/* and delegates everything else to next.
func (s *storefront) apiV1Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/") {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", 405)
			return
		}
		p := r.URL.Path
		switch {
		case p == "/api/v1/apps":
			q := r.URL.Query()
			per, _ := strconv.Atoi(q.Get("per"))
			if per < 1 || per > 50 {
				per = 20
			}
			page, _ := strconv.Atoi(q.Get("page"))
			if page < 1 {
				page = 1
			}
			all := s.apiApps(q.Get("section"), strings.TrimSpace(q.Get("q")), q.Get("category"), q.Get("sort"))
			pages := (len(all) + per - 1) / per
			if pages == 0 {
				pages = 1
			}
			if page > pages {
				page = pages
			}
			start := (page - 1) * per
			end := start + per
			if end > len(all) {
				end = len(all)
			}
			list := make([]apiApp, 0, end-start)
			for _, a := range all[start:end] {
				list = append(list, toAPIApp(a))
			}
			writeAPIJSON(w, map[string]interface{}{
				"total": len(all), "page": page, "pages": pages, "per": per, "apps": list,
			})
			return
		case strings.HasPrefix(p, "/api/v1/apps/"):
			a, ok := s.bySlug[strings.TrimPrefix(p, "/api/v1/apps/")]
			if !ok || !safeSlug.MatchString(a.Slug) {
				http.NotFound(w, r)
				return
			}
			d := apiDetail{apiApp: toAPIApp(a), Long: a.Description.Long}
			if len(d.Long) > 1500 {
				d.Long = d.Long[:1500]
			}
			writeAPIJSON(w, d)
			return
		case strings.HasPrefix(p, "/api/v1/icon/"):
			slug := strings.TrimSuffix(strings.TrimPrefix(p, "/api/v1/icon/"), ".png")
			if _, ok := s.bySlug[slug]; !ok || !safeSlug.MatchString(slug) {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "public, max-age=86400")
			http.ServeFile(w, r, filepath.Join(s.iconsRoot, slug+".png"))
			return
		case strings.HasPrefix(p, "/api/v1/zip/"):
			slug := strings.TrimSuffix(strings.TrimPrefix(p, "/api/v1/zip/"), ".zip")
			a, ok := s.bySlug[slug]
			if !ok || !safeSlug.MatchString(slug) {
				http.NotFound(w, r)
				return
			}
			s.serveAPIZip(w, r, a)
			return
		}
		http.NotFound(w, r)
	})
}

// serveAPIZip streams the app ZIP, caching OSC downloads on local disk so the
// Wii fetches bytes directly from us over plain HTTP (no redirects).
func (s *storefront) serveAPIZip(w http.ResponseWriter, r *http.Request, a catalogApp) {
	u, err := approvedPackageURL(a.URL.Zip)
	if err != nil {
		http.Error(w, "Download unavailable", 503)
		return
	}
	cache := filepath.Join("./zips", a.Slug+".zip")
	if fi, err := os.Stat(cache); err == nil && fi.Size() > 0 {
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		http.ServeFile(w, r, cache)
		return
	}
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Get(u.String())
	if err != nil || resp.StatusCode != 200 {
		if resp != nil {
			resp.Body.Close()
		}
		http.Error(w, "Download unavailable", 503)
		return
	}
	defer resp.Body.Close()
	if resp.ContentLength > 128<<20 {
		http.Error(w, "File too large", 503)
		return
	}
	_ = os.MkdirAll("./zips", 0755)
	tmp, err := os.CreateTemp("./zips", a.Slug+"-*.part")
	if err != nil {
		http.Error(w, "Cache unavailable", 503)
		return
	}
	n, err := io.Copy(tmp, io.LimitReader(resp.Body, 128<<20))
	tmp.Close()
	if err != nil || n == 0 {
		os.Remove(tmp.Name())
		http.Error(w, "Download failed", 502)
		return
	}
	_ = os.Rename(tmp.Name(), cache)
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, cache)
}
