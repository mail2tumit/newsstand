package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/tumit/newsstand/apps/api/internal/api"
)

type stubDBPinger struct {
	err error
}

func (s stubDBPinger) PingDB(_ context.Context) (int32, error) {
	if s.err != nil {
		return 0, s.err
	}
	return 1, nil
}

func TestGetHealthz(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		pinger         DBPinger
		wantCode       int
		wantStatus     api.HealthResponseStatus
		wantDatabase   api.HealthResponseDatabase
	}{
		{
			name:         "returns 200 when database responds",
			pinger:       stubDBPinger{},
			wantCode:     http.StatusOK,
			wantStatus:   api.Ok,
			wantDatabase: api.Up,
		},
		{
			name:         "returns 503 when database fails",
			pinger:       stubDBPinger{err: errors.New("connection refused")},
			wantCode:     http.StatusServiceUnavailable,
			wantStatus:   api.Degraded,
			wantDatabase: api.Down,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(NewHandler(tc.pinger))
			req := httptest.NewRequest(http.MethodGet, "/api/v1/healthz", nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status code = %d, want %d", rec.Code, tc.wantCode)
			}

			var body api.HealthResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}

			if body.Status != tc.wantStatus {
				t.Errorf("body.Status = %q, want %q", body.Status, tc.wantStatus)
			}
			if body.Database != tc.wantDatabase {
				t.Errorf("body.Database = %q, want %q", body.Database, tc.wantDatabase)
			}
			if body.Service != "newsstand-api" {
				t.Errorf("body.Service = %q, want %q", body.Service, "newsstand-api")
			}
		})
	}
}
