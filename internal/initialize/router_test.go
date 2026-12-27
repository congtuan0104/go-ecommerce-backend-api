package initialize

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	old := gin.Mode()
	defer gin.SetMode(old)
	r := InitRouter()
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/health-check", 200},
		{"POST", "/register", 501},
		{"GET", "/products/search", 501},
		{"POST", "/admin/login", 501},
		{"GET", "/missing", 404},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tc.method, "/api/v1"+tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s: got %d, want %d", tc.path, w.Code, tc.status)
		}
		if tc.status == 200 && w.Body.String() != `{"status":"ok"}` {
			t.Errorf("health: %s", w.Body.String())
		}
	}
}
