package web

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Miklakapi/yore/internal/config"
	"github.com/Miklakapi/yore/internal/report"
	"github.com/Miklakapi/yore/internal/store"
)

func serve(t *testing.T, attempts int) http.Handler {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "yore.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	handler, err := New(config.Config{LoginAttempts: attempts, BlockFor: time.Hour}, db, report.Reporter{Archive: db})
	if err != nil {
		t.Fatal(err)
	}
	return handler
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
	handler := serve(t, 5)

	expect(t, "without a session", request(handler, "GET", "/api/session", ""), http.StatusUnauthorized)
	expect(t, "a short password", request(handler, "POST", "/api/account", `{"password":"short"}`), http.StatusBadRequest)
	cookies := expect(t, "set up", request(handler, "POST", "/api/account", password), http.StatusNoContent)
	expect(t, "a second set up", request(handler, "POST", "/api/account", password), http.StatusConflict)
	expect(t, "with a session", request(handler, "GET", "/api/session", "", cookies...), http.StatusNoContent)
	expect(t, "log in", request(handler, "POST", "/api/login", password), http.StatusNoContent)
}

func TestLoggingOutEndsTheRefreshToken(t *testing.T) {
	handler := serve(t, 5)
	cookies := expect(t, "set up", request(handler, "POST", "/api/account", password), http.StatusNoContent)

	fresh := expect(t, "refresh", request(handler, "POST", "/api/refresh", "", cookies...), http.StatusNoContent)
	expect(t, "a used token", request(handler, "POST", "/api/refresh", "", cookies...), http.StatusUnauthorized)
	expect(t, "log out", request(handler, "POST", "/api/logout", "", fresh...), http.StatusNoContent)
	expect(t, "after logging out", request(handler, "POST", "/api/refresh", "", fresh...), http.StatusUnauthorized)
}

func TestGuessingIsBlocked(t *testing.T) {
	handler := serve(t, 1)
	request(handler, "POST", "/api/account", password)

	request(handler, "POST", "/api/login", `{"password":"wrong"}`)

	expect(t, "after a wrong password", request(handler, "POST", "/api/login", password), http.StatusTooManyRequests)
}
