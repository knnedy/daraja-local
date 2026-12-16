package access

import (
	"io"
	"net"
	"net/http"
	"strings"
)

// Cookie holds the token in the browser that opened Daraja Local's link.
const Cookie = "daraja_local_token"

// DevOrigin is the Next.js dev server, which calls the API in development.
const DevOrigin = "http://localhost:3000"

// Options configure Guard. An empty Token turns token checks off, as in development.
type Options struct {
	Token  string
	Expose bool // a non-loopback interface: any Host, a session-only cookie
	TLS    bool
	Addr   string // the listen address, which the running proof covers
	IsDev  bool
}

// Guard blocks framing by other sites, DNS rebinding (Host), cross-site writes (Origin) and any
// dashboard request without the token. Daraja's own API keeps its OAuth instead, as on Safaricom.
func Guard(o Options) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Frame-Options", "DENY")
			h.Set("Content-Security-Policy", "frame-ancestors 'none'")
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "no-referrer")
			if !o.Expose && !IsLoopback(hostname(r.Host)) {
				http.Error(w, "forbidden host", http.StatusForbidden)
				return
			}
			// Exposed, plain HTTP is for apps calling Daraja's API; the dashboard's token stays on HTTPS.
			if o.Expose && o.TLS && r.TLS == nil && !darajaAPI(r.URL.Path) {
				toHTTPS(w, r)
				return
			}
			if o.Token != "" && !o.Expose && r.Method == http.MethodGet && r.URL.Path == RunningPath {
				_, _ = io.WriteString(w, proof(o.Token, o.Addr, r.URL.Query().Get("nonce")))
				return
			}
			if o.Token != "" && !darajaAPI(r.URL.Path) && !authorized(w, r, o) {
				return
			}
			if !originAllowed(r, o.IsDev) {
				http.Error(w, `{"error":"requests from other websites are refused"}`, http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// toHTTPS sends a page to its HTTPS address; the dashboard API is refused instead, so a token is never sent in the clear.
func toHTTPS(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && !strings.HasPrefix(r.URL.Path, "/api/") {
		http.Redirect(w, r, "https://"+r.Host+r.URL.RequestURI(), http.StatusPermanentRedirect)
		return
	}
	http.Error(w, `{"error":"the dashboard API needs HTTPS when exposed"}`, http.StatusForbidden)
}

// darajaAPI is the emulated Safaricom API, which apps reach with their consumer key and secret.
func darajaAPI(path string) bool {
	return strings.HasPrefix(path, "/oauth/") || strings.HasPrefix(path, "/mpesa/")
}

// authorized checks the token; a ?token= link is swapped for a cookie and a redirect. The local
// token's cookie lasts as long as browsers allow, so bookmarks keep working across restarts.
func authorized(w http.ResponseWriter, r *http.Request, o Options) bool {
	q := r.URL.Query()
	if t := q.Get("token"); t != "" {
		if !equal(t, o.Token) {
			if wantsPage(r) {
				tokenPage(w, r, o, true)
				return false
			}
			http.Error(w, "invalid access token", http.StatusUnauthorized)
			return false
		}
		http.SetCookie(w, &http.Cookie{
			Name: Cookie, Value: o.Token, Path: "/", MaxAge: cookieAge(o),
			HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: o.TLS,
		})
		q.Del("token")
		u := *r.URL
		u.RawQuery = q.Encode()
		http.Redirect(w, r, u.RequestURI(), http.StatusSeeOther)
		return false
	}
	if bearer, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && equal(bearer, o.Token) {
		return true
	}
	if c, err := r.Cookie(Cookie); err == nil && equal(c.Value, o.Token) {
		return true
	}
	if wantsPage(r) {
		tokenPage(w, r, o, false)
		return false
	}
	http.Error(w, `{"error":"access token required: open the link daraja-local printed"}`, http.StatusUnauthorized)
	return false
}

// originAllowed rejects state-changing requests sent by another site's page.
func originAllowed(r *http.Request, isDev bool) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	origin := r.Header.Get("Origin")
	if origin == "" || darajaAPI(r.URL.Path) { // curl, scripts and apps; Daraja's API has its own OAuth
		return true
	}
	if origin == "http://"+r.Host || origin == "https://"+r.Host {
		return true
	}
	return isDev && origin == DevOrigin
}

// cookieAge is 400 days, browsers' limit, for the kept local token; an exposed one's ends with the session.
func cookieAge(o Options) int {
	if o.Expose {
		return 0
	}
	return 400 * 24 * 60 * 60
}

// IsLoopback reports whether host only accepts connections from this machine.
func IsLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func hostname(hostport string) string {
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		return strings.ToLower(h)
	}
	return strings.ToLower(strings.Trim(hostport, "[]"))
}
