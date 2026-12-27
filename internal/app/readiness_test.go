package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestReadiness(t *testing.T) {
	for _, tc := range []struct {
		name            string
		postgres, redis error
		status          int
		state           string
	}{
		{"ready", nil, nil, 200, "ready"},
		{"postgres down", errors.New("private connection detail"), nil, 503, "not_ready"},
		{"redis down", nil, errors.New("private connection detail"), 503, "not_ready"},
		{"both down", errors.New("failed"), errors.New("failed"), 503, "not_ready"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/ready", readinessHandler(
				func(ctx context.Context) error {
					if _, ok := ctx.Deadline(); !ok {
						t.Error("missing deadline")
					}
					return tc.postgres
				},
				func(ctx context.Context) error { return tc.redis },
			))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ready", nil))
			if w.Code != tc.status {
				t.Fatalf("status: got %d, want %d", w.Code, tc.status)
			}
			var body struct {
				Status       string            `json:"status"`
				Dependencies map[string]string `json:"dependencies"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Status != tc.state {
				t.Errorf("state: %s", body.Status)
			}
			for name, err := range map[string]error{"postgres": tc.postgres, "redis": tc.redis} {
				want := "ok"
				if err != nil {
					want = "unavailable"
				}
				if body.Dependencies[name] != want {
					t.Errorf("%s: %q, want %q", name, body.Dependencies[name], want)
				}
			}
		})
	}
}

func TestClosePartialApplication(t *testing.T) {
	if err := (&Application{}).Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReadinessRouteWithoutDependencies(t *testing.T) {
	w := httptest.NewRecorder()
	InitRouter(nil, nil).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/ready-check", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status: %d", w.Code)
	}
}
