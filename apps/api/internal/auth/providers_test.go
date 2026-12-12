package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPGoogleProviderExchange(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		if r.Form.Get("code") != "abc" || r.Form.Get("grant_type") != "authorization_code" || r.Form.Get("client_secret") != "sec" {
			t.Errorf("unexpected form: %v", r.Form)
		}
		w.Write([]byte(`{"access_token":"tok123"}`))
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok123" {
			t.Errorf("auth header = %q", r.Header.Get("Authorization"))
		}
		w.Write([]byte(`{"sub":"g1","email":"a@example.com","name":"Ada","picture":"https://x/p.png"}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	p := &HTTPGoogleProvider{ClientID: "id", ClientSecret: "sec", HTTPClient: srv.Client(), TokenURL: srv.URL + "/token", UserinfoURL: srv.URL + "/userinfo"}
	profile, err := p.Exchange(context.Background(), "abc", "http://localhost:8080/cb")
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if profile.Subject != "g1" || profile.Email != "a@example.com" || profile.Name != "Ada" || profile.AvatarURL != "https://x/p.png" {
		t.Fatalf("profile = %+v", profile)
	}
}

func TestHTTPGoogleProviderFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()
	p := &HTTPGoogleProvider{ClientID: "id", ClientSecret: "sec", HTTPClient: srv.Client(), TokenURL: srv.URL, UserinfoURL: srv.URL}
	if _, err := p.Exchange(context.Background(), "x", "http://localhost/cb"); !errors.Is(err, ErrGoogleExchange) {
		t.Fatalf("err = %v, want ErrGoogleExchange", err)
	}
}

func TestSessionSignVerifyExpiry(t *testing.T) {
	secret := []byte("session-secret-for-tests-must-be-long")
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	tok, err := SignSession(secret, 42, now)
	if err != nil {
		t.Fatal(err)
	}
	id, err := VerifySession(secret, tok, now.Add(time.Hour))
	if err != nil || id != 42 {
		t.Fatalf("verify = %d, %v", id, err)
	}
	if _, err := VerifySession(secret, tok, now.Add(8*24*time.Hour)); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired err = %v", err)
	}
	if _, err := VerifySession([]byte("wrong"), tok, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("wrong secret err = %v", err)
	}
	if _, err := VerifySession(secret, tok+"x", now); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("tampered err = %v", err)
	}
}

func TestSessionSecretTooShortRejected(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	short := []byte("shh")
	if _, err := SignSession(short, 42, now); err == nil {
		t.Fatal("signing with a short secret should fail")
	}
	long := []byte("session-secret-for-tests-must-be-long")
	tok, err := SignSession(long, 42, now)
	if err != nil {
		t.Fatalf("signing with a long secret: %v", err)
	}
	if _, err := VerifySession(short, tok, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("verify with short secret err = %v", err)
	}
	if _, err := VerifySession(nil, tok, now); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("verify with empty secret err = %v", err)
	}
}
