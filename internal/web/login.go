package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/netip"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/Miklakapi/yore/internal/store"
)

const (
	minPassword = 8
	retryDelay  = time.Second
)

type login struct {
	store   store.Store
	tokens  tokens
	guard   *guard
	proxies []netip.Prefix
}

// account tells the page whether there is a password yet.
func (l login) account(w http.ResponseWriter, _ *http.Request) {
	hash, err := l.store.PasswordHash()
	if err != nil {
		fail(w, "account not read", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ready": len(hash) > 0})
}

// setUp works only while there is no password.
func (l login) setUp(w http.ResponseWriter, r *http.Request) {
	password, ok := givenPassword(w, r)
	if !ok {
		return
	}
	if len(password) < minPassword {
		http.Error(w, "the password needs at least 8 characters", http.StatusBadRequest)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		http.Error(w, "the password is too long", http.StatusBadRequest)
		return
	}
	if err != nil {
		fail(w, "password not set", err)
		return
	}

	switch err := l.store.SetUpPassword(hash); {
	case errors.Is(err, store.ErrPasswordSet):
		http.Error(w, err.Error(), http.StatusConflict)
	case err != nil:
		fail(w, "password not set", err)
	default:
		l.start(w, r, hash)
	}
}

func (l login) logIn(w http.ResponseWriter, r *http.Request) {
	password, ok := givenPassword(w, r)
	if !ok {
		return
	}
	hash, err := l.store.PasswordHash()
	if err != nil {
		fail(w, "not logged in", err)
		return
	}

	address := clientAddress(r, l.proxies)
	ok, blocked := l.guard.try(address, time.Now(), func() bool {
		return bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
	})

	switch {
	case blocked > 0:
		http.Error(w, fmt.Sprintf("too many failed logins, try again in %.0f minutes", math.Ceil(blocked.Minutes())), http.StatusTooManyRequests)
	case !ok:
		slog.Info("failed login", "address", address)
		http.Error(w, "wrong password", http.StatusUnauthorized)
	default:
		l.start(w, r, hash)
	}
}

// refresh trades the refresh token for a new pair.
func (l login) refresh(w http.ResponseWriter, r *http.Request) {
	ok, err := l.takeRefreshToken(r)
	if err != nil {
		fail(w, "tokens not refreshed", err)
		return
	}
	if !ok {
		http.Error(w, "login required", http.StatusUnauthorized)
		return
	}
	hash, err := l.store.PasswordHash()
	if err != nil {
		fail(w, "tokens not refreshed", err)
		return
	}

	l.start(w, r, hash)
}

func (l login) logOut(w http.ResponseWriter, r *http.Request) {
	if _, err := l.takeRefreshToken(r); err != nil {
		fail(w, "not logged out", err)
		return
	}

	http.SetCookie(w, cookie(r, accessToken, "", -1))
	http.SetCookie(w, cookie(r, refreshToken, "", -1))
	w.WriteHeader(http.StatusNoContent)
}

// require lets in who is logged in.
func (l login) require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := l.tokens.read(r, accessToken); !ok {
			http.Error(w, "login required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

// start gives the browser both tokens.
func (l login) start(w http.ResponseWriter, r *http.Request, passwordHash []byte) {
	now := time.Now()

	access, _, err := l.tokens.issue(accessToken, passwordHash, now)
	if err != nil {
		fail(w, "not logged in", err)
		return
	}
	refresh, id, err := l.tokens.issue(refreshToken, passwordHash, now)
	if err != nil {
		fail(w, "not logged in", err)
		return
	}
	if err := l.store.AddToken(id, now.Add(refreshToken.lasts), now); err != nil {
		fail(w, "not logged in", err)
		return
	}

	http.SetCookie(w, cookie(r, accessToken, access, int(accessToken.lasts.Seconds())))
	http.SetCookie(w, cookie(r, refreshToken, refresh, int(refreshToken.lasts.Seconds())))
	w.WriteHeader(http.StatusNoContent)
}

// takeRefreshToken is true for a valid token that has not been used or logged out.
func (l login) takeRefreshToken(r *http.Request) (bool, error) {
	id, ok := l.tokens.read(r, refreshToken)
	if !ok {
		return false, nil
	}

	return l.store.TakeToken(id)
}

func givenPassword(w http.ResponseWriter, r *http.Request) (string, bool) {
	var given struct{ Password string }
	if err := json.NewDecoder(r.Body).Decode(&given); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return "", false
	}

	return given.Password, true
}

// The page also works over plain HTTP, so cookies are marked secure only when
// the browser came over HTTPS.
func cookie(r *http.Request, kind tokenKind, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     kind.cookie,
		Value:    value,
		Path:     kind.path,
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
	}
}

func fail(w http.ResponseWriter, message string, err error) {
	slog.Error(message, "error", err)
	http.Error(w, message, http.StatusInternalServerError)
}
