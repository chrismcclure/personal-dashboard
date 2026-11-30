package csrf

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
)

const (
	// CookieName is the CSRF cookie set on page responses.
	CookieName = "dashboard_csrf"
	cookieAge  = 12 * 60 * 60
)

// Protector issues and checks double-submit CSRF tokens.
type Protector struct {
	secure bool
}

// New returns a protector. secure sets the cookie Secure flag.
func New(secure bool) *Protector {
	return &Protector{secure: secure}
}

// NewToken returns a random token safe to place in HTML and a cookie.
func NewToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// SetCookie stores the CSRF token in an HttpOnly SameSite=Lax cookie.
// Implements: SEC-004
// Spec: docs/specs/architecture.md
func (p *Protector) SetCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   cookieAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   p.secure,
	})
}

// TokenFromRequest reads a previously issued cookie.
func TokenFromRequest(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(CookieName)
	if err != nil || cookie.Value == "" || len(cookie.Value) > 128 {
		return "", false
	}
	return cookie.Value, true
}

// Matches reports whether the submitted token equals the cookie token.
// The header wins when it is present. Otherwise the form field is used.
func Matches(cookieToken, headerToken, formToken string) bool {
	sent := headerToken
	if sent == "" {
		sent = formToken
	}
	if cookieToken == "" || sent == "" || len(cookieToken) > 128 || len(sent) > 128 {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(cookieToken), []byte(sent)) == 1
}
