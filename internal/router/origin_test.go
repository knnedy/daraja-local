package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSameOriginRefusesOtherSitesWrites(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	for _, c := range []struct {
		method, origin string
		dev            bool
		want           int
	}{
		{http.MethodPost, "", false, 204},                      // CLI, curl, your app
		{http.MethodPost, "http://127.0.0.1:7060", false, 204}, // the dashboard itself
		{http.MethodPost, "https://evil.example", false, 403},
		{http.MethodDelete, "http://localhost:7060", false, 403}, // another name for the host is another origin
		{http.MethodGet, "https://evil.example", false, 204},     // reads can't change anything
		{http.MethodPost, devOrigin, true, 204},
		{http.MethodPost, devOrigin, false, 403},
	} {
		req := httptest.NewRequest(c.method, "http://127.0.0.1:7060/api/app/quit", nil)
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		rec := httptest.NewRecorder()
		sameOrigin(c.dev)(ok).ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s from %q (dev %v) answered %d, want %d", c.method, c.origin, c.dev, rec.Code, c.want)
		}
	}
}
