package access

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

const tok = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func serve(o Options, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	Guard(o)(ok).ServeHTTP(rec, req)
	return rec
}

func TestGuard(t *testing.T) {
	local := Options{Token: tok, Addr: "127.0.0.1:7060"}
	cookie := map[string]string{"Cookie": Cookie + "=" + tok}
	for _, c := range []struct {
		name    string
		o       Options
		method  string
		target  string
		headers map[string]string
		want    int
	}{
		{"dashboard API without the token", local, "GET", "http://127.0.0.1:7060/api/projects", nil, 401},
		{"dashboard API with the cookie", local, "GET", "http://127.0.0.1:7060/api/projects", cookie, 204},
		{"dashboard API with a bearer token", local, "POST", "http://127.0.0.1:7060/api/app/quit", map[string]string{"Authorization": "Bearer " + tok}, 204},
		{"a page without the token gets the explanation", local, "GET", "http://127.0.0.1:7060/dashboard/", map[string]string{"Accept": "text/html"}, 401},
		{"the token link sets the cookie", local, "GET", "http://127.0.0.1:7060/?token=" + tok, nil, 303},
		{"a wrong token link", local, "GET", "http://127.0.0.1:7060/?token=bad", nil, 401},
		{"Daraja's OAuth needs no dashboard token", local, "GET", "http://127.0.0.1:7060/oauth/v1/generate", nil, 204},
		{"Daraja's API needs no dashboard token", local, "POST", "http://127.0.0.1:7060/mpesa/stkpush/v1/processrequest", map[string]string{"Origin": "https://app.example"}, 204},
		{"DNS rebinding is refused", local, "GET", "http://evil.example:7060/api/projects", cookie, 403},
		{"cross-site writes are refused", local, "POST", "http://127.0.0.1:7060/api/projects", map[string]string{"Cookie": Cookie + "=" + tok, "Origin": "https://evil.example"}, 403},
		{"same-origin writes pass", local, "POST", "http://127.0.0.1:7060/api/projects", map[string]string{"Cookie": Cookie + "=" + tok, "Origin": "http://127.0.0.1:7060"}, 204},
		{"exposed: any host, token still needed", Options{Token: tok, Expose: true}, "GET", "http://192.168.1.5:7060/api/projects", nil, 401},
		{"exposed plain HTTP: Daraja's API answers", Options{Token: tok, Expose: true, TLS: true}, "POST", "http://192.168.1.5:7060/mpesa/stkpush/v1/processrequest", nil, 204},
		{"exposed plain HTTP: a page goes to HTTPS", Options{Token: tok, Expose: true, TLS: true}, "GET", "http://192.168.1.5:7060/dashboard/?token=" + tok, nil, 308},
		{"exposed plain HTTP: the dashboard API is refused", Options{Token: tok, Expose: true, TLS: true}, "GET", "http://192.168.1.5:7060/api/projects", map[string]string{"Authorization": "Bearer " + tok}, 403},
		{"development: no token, the dev server may write", Options{IsDev: true}, "POST", "http://127.0.0.1:7060/api/projects", map[string]string{"Origin": DevOrigin}, 204},
	} {
		if got := serve(c.o, c.method, c.target, c.headers).Code; got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	rec := serve(local, "GET", "http://127.0.0.1:7060/dashboard/?token="+tok, nil)
	if set := rec.Header().Get("Set-Cookie"); !strings.Contains(set, "HttpOnly") || !strings.Contains(set, "SameSite=Strict") {
		t.Errorf("cookie %q", set)
	}
	if loc := rec.Header().Get("Location"); loc != "/dashboard/" {
		t.Errorf("redirect to %q, want the token dropped", loc)
	}
}

func TestRunningProvesTheToken(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	srv := &http.Server{Handler: Guard(Options{Token: tok, Addr: addr})(http.NotFoundHandler())}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })

	if !Running(context.Background(), addr, tok) {
		t.Error("the server holding the token isn't recognised")
	}
	if Running(context.Background(), addr, strings.Repeat("b", 64)) {
		t.Error("a server with another token passed")
	}
}

func TestKeptTokenIsPrivateAndStable(t *testing.T) {
	dir := t.TempDir()
	a, err := KeptToken(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := KeptToken(dir)
	if a != b || ReadToken(dir) != a || !isToken(a) {
		t.Fatalf("tokens %q %q", a, b)
	}
	if info, _ := os.Stat(TokenFile(dir)); info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode().Perm())
	}
}
