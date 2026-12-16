package router

import (
	"net/http"
	"net/url"

	"github.com/knnedy/daraja-local/internal/response"
)

// sameOrigin refuses dashboard writes sent by other websites' pages; the dashboard is same-origin,
// and the CLI and apps send no Origin. In development the Next.js dev server's origin is allowed too.
func sameOrigin(isDev bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
				return
			}
			origin := r.Header.Get("Origin")
			if origin == "" || (isDev && origin == devOrigin) {
				next.ServeHTTP(w, r)
				return
			}
			if u, err := url.Parse(origin); err == nil && u.Host == r.Host {
				next.ServeHTTP(w, r)
				return
			}
			response.Error(w, http.StatusForbidden, "requests from other websites are refused")
		})
	}
}
