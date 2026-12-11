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

// GoogleProfile is the slice of the Google userinfo response sign-in keeps.
type GoogleProfile struct {
	Subject   string
	Email     string
	Name      string
	AvatarURL string
}

// GoogleProvider exchanges an authorization code for a profile. The HTTP
// layer depends on this interface so tests never touch Google; the live
// implementation is HTTPGoogleProvider.
type GoogleProvider interface {
	Exchange(ctx context.Context, code, redirectURI string) (GoogleProfile, error)
}

const (
	defaultGoogleTokenURL    = "https://oauth2.googleapis.com/token"
	defaultGoogleUserinfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
	defaultGoogleAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth"
)

// AuthCodeURL builds the Google consent redirect for a login attempt.
func AuthCodeURL(clientID, redirectURI, state string) string {
	q := url.Values{}
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("access_type", "offline")
	q.Set("prompt", "select_account")
	return defaultGoogleAuthURL + "?" + q.Encode()
}

// HTTPGoogleProvider is the live GoogleProvider over an injected client.
type HTTPGoogleProvider struct {
	ClientID     string
	ClientSecret string
	HTTPClient   *http.Client
	TokenURL     string
	UserinfoURL  string
	Timeout      time.Duration
}

var ErrGoogleExchange = errors.New("google code exchange failed")
var ErrGoogleUserinfo = errors.New("google profile fetch failed")

type tokenResponse struct {
	AccessToken string `json:"access_token"`
}

type userinfoResponse struct {
	Sub     string `json:"sub"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

func (p *HTTPGoogleProvider) client() *http.Client {
	if p.HTTPClient != nil {
		return p.HTTPClient
	}
	return http.DefaultClient
}

func (p *HTTPGoogleProvider) Exchange(ctx context.Context, code, redirectURI string) (GoogleProfile, error) {
	timeout := p.Timeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", p.ClientID)
	form.Set("client_secret", p.ClientSecret)
	form.Set("redirect_uri", redirectURI)
	form.Set("grant_type", "authorization_code")

	tokenURL := p.TokenURL
	if tokenURL == "" {
		tokenURL = defaultGoogleTokenURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return GoogleProfile{}, fmt.Errorf("%w: %v", ErrGoogleExchange, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := p.client().Do(req)
	if err != nil {
		return GoogleProfile{}, fmt.Errorf("%w: %v", ErrGoogleExchange, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return GoogleProfile{}, fmt.Errorf("%w: status %d", ErrGoogleExchange, resp.StatusCode)
	}
	var tok tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil || tok.AccessToken == "" {
		return GoogleProfile{}, fmt.Errorf("%w: undecodable token response", ErrGoogleExchange)
	}

	userinfoURL := p.UserinfoURL
	if userinfoURL == "" {
		userinfoURL = defaultGoogleUserinfoURL
	}
	ureq, err := http.NewRequestWithContext(ctx, http.MethodGet, userinfoURL, nil)
	if err != nil {
		return GoogleProfile{}, fmt.Errorf("%w: %v", ErrGoogleUserinfo, err)
	}
	ureq.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	uresp, err := p.client().Do(ureq)
	if err != nil {
		return GoogleProfile{}, fmt.Errorf("%w: %v", ErrGoogleUserinfo, err)
	}
	defer uresp.Body.Close()
	if uresp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, uresp.Body)
		return GoogleProfile{}, fmt.Errorf("%w: status %d", ErrGoogleUserinfo, uresp.StatusCode)
	}
	var info userinfoResponse
	if err := json.NewDecoder(uresp.Body).Decode(&info); err != nil || info.Sub == "" {
		return GoogleProfile{}, fmt.Errorf("%w: undecodable profile response", ErrGoogleUserinfo)
	}
	return GoogleProfile{
		Subject:   info.Sub,
		Email:     info.Email,
		Name:      info.Name,
		AvatarURL: info.Picture,
	}, nil
}
