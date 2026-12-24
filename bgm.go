package main

// Special-day songs for the console (shop/wiifx-bgm.js and the channel's
// tools-src/channelfx/bgm.c). The channel can't play an mp3, so each song is
// turned once into mono 16-bit big-endian PCM at bgmRate and kept in
// bgm-cache, normalised to -17 LUFS (with the channel's sound volume, about
// as loud as the shop's own theme); /shroombrew-bgm hands out pieces of it as
// base64, which the page passes to the channel. Song time wraps around, so the
// channel can loop a song for as long as the session lasts.

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"time"
)

const (
	bgmRate     = 22050 // the channel's ring plays this (bgm_brsar.py RATE)
	bgmMaxChunk = bgmRate * 4
	bgmAlbum    = "album1119" // Nov 19: every remix in order (fx.js track())
)

var (
	bgmTrackRe  = regexp.MustCompile(`^(theme1[a-z]{1,16}|remix(0[1-9]|1[0-6])|album1119)$`)
	bgmSongDirs = []string{"site/snd", "reference-site/snd"}
	bgmCacheDir = "bgm-cache"
	bgmFFmpeg   = "ffmpeg"

	bgmMu      sync.Mutex
	bgmPending = map[string]chan struct{}{}
)

func bgmAlbumParts() []string {
	parts := make([]string, 16)
	for i := range parts {
		parts[i] = fmt.Sprintf("remix%02d", i+1)
	}
	return parts
}

// bgmSource finds a song's mp3 among the site's sounds.
func bgmSource(track string) (string, error) {
	for _, dir := range bgmSongDirs {
		p := filepath.Join(dir, track+".mp3")
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			return p, nil
		}
	}
	return "", os.ErrNotExist
}

// bgmConvert writes the song's PCM to the cache (the album joins its parts).
func bgmConvert(ctx context.Context, track, out string) error {
	tmp := out + ".tmp"
	defer os.Remove(tmp)
	if track == bgmAlbum {
		f, err := os.Create(tmp)
		if err != nil {
			return err
		}
		for _, part := range bgmAlbumParts() {
			p, err := bgmFile(ctx, part)
			if err != nil {
				f.Close()
				return err
			}
			src, err := os.Open(p)
			if err != nil {
				f.Close()
				return err
			}
			_, err = io.Copy(f, src)
			src.Close()
			if err != nil {
				f.Close()
				return err
			}
		}
		if err = f.Close(); err != nil {
			return err
		}
		return os.Rename(tmp, out)
	}
	src, err := bgmSource(track)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	// nice: the shop keeps answering while a song is converted
	cmd := exec.CommandContext(ctx, "nice", "-n", "19", bgmFFmpeg, "-nostdin", "-v", "error", "-y", "-i", src,
		"-af", "loudnorm=I=-17:TP=-1.5:LRA=11", "-ac", "1", "-ar", strconv.Itoa(bgmRate), "-f", "s16be", tmp)
	if msg, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg %s: %v: %s", track, err, msg)
	}
	return os.Rename(tmp, out)
}

// bgmFile is the cached PCM for a song, made the first time it is asked for
// (one conversion at a time per song).
func bgmFile(ctx context.Context, track string) (string, error) {
	if !bgmTrackRe.MatchString(track) {
		return "", os.ErrNotExist
	}
	out := filepath.Join(bgmCacheDir, track+".pcm")
	for {
		if st, err := os.Stat(out); err == nil && st.Size() >= 2 {
			return out, nil
		}
		bgmMu.Lock()
		wait, busy := bgmPending[track]
		if !busy {
			wait = make(chan struct{})
			bgmPending[track] = wait
		}
		bgmMu.Unlock()
		if busy {
			select {
			case <-wait:
				continue
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
		err := os.MkdirAll(bgmCacheDir, 0o755)
		if err == nil {
			// a request that gives up shouldn't throw away a nearly done conversion
			err = bgmConvert(context.WithoutCancel(ctx), track, out)
		}
		bgmMu.Lock()
		delete(bgmPending, track)
		close(wait)
		bgmMu.Unlock()
		if err != nil {
			return "", err
		}
	}
}

// bgmSlice reads n samples from sample s on, wrapping round the song's end.
func bgmSlice(path string, s, n int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	total := st.Size() / 2
	if total == 0 {
		return nil, io.ErrUnexpectedEOF
	}
	out := make([]byte, 0, n*2)
	pos := s % total
	for int64(len(out)) < n*2 {
		take := min(n-int64(len(out))/2, total-pos)
		buf := make([]byte, take*2)
		if _, err := f.ReadAt(buf, pos*2); err != nil {
			return nil, err
		}
		out = append(out, buf...)
		pos = 0
	}
	return out, nil
}

// serveBGM answers /shroombrew-bgm?t=track&r=rate&s=sample&n=count[&a=ring sample].
func serveBGM(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	track := q.Get("t")
	s, errS := strconv.ParseInt(q.Get("s"), 10, 64)
	n, errN := strconv.ParseInt(q.Get("n"), 10, 64)
	var a uint64
	var errA error
	hasA := q.Has("a")
	if hasA {
		a, errA = strconv.ParseUint(q.Get("a"), 10, 32)
	}
	if !bgmTrackRe.MatchString(track) || errS != nil || errN != nil || errA != nil || s < 0 || n < 1 || n > bgmMaxChunk || q.Get("r") != strconv.Itoa(bgmRate) {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	path, err := bgmFile(r.Context(), track)
	if err != nil {
		// A missing source is a deployment gap (the mp3 lives in site/snd or
		// reference-site/snd), not a client error: log it distinctly so the
		// console's retry loop is not mistaken for a hung server.
		log.Printf("bgm %s: song unavailable: %v", track, err)
		http.Error(w, "no such song", http.StatusNotFound)
		return
	}
	pcm, err := bgmSlice(path, s, n)
	if err != nil {
		log.Printf("bgm %s: %v", track, err)
		http.Error(w, "song unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=us-ascii")
	// The console's browser keeps its cache in memory; these pieces are used once.
	w.Header().Set("Cache-Control", "no-store")
	// a= is the ring's sample number for s: the answer is then the whole
	// "A|a|base64" command, so the page hands responseText to the channel
	// as is instead of building a second copy of a large string (its small
	// browser heap reports 209592 when large blocks pile up).
	if hasA {
		io.WriteString(w, "A|"+strconv.FormatUint(a, 10)+"|")
	}
	enc := base64.NewEncoder(base64.StdEncoding, w)
	enc.Write(pcm)
	enc.Close()
}

// warmBGM converts every special-day song in the background after a start,
// one after another at low priority, so a console never waits for ffmpeg.
func warmBGM() {
	go func() {
		tracks := []string{"theme1christmas", "theme1wiizer", "theme1attention", "theme1reversed", "theme1depressing",
			"theme1ss", "theme1sixyearold", "theme1discordant"}
		tracks = append(append(tracks, bgmAlbumParts()...), bgmAlbum)
		for _, t := range tracks {
			if _, err := bgmFile(context.Background(), t); err != nil && !os.IsNotExist(err) {
				log.Printf("bgm warm %s: %v", t, err)
			}
		}
	}()
}
