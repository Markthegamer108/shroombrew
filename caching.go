package main

import (
	"bytes"
	"crypto/sha1"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

// contentTag builds the strong ETag the shop sends for rewritten and
// generated bodies: the first eight bytes of the sha1 of the bytes, in the
// style the /oss/ static scripts already used.
func contentTag(body []byte) string {
	sum := sha1.Sum(body)
	return fmt.Sprintf("\"%x\"", sum[:8])
}

// buildStamp is when the running binary was placed on disk: embedded and
// generated content only changes when a new binary ships, so every response
// can carry one stable Last-Modified that turns over with a deploy.
// Cloudflare re-encodes compressible bodies itself and drops the origin
// ETag from those, so the date is the validator a browser can still use to
// answer a reload with 304.
var buildStamp = func() time.Time {
	if exe, err := os.Executable(); err == nil {
		if info, err := os.Stat(exe); err == nil {
			return info.ModTime()
		}
	}
	return time.Time{}
}()

// taggedContent serves body with a content tag so a repeat load that finds
// the tag unchanged answers 304 instead of the full body. Callers set
// Content-Type and Cache-Control first.
func taggedContent(w http.ResponseWriter, r *http.Request, name string, modtime time.Time, body []byte) {
	w.Header().Set("ETag", contentTag(body))
	http.ServeContent(w, r, name, modtime, bytes.NewReader(body))
}

// jsReply sends one of the generated shop scripts.
func jsReply(w http.ResponseWriter, r *http.Request, body []byte) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, must-revalidate")
	w.Header().Del("Pragma")
	taggedContent(w, r, r.URL.Path, buildStamp, body)
}

// embedFiles serves an embedded tree with per-file tags computed once: the
// files are baked into the binary, so a tag stays valid for the process life
// and revalidation answers 304 without re-reading the bytes.
type embedFiles struct {
	root fs.FS
	tags map[string]string
}

func newEmbedFiles(root fs.FS) *embedFiles {
	tags := map[string]string{}
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if b, err := fs.ReadFile(root, p); err == nil {
			tags[p] = contentTag(b)
		}
		return nil
	})
	if err != nil {
		log.Printf("embed tags: %v", err)
	}
	return &embedFiles{root: root, tags: tags}
}

func (f *embedFiles) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "" || strings.HasSuffix(p, "/") {
			p += "index.html"
		}
		st, err := fs.Stat(f.root, p)
		if err != nil || st.IsDir() {
			http.NotFound(w, r)
			return
		}
		if tag, ok := f.tags[p]; ok {
			w.Header().Set("ETag", tag)
		}
		file, err := f.root.Open(p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		rs, ok := file.(io.ReadSeeker)
		if !ok {
			b, err := io.ReadAll(file)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			rs = bytes.NewReader(b)
		}
		http.ServeContent(w, r, st.Name(), buildStamp, rs)
	})
}
