// Package webui serves the localhost cluster dashboard, SQL workbench, and dataset injector.
package webui

import (
	"bytes"
	"embed"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:assets
var assetsFS embed.FS

// PageData provides server-side template variables for assets/index.html.
type PageData struct {
	Title, Env, Version, StatsURL, DirectStatsURL string
	Port                                          int
	Targets                                       []TargetInfo
	HasAdmin, HasCatalog, HasOps                  bool
}

func hasAsset(sub fs.FS, name string) bool { _, err := fs.Stat(sub, name); return err == nil }

func (s *Server) staticHandler(root fs.FS) http.Handler {
	sub, err := fs.Sub(root, "assets")
	if err != nil {
		sub = root
	}
	fileSrv := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		clean := path.Clean("/" + r.URL.Path)
		for _, seg := range strings.Split(clean, "/") {
			if strings.HasPrefix(seg, ".") {
				http.NotFound(w, r)
				return
			}
		}
		if clean == "/" || clean == "/index.html" {
			s.renderIndex(w, root, sub)
			return
		}
		switch clean {
		case "/admin.css", "/catalog.css", "/ops.css":
			if !hasAsset(sub, clean[1:]) {
				w.Header().Set("Content-Type", "text/css; charset=utf-8")
				return
			}
		case "/admin.js", "/catalog.js", "/ops.js":
			if !hasAsset(sub, clean[1:]) {
				w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
				return
			}
		}
		fileSrv.ServeHTTP(w, r)
	})
}

func (s *Server) renderIndex(w http.ResponseWriter, root, sub fs.FS) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if !hasAsset(sub, "index.html") {
		_, _ = w.Write([]byte("<!doctype html><title>mdb UI</title><p>Web UI assets pending.</p>"))
		return
	}
	tpl, err := template.ParseFS(root, "assets/*.html")
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	envName := s.cfg.Env
	if envName == "" {
		envName = s.profile.Env
	}
	pd := PageData{
		Title: "Multi-DB Cluster UI — " + envName, Env: envName, Version: s.cfg.Version,
		Port: s.cfg.Port, StatsURL: "/haproxy-stats", DirectStatsURL: s.directStatsURL(),
		Targets:    s.profile.targetInfos(),
		HasAdmin:   adminRouteRegistrar != nil || hasAsset(sub, "admin_panel.html"),
		HasCatalog: catalogRouteRegistrar != nil || hasAsset(sub, "catalog_panel.html"),
		HasOps:     opsRouteRegistrar != nil || hasAsset(sub, "ops_panel.html"),
	}
	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, "index.html", pd); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(buf.Bytes())
}
