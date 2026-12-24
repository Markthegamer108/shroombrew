package main

// The public website sits behind Cloudflare, which stores scripts and styles
// and tells browsers to keep them for four hours even when we answer
// "no-cache". After an update the website then ran old scripts while consoles,
// which reach the server directly, already had the new ones. Replies marked
// private are passed on untouched, so browsers check for updates again.

import (
	"net/http"
	"strings"
)

func publicSiteFresh(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if publicPreview(r) {
			_, err := r.Cookie(freshCookie)
			w = &freshWriter{ResponseWriter: w, forget: err != nil}
		}
		next.ServeHTTP(w, r)
	})
}

type freshWriter struct {
	http.ResponseWriter
	done   bool
	forget bool // this browser may still hold scripts from before the fix
}

// freshCookie marks a browser that was told to drop its stored copies.
const freshCookie = "shroomFresh"

func (f *freshWriter) WriteHeader(code int) {
	if !f.done {
		f.done = true
		cc := f.Header().Get("Cache-Control")
		if strings.Contains(cc, "no-cache") && !strings.Contains(cc, "no-store") && !strings.Contains(cc, "private") {
			f.Header().Set("Cache-Control", "private, "+cc)
		}
		if f.forget && code == http.StatusOK && strings.HasPrefix(f.Header().Get("Content-Type"), "text/html") {
			f.Header().Set("Clear-Site-Data", `"cache"`)
			http.SetCookie(f, &http.Cookie{Name: freshCookie, Value: "1", Path: "/", MaxAge: 365 * 24 * 3600, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
	}
	f.ResponseWriter.WriteHeader(code)
}

func (f *freshWriter) Write(b []byte) (int, error) {
	if !f.done {
		f.WriteHeader(http.StatusOK)
	}
	return f.ResponseWriter.Write(b)
}

// Flush keeps streamed downloads working through the wrapper.
func (f *freshWriter) Flush() {
	if fl, ok := f.ResponseWriter.(http.Flusher); ok {
		if !f.done {
			f.WriteHeader(http.StatusOK)
		}
		fl.Flush()
	}
}

func (f *freshWriter) Unwrap() http.ResponseWriter { return f.ResponseWriter }
