package httpapi

import (
	"io/fs"
	"net/http"
	"strings"
)

// staticHandler serves the built page. Unknown paths get index.html.
func staticHandler(files fs.FS) (http.Handler, error) {
	index, err := fs.ReadFile(files, "index.html")
	if err != nil {
		return nil, err
	}
	server := http.FileServer(http.FS(files))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		info, err := fs.Stat(files, path)
		isFile := err == nil && !info.IsDir() && path != "index.html"

		switch {
		case isFile && strings.HasPrefix(path, "assets/"):
			// The build puts a content hash into these names.
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		case strings.HasPrefix(path, "assets/"), strings.HasPrefix(path, "api/"):
			http.NotFound(w, r)
			return
		default:
			w.Header().Set("Cache-Control", "no-cache")
		}
		if strings.HasSuffix(path, ".webmanifest") {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		if isFile {
			server.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(index)
	}), nil
}
