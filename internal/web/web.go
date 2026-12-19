// Package web serves the page with the reports.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"time"

	"github.com/Miklakapi/weblogin"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/report"
	"github.com/Miklakapi/yore/internal/store"
)

// No request needs more.
const maxBody = 1 << 16

// The page is opened about once a month.
var lifetimes = weblogin.Lifetimes{Idle: 45 * 24 * time.Hour}

//go:embed static
var static embed.FS

// New serves the files of the page to everybody, the data needs a login.
func New(cfg config.Config, db store.Store, reporter report.Reporter) (http.Handler, error) {
	sessions, err := weblogin.NewSQLite(db.DB())
	if err != nil {
		return nil, err
	}
	a := accounts{db}
	login, err := weblogin.NewWeb("yore", weblogin.New(sessions, a, lifetimes), cfg.Login)
	if err != nil {
		return nil, err
	}

	// The directory is embedded, so it cannot be missing.
	files, _ := fs.Sub(static, "static")

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(files))
	login.Routes(mux)
	login.SetUpRoutes(mux, a)

	require := func(next http.HandlerFunc) http.HandlerFunc {
		return login.Require(func(w http.ResponseWriter, r *http.Request, _ weblogin.Session) { next(w, r) })
	}
	rs := reports{store: db, reporter: reporter}
	mux.HandleFunc("GET /api/years/{year}", require(rs.year))
	mux.HandleFunc("GET /api/reports/{month}", require(rs.month))
	mux.HandleFunc("POST /api/reports/{month}", require(rs.regenerate))

	// Other pages cannot make the browser post here.
	return secure(http.NewCrossOriginProtection().Handler(mux)), nil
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
