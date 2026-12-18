// Package web serves the page with the reports.
package web

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/report"
	"github.com/Miklakapi/yore/internal/store"
)

// No request needs more.
const maxBody = 1 << 16

//go:embed static
var static embed.FS

// New serves the files of the page to everybody, the data needs a login.
func New(cfg config.Config, db store.Store, reporter report.Reporter) (http.Handler, error) {
	secret, err := db.Secret()
	if err != nil {
		return nil, err
	}
	proxies, err := cfg.Proxies()
	if err != nil {
		return nil, err
	}
	l := login{store: db, tokens: tokens{secret: secret, store: db}, guard: newGuard(cfg), proxies: proxies}

	// The directory is embedded, so it cannot be missing.
	files, _ := fs.Sub(static, "static")

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(files))
	mux.HandleFunc("GET /api/account", l.account)
	mux.HandleFunc("POST /api/account", l.setUp)
	mux.HandleFunc("POST /api/login", l.logIn)
	mux.HandleFunc("POST /api/refresh", l.refresh)
	mux.HandleFunc("POST /api/logout", l.logOut)
	mux.HandleFunc("GET /api/session", l.require(noContent))

	rs := reports{store: db, reporter: reporter}
	mux.HandleFunc("GET /api/years/{year}", l.require(rs.year))
	mux.HandleFunc("GET /api/reports/{month}", l.require(rs.month))
	mux.HandleFunc("POST /api/reports/{month}", l.require(rs.regenerate))

	// Other pages cannot make the browser post here.
	return secure(http.NewCrossOriginProtection().Handler(mux)), nil
}

func noContent(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

// The page loads nothing from elsewhere and is not meant to be framed.
func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}
