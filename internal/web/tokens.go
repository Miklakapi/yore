package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Miklakapi/yore/internal/store"
)

type tokenKind struct {
	cookie string // Also the audience of the token, so one kind cannot pose as the other.
	path   string // Where the browser sends it.
	lasts  time.Duration
}

var (
	accessToken  = tokenKind{cookie: "yore_access", path: "/", lasts: 15 * time.Minute}
	refreshToken = tokenKind{cookie: "yore_refresh", path: "/api", lasts: 90 * 24 * time.Hour} // The page is opened about once a month.
)

type tokens struct {
	secret []byte
	store  store.Store
}

// The key covers the password, so a new one ends every token.
func (t tokens) key(passwordHash []byte) []byte {
	mac := hmac.New(sha256.New, t.secret)
	mac.Write(passwordHash)

	return mac.Sum(nil)
}

// issue returns a signed token and its ID.
func (t tokens) issue(kind tokenKind, passwordHash []byte, now time.Time) (string, string, error) {
	id := rand.Text()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ID:        id,
		Audience:  jwt.ClaimStrings{kind.cookie},
		ExpiresAt: jwt.NewNumericDate(now.Add(kind.lasts)),
	}).SignedString(t.key(passwordHash))

	return signed, id, err
}

// read returns the ID of the token of this kind, when the request has a valid one.
func (t tokens) read(r *http.Request, kind tokenKind) (string, bool) {
	c, err := r.Cookie(kind.cookie)
	if err != nil {
		return "", false
	}

	var claims jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(c.Value, &claims, func(*jwt.Token) (any, error) {
		hash, err := t.store.PasswordHash()
		if err == nil && len(hash) == 0 {
			err = jwt.ErrTokenUnverifiable // There is no password to be logged in with.
		}

		return t.key(hash), err
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithAudience(kind.cookie),
		jwt.WithExpirationRequired())

	return claims.ID, err == nil
}
