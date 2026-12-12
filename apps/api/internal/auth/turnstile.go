package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// TurnstileVerifier checks a client-obtained Turnstile token server-side.
// A nil verifier in the HTTP layer means verification is unconfigured
// (local development) and writes skip the check with a startup warning.
type TurnstileVerifier interface {
	Verify(ctx context.Context, token string) error
}

var (
	// ErrTurnstileTokenMissing means the write arrived with no token at
	// all — the client never obtained one. It is distinct from a token
	// Cloudflare rejected; a nil verifier in the HTTP layer skips Verify
	// entirely, so reaching Verify with an empty token means a configured
	// verifier was handed nothing.
	ErrTurnstileTokenMissing = errors.New("turnstile token missing")
	// ErrTurnstileInvalid means Cloudflare answered and rejected the token.
	ErrTurnstileInvalid = errors.New("turnstile token invalid")
	// ErrTurnstileUnavailable means the check could not be completed; the
	// caller must still fail closed, but may report it distinctly.
	ErrTurnstileUnavailable = errors.New("turnstile verification unavailable")
)

const defaultTurnstileURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// HTTPTurnstileVerifier is the live TurnstileVerifier over an injected client.
type HTTPTurnstileVerifier struct {
	Secret     string
	HTTPClient *http.Client
	URL        string
	Timeout    time.Duration
}

type turnstileResponse struct {
	Success bool `json:"success"`
}

func (v *HTTPTurnstileVerifier) Verify(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return ErrTurnstileTokenMissing
	}
	timeout := v.Timeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	form := url.Values{}
	form.Set("secret", v.Secret)
	form.Set("response", token)

	verifyURL := v.URL
	if verifyURL == "" {
		verifyURL = defaultTurnstileURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, verifyURL, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrTurnstileUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := v.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrTurnstileUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return fmt.Errorf("%w: status %d", ErrTurnstileUnavailable, resp.StatusCode)
	}
	var body turnstileResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return fmt.Errorf("%w: undecodable response", ErrTurnstileUnavailable)
	}
	if !body.Success {
		return ErrTurnstileInvalid
	}
	return nil
}
