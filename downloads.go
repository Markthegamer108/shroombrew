package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Every download started from the shop is logged; Popular Titles sorts by
// these counts. Only the day is kept: an exact time could be matched to the web
// server's log, and the privacy notice says the counts cannot be linked to anyone.

func initDownloadLog() error {
	_, err := pool.Exec(context.Background(), `
	 CREATE TABLE IF NOT EXISTS shroombrew_downloads (
	  slug text NOT NULL, kind text NOT NULL, at timestamptz NOT NULL DEFAULT date_trunc('day', now()));
	 ALTER TABLE shroombrew_downloads ALTER COLUMN at SET DEFAULT date_trunc('day', now());
	 UPDATE shroombrew_downloads SET at = date_trunc('day', at) WHERE at <> date_trunc('day', at);
	 CREATE INDEX IF NOT EXISTS shroombrew_downloads_slug ON shroombrew_downloads(slug);`)
	return err
}

// logDownload records one download of slug. kind is how it was delivered:
// "pc" (WAD/ZIP file), "channel" (native install) or "sd" (SD installer).
func logDownload(ctx context.Context, slug, kind string) {
	if _, err := pool.Exec(ctx, `INSERT INTO shroombrew_downloads(slug, kind) VALUES($1, $2)`, slug, kind); err != nil {
		log.Printf("download log %s: %v", slug, err)
	}
	popular.mu.Lock()
	popular.at = time.Time{}
	popular.mu.Unlock()
}

var popular struct {
	mu   sync.Mutex
	at   time.Time
	body []byte
}

// popularScript serves the counts as `var shroomPopular={slug:count,...}` for
// the catalog page. It is rebuilt at most once a minute.
func popularScript(w http.ResponseWriter, r *http.Request) {
	popular.mu.Lock()
	defer popular.mu.Unlock()
	if popular.body == nil || time.Since(popular.at) > time.Minute {
		counts := map[string]int{}
		rows, err := pool.Query(r.Context(), `SELECT slug, count(*) FROM shroombrew_downloads GROUP BY slug`)
		if err == nil {
			for rows.Next() {
				var slug string
				var n int
				if rows.Scan(&slug, &n) == nil {
					counts[slug] = n
				}
			}
			rows.Close()
		} else {
			log.Printf("popular titles: %v", err)
		}
		data, _ := json.Marshal(counts)
		popular.body = append(append([]byte("var shroomPopular="), data...), ';', '\n')
		popular.at = time.Now()
	}
	jsReply(w, r, popular.body)
}

// titleDownloaded takes a console's report that a download is complete
// (native-download.js) and marks the title in this wallet's purchases, which
// is what Titles You've Downloaded lists.
func (s *storefront) titleDownloaded(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	c, err := r.Cookie("shroombrew_wallet")
	if err != nil || !validWalletID(c.Value) || r.ParseForm() != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	app, ok := s.appForRelease(strings.ToUpper(r.PostForm.Get("title")))
	if !ok {
		http.NotFound(w, r)
		return
	}
	if _, err := pool.Exec(r.Context(), `UPDATE shroombrew_purchases SET delivered_at=now() WHERE wallet=$1 AND slug=$2`, c.Value, app.Slug); err != nil {
		log.Printf("downloaded %s: %v", app.Slug, err)
		http.Error(w, "Not saved", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
