package web

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Miklakapi/weblogin"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/report"
	"github.com/Miklakapi/yore/internal/store"
)

func serve(t *testing.T, attempts int) (http.Handler, store.Store) {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "yore.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	handler, err := New(config.Config{Login: weblogin.Config{LoginAttempts: attempts, BlockFor: time.Hour}}, db, report.Reporter{Archive: db})
	if err != nil {
		t.Fatal(err)
	}
	return handler, db
}

func request(handler http.Handler, method, path, body string, cookies ...*http.Cookie) *http.Response {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w.Result()
}

func expect(t *testing.T, what string, response *http.Response, status int) []*http.Cookie {
	t.Helper()
	if response.StatusCode != status {
		t.Errorf("%s: %d, want %d", what, response.StatusCode, status)
	}
	return response.Cookies()
}

const password = `{"password":"long enough"}`

func TestTheFirstVisitSetsThePassword(t *testing.T) {
	handler, _ := serve(t, 5)

	expect(t, "a short password", request(handler, "POST", "/api/account", `{"password":"short"}`), http.StatusBadRequest)
	expect(t, "set up", request(handler, "POST", "/api/account", password), http.StatusNoContent)
	expect(t, "a second set up", request(handler, "POST", "/api/account", password), http.StatusConflict)
	expect(t, "log in", request(handler, "POST", "/api/login", password), http.StatusNoContent)
}

func TestReportsNeedALoginWhichAPasswordResetEnds(t *testing.T) {
	handler, db := serve(t, 5)
	const reports = "/api/years/2026"

	expect(t, "without a session", request(handler, "GET", reports, ""), http.StatusUnauthorized)
	cookies := expect(t, "set up", request(handler, "POST", "/api/account", password), http.StatusNoContent)
	expect(t, "with a session", request(handler, "GET", reports, "", cookies...), http.StatusOK)

	if err := db.ResetPassword(); err != nil {
		t.Fatal(err)
	}
	expect(t, "after a reset", request(handler, "GET", reports, "", cookies...), http.StatusUnauthorized)
}

func TestGuessingIsBlocked(t *testing.T) {
	handler, _ := serve(t, 1)
	request(handler, "POST", "/api/account", password)

	request(handler, "POST", "/api/login", `{"password":"wrong"}`)

	expect(t, "after a wrong password", request(handler, "POST", "/api/login", password), http.StatusTooManyRequests)
}
