package main

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Markthegamer108/wii-shroombrew-channel/internal/channelpkg"
)

// nativeContentHandler exposes only validated package contents, never tickets or arbitrary files.
// Recipe packages (titles that share a title ID across region/language
// releases) live under /ccs/download/recipe/<recipeID>/<titleID>/<file>.
// The system software a title needs is served from both places (system_software.go).
func nativeContentHandler(root string, next http.Handler) http.Handler {
	ios := newSystemIOSStore(root)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/ccs/download/") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method != "GET" && r.Method != "HEAD" {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", 405)
			return
		}
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/ccs/download/"), "/")
		if n := len(parts); n == 2 || (n == 4 && parts[0] == "recipe" && channelpkg.RecipePattern.MatchString(parts[1])) {
			if titleID := strings.ToLower(parts[n-2]); systemIOSPattern.MatchString(titleID) {
				ios.ServeHTTP(w, r, titleID, parts[n-1])
				return
			}
		}
		var m channelpkg.Manifest
		var dir, name string
		var err error
		switch {
		case len(parts) == 4 && parts[0] == "recipe":
			recipeID := parts[1]
			titleID := strings.ToLower(parts[2])
			name = parts[3]
			if !channelpkg.RecipePattern.MatchString(recipeID) || !channelpkg.Installable(titleID) {
				http.NotFound(w, r)
				return
			}
			m, err = channelpkg.LoadRecipe(root, recipeID)
			if err != nil || !strings.EqualFold(m.TitleID, titleID) || !m.Allows(name) {
				http.NotFound(w, r)
				return
			}
			dir, err = channelpkg.RecipeDir(root, recipeID)
			if err != nil {
				http.NotFound(w, r)
				return
			}
		case len(parts) == 2:
			titleID := strings.ToLower(parts[0])
			name = parts[1]
			m, err = channelpkg.Load(root, titleID)
			// A recipe package is only served through its recipe slot, so a
			// title-ID-only request can never cross console releases.
			if err != nil || m.Recipe != "" || !m.Allows(name) {
				http.NotFound(w, r)
				return
			}
			dir = filepath.Join(root, strings.ToLower(m.TitleID))
		default:
			http.NotFound(w, r)
			return
		}
		// Packages are stored with lower-case names. The console may ask for
		// "TMD" or an upper-case content ID, so fold the name after validating
		// it against the manifest.
		name = strings.ToLower(name)
		w.Header().Set("Content-Type", "application/octet-stream")
		if name == "tmd" {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		http.ServeFile(w, r, filepath.Join(dir, name))
	})
}
