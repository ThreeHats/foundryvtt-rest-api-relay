package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func findFile(paths ...string) string {
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func ServeStaticPage(paths ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := findFile(paths...)
		if p == "" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, p)
	}
}

func OpenAPIHandler(specPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(specPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		var spec map[string]any
		if err := json.Unmarshal(data, &spec); err != nil {
			http.Error(w, "Invalid spec", http.StatusInternalServerError)
			return
		}

		scheme := "http"
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			scheme = "https"
		}
		serverURL := scheme + "://" + r.Host

		if servers, ok := spec["servers"].([]any); ok && len(servers) > 0 {
			if s, ok := servers[0].(map[string]any); ok {
				s["url"] = serverURL
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=300")
		json.NewEncoder(w).Encode(spec)
	}
}

func AsyncAPIHandler(specPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(specPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		var spec map[string]any
		if err := json.Unmarshal(data, &spec); err != nil {
			http.Error(w, "Invalid spec", http.StatusInternalServerError)
			return
		}

		wsScheme := "ws"
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			wsScheme = "wss"
		}
		wsURL := wsScheme + "://" + r.Host + "/ws/api"

		if servers, ok := spec["servers"].(map[string]any); ok {
			if prod, ok := servers["production"].(map[string]any); ok {
				prod["url"] = wsURL
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=300")
		json.NewEncoder(w).Encode(spec)
	}
}

func APIDocsHandler(docsPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := os.ReadFile(docsPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		var docs map[string]any
		if err := json.Unmarshal(data, &docs); err != nil {
			http.Error(w, "Invalid docs", http.StatusInternalServerError)
			return
		}

		scheme := "http"
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			scheme = "https"
		}
		docs["baseUrl"] = scheme + "://" + r.Host

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=300")
		json.NewEncoder(w).Encode(docs)
	}
}

// DocsFileServer falls back from an exact file to path/index.html, which
// Docusaurus generates per route, then to the root index.html for SPA routing.
func DocsFileServer(docsDir string) http.HandlerFunc {
	fsys := http.Dir(docsDir)

	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/docs")
		if path == "" || path == "/" {
			http.ServeFile(w, r, filepath.Join(docsDir, "index.html"))
			return
		}

		if strings.HasSuffix(path, "/") {
			http.Redirect(w, r, strings.TrimSuffix(r.URL.Path, "/"), http.StatusMovedPermanently)
			return
		}

		if f, err := fsys.Open(path); err == nil {
			stat, _ := f.Stat()
			f.Close()
			if stat != nil && !stat.IsDir() {
				http.ServeFile(w, r, filepath.Join(docsDir, path))
				return
			}
		}

		indexPath := filepath.Join(path, "index.html")
		if f, err := fsys.Open(indexPath); err == nil {
			f.Close()
			http.ServeFile(w, r, filepath.Join(docsDir, indexPath))
			return
		}

		htmlPath := path + ".html"
		if f, err := fsys.Open(htmlPath); err == nil {
			f.Close()
			http.ServeFile(w, r, filepath.Join(docsDir, htmlPath))
			return
		}

		http.ServeFile(w, r, filepath.Join(docsDir, "index.html"))
	}
}
