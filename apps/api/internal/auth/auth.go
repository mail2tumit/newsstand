// Package auth provides the session token and the external-client seams
// (Google profile exchange, Turnstile verification) the HTTP layer depends
// on. Tokens are signed JWTs (HS256) implemented with the standard library
// so the slice adds no dependency for one signing format.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SessionExpiry is how long a sign-in session lasts. There is no refresh
// token and no server-side revocation this slice: sign-out clears the
// cookie, and a copied token stays valid until expiry (see spec).
const SessionExpiry = 7 * 24 * time.Hour

var ErrInvalidToken = errors.New("invalid session token")

// MinSessionSecretBytes is the shortest session secret sign/verify will
// accept. HS256 is only as strong as its key, so a trivially short secret
// (a stray placeholder, a one-word env value) is refused outright rather
// than quietly signing forgeable sessions. 32 bytes matches the SHA-256
// output size.
const MinSessionSecretBytes = 32

var errSecretTooShort = errors.New("session secret too short")

type claims struct {
	Sub int64 `json:"sub"`
	Iat int64 `json:"iat"`
	Exp int64 `json:"exp"`
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// SignSession mints a signed session token for a user ID.
func SignSession(secret []byte, userID int64, now time.Time) (string, error) {
	if len(secret) < MinSessionSecretBytes {
		return "", fmt.Errorf("%w: need at least %d bytes, got %d", errSecretTooShort, MinSessionSecretBytes, len(secret))
	}
	header := b64([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload, err := json.Marshal(claims{
		Sub: userID,
		Iat: now.Unix(),
		Exp: now.Add(SessionExpiry).Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("marshal claims: %w", err)
	}
	unsigned := header + "." + b64(payload)
	return unsigned + "." + sign(secret, unsigned), nil
}

// VerifySession returns the user ID for a valid, unexpired token.
func VerifySession(secret []byte, token string, now time.Time) (int64, error) {
	if len(secret) < MinSessionSecretBytes {
		return 0, ErrInvalidToken
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, ErrInvalidToken
	}
	unsigned := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(sign(secret, unsigned))) {
		return 0, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, ErrInvalidToken
	}
	var c claims
	if err := json.Unmarshal(payload, &c); err != nil || c.Sub == 0 {
		return 0, ErrInvalidToken
	}
	if now.Unix() >= c.Exp {
		return 0, ErrInvalidToken
	}
	return c.Sub, nil
}

func sign(secret []byte, data string) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(data))
	return b64(mac.Sum(nil))
}
